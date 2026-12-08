package store

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"sync"
	"time"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/cometbft/cometbft/libs/log"
)

// Pruning keeps the header (H:), commit (C:) and extended commit (EC:) of a
// height while that height is inside the evidence age, and deletes the rest of
// the block. Upstream CometBFT then moves `base` past the height and never
// comes back, so every height pruned inside the evidence age kept its header
// and commit for ever.
//
// The block store now keeps a second watermark, headerBase:
//   - below headerBase there is no H:, C: or EC: key;
//   - in [headerBase, base) only H:, C: and EC: keys may exist;
//   - from base up the blocks are complete.
//
// PruneBlocks first sweeps [headerBase, base) oldest first and deletes the
// headers and commits whose evidence age has passed, at most
// headerSweepBudget heights per call, then runs the usual loop over
// [base, retainHeight).

// headerSweepBudget bounds the heights the sweep visits in one PruneBlocks
// call, so that pruning stays cheap on the commit path. A variable so tests
// can lower it.
var headerSweepBudget int64 = 1000

// headerBaseKey holds headerBase as 8 bytes, big endian. It is a separate key
// (not a field of BlockStoreState) so that older binaries read the store
// unchanged.
var headerBaseKey = []byte("blockStoreHeaderBase")

func encodeHeight(h int64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(h))
	return b[:]
}

func decodeHeight(bz []byte) (int64, error) {
	if len(bz) != 8 {
		return 0, fmt.Errorf("bad stored height: %d bytes", len(bz))
	}
	return int64(binary.BigEndian.Uint64(bz)), nil
}

// loadHeaderBase returns the stored headerBase, or found=false if the store
// was written by a binary without the sweep.
func loadHeaderBase(db dbm.DB) (h int64, found bool) {
	bz, err := db.Get(headerBaseKey)
	if err != nil {
		panic(err)
	}
	if len(bz) == 0 {
		return 0, false
	}
	h, err = decodeHeight(bz)
	if err != nil {
		panic(err)
	}
	return h, true
}

// findLowestHeader returns the lowest height below base that still has a
// header (H:), or base if there is none. Pruning keeps a height's commit and
// extended commit together with its header, and the sweep deletes all three,
// so the headers are enough. Keys are decimal strings, so this is a full scan
// of the prefix. It runs once, when a store written by an older binary is
// first opened.
func findLowestHeader(db dbm.DB, base int64) int64 {
	lowest := base
	// ';' is the byte after ':', so ["H:", "H;") is exactly the prefix.
	it, err := db.Iterator([]byte("H:"), []byte("H;"))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		h, err := strconv.ParseInt(string(it.Key()[2:]), 10, 64)
		if err != nil || h < 1 {
			continue
		}
		if h < lowest {
			lowest = h
		}
	}
	if err := it.Error(); err != nil {
		panic(err)
	}
	return lowest
}

// ---------------------------------------------------------------------------
// Background compaction of pruned ranges

// goleveldb only frees the space of deleted keys when a compaction rewrites
// the files that hold them. The data of old heights sits in the deepest
// levels, which its automatic compaction seldom reaches, so a pruned block
// store keeps growing. The compactor compacts the height ranges that pruning
// emptied, in small chunks, on its own goroutine and never on the commit path,
// with a pause between chunks so the database's own compactions and the
// node's writes keep their turn.

const (
	defaultCompactionInterval = 1000
	defaultCompactionChunk    = 1000
	defaultCompactionPause    = 500 * time.Millisecond
)

// compactedKey holds the compaction cursors: bodies and headers compacted
// below these heights, 8 bytes each, big endian.
var compactedKey = []byte("blockStoreCompacted")

// keyClass is a group of per-height key prefixes pruned together.
type keyClass struct {
	name     string
	prefixes []string
	// sep follows the height in the key ("P:12:0"); "" when the height ends
	// the key ("H:12").
	seps []string
}

var (
	// Block parts and seen commits are deleted when a height drops below base.
	bodyClass = keyClass{name: "bodies", prefixes: []string{"P:", "SC:"}, seps: []string{":", ""}}
	// Headers, commits and extended commits are deleted when a height drops
	// below headerBase.
	headerClass = keyClass{name: "headers", prefixes: []string{"H:", "C:", "EC:"}, seps: []string{"", "", ""}}
)

// BH:<hash> keys are spread over the whole key space by their hash and are a
// few dozen bytes per height, so they are left to goleveldb's own compaction.

// heightRangeKeys returns the key range holding prefix's keys for heights
// [a, b). a and b-1 must have the same number of digits: keys are decimal
// strings, so a range across a power of ten is not contiguous. The range may
// also hold keys of longer heights that start with the same digits; that only
// costs work, compaction never changes the data.
func heightRangeKeys(prefix, sep string, a, b int64) (start, limit []byte) {
	start = []byte(prefix + strconv.FormatInt(a, 10) + sep)
	limit = []byte(prefix + strconv.FormatInt(b-1, 10) + sep + "\xff")
	return start, limit
}

// nextPowerOfTen returns the smallest power of ten above h.
func nextPowerOfTen(h int64) int64 {
	p := int64(10)
	for p <= h {
		p *= 10
	}
	return p
}

// digits returns the number of decimal digits of h (h >= 1).
func digits(h int64) int {
	n := 1
	for h >= 10 {
		h /= 10
		n++
	}
	return n
}

func pow10(n int) int64 {
	p := int64(1)
	for ; n > 0; n-- {
		p *= 10
	}
	return p
}

// overlapsLive reports whether the key range of heights [a, b) (see
// heightRangeKeys) can hold a key of a height that still exists: one in
// [liveLow, top]. The heights in [a, b) have the same number of digits, d. A
// longer height sorts inside the range when its first d digits are in
// [a, b-1]: "H:1500" lies between "H:1" and "H:9\xff".
//
// Such a range must not be compacted. goleveldb's CompactRange repeats until
// no table in the range is left above the bottom level, and while the node
// keeps writing keys into the range that never happens: the compaction never
// returns, and it holds goleveldb's table compaction goroutine all along.
func overlapsLive(a, b, liveLow, top int64) bool {
	if liveLow < b && top >= a {
		return true // defensive: the range itself is still in use
	}
	d := digits(a)
	for n := d + 1; n <= digits(top); n++ {
		lo, hi := max(liveLow, pow10(n-1)), min(top, pow10(n)-1)
		if lo > hi {
			continue
		}
		div := pow10(n - d)
		if lo/div <= b-1 && hi/div >= a {
			return true
		}
	}
	return false
}

// bandStart returns the smallest height with as many digits as h.
func bandStart(h int64) int64 {
	if h < 10 {
		return 1
	}
	return nextPowerOfTen(h) / 10
}

type compactor struct {
	db       dbm.DB
	interval int64
	chunk    int64
	pause    time.Duration
	compact  func(start, limit []byte) error

	mtx        sync.Mutex
	logger     log.Logger
	bodyDone   int64 // bodies compacted below this height
	headerDone int64 // headers compacted below this height
	bodyTo     int64 // bodies pruned below this height
	headerTo   int64 // headers pruned below this height
	top        int64 // the store's height at the last notify
	runs       int64 // finished runs, for tests
	running    bool
	closed     bool
	quit       chan struct{}
	wg         sync.WaitGroup
}

func newCompactor(db dbm.DB, interval int64) *compactor {
	if interval <= 0 {
		interval = defaultCompactionInterval
	}
	c := &compactor{
		db:       db,
		interval: interval,
		chunk:    defaultCompactionChunk,
		pause:    defaultCompactionPause,
		compact:  db.Compact,
		logger:   log.NewNopLogger(),
		quit:     make(chan struct{}),
	}
	bz, err := db.Get(compactedKey)
	if err != nil {
		panic(err)
	}
	if len(bz) == 16 {
		c.bodyDone = int64(binary.BigEndian.Uint64(bz[:8]))
		c.headerDone = int64(binary.BigEndian.Uint64(bz[8:]))
	}
	return c
}

func (c *compactor) setLogger(l log.Logger) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	c.logger = l
}

// notify records what pruning has emptied: bodies below base and headers below
// headerBase. A store that was never compacted starts its cursors at the first
// height with as many digits as the old watermark, so what older binaries
// pruned there is compacted too. It starts the worker once interval heights
// are waiting.
func (c *compactor) notify(oldBase, base, oldHeaderBase, headerBase, top int64) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.closed {
		return
	}
	if top > c.top {
		c.top = top
	}
	if c.bodyDone == 0 {
		c.bodyDone = bandStart(oldBase)
	}
	if c.headerDone == 0 {
		c.headerDone = bandStart(oldHeaderBase)
	}
	if base > c.bodyTo {
		c.bodyTo = base
	}
	if headerBase > c.headerTo {
		c.headerTo = headerBase
	}
	if c.running {
		return
	}
	if c.bodyTo-c.bodyDone < c.interval && c.headerTo-c.headerDone < c.interval {
		return
	}
	c.running = true
	c.wg.Add(1)
	go c.run()
}

// next returns the next chunk to compact below the run's stop heights, whether
// its key range may hold keys of heights that still exist (then it must be
// skipped), or ok=false (and marks the worker stopped) when nothing is left.
//
// A run stops at the heights pruned when it started. Chasing what is pruned
// meanwhile would never end: each block prunes another height, and compacting
// a height pruned a moment ago costs a memtable flush.
func (c *compactor) next(stopHeader, stopBody int64) (class keyClass, a, b int64, live, ok bool) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	pick := func(done, to int64) (int64, int64) {
		b := done + c.chunk
		if b > to {
			b = to
		}
		if p := nextPowerOfTen(done); b > p {
			b = p
		}
		return done, b
	}
	switch {
	case c.closed:
	case c.headerDone < stopHeader:
		a, b = pick(c.headerDone, stopHeader)
		return headerClass, a, b, overlapsLive(a, b, c.headerTo, c.top), true
	case c.bodyDone < stopBody:
		a, b = pick(c.bodyDone, stopBody)
		return bodyClass, a, b, overlapsLive(a, b, c.bodyTo, c.top), true
	}
	c.running = false
	c.runs++
	return keyClass{}, 0, 0, false, false
}

func (c *compactor) run() {
	defer c.wg.Done()
	start := time.Now()
	var chunks, skipped int
	var from, to [2]int64 // headers, bodies
	c.mtx.Lock()
	stopHeader, stopBody := c.headerTo, c.bodyTo
	c.mtx.Unlock()
	for {
		class, a, b, live, ok := c.next(stopHeader, stopBody)
		if !ok {
			break
		}
		for i, prefix := range class.prefixes {
			if live {
				// Its key range also holds keys of existing heights (a few
				// low heights, below the digit count of the live ones).
				break
			}
			s, l := heightRangeKeys(prefix, class.seps[i], a, b)
			if err := c.compact(s, l); err != nil {
				c.mtx.Lock()
				c.running = false
				logger := c.logger
				c.mtx.Unlock()
				logger.Error("compacting pruned block store range failed", "keys", prefix, "from", a, "to", b, "err", err)
				return
			}
		}
		i := 1
		if class.name == headerClass.name {
			i = 0
		}
		if from[i] == 0 {
			from[i] = a
		}
		to[i] = b
		if live {
			skipped++
		} else {
			chunks++
		}

		c.mtx.Lock()
		if i == 0 {
			c.headerDone = b
		} else {
			c.bodyDone = b
		}
		var bz [16]byte
		binary.BigEndian.PutUint64(bz[:8], uint64(c.bodyDone))
		binary.BigEndian.PutUint64(bz[8:], uint64(c.headerDone))
		logger := c.logger
		c.mtx.Unlock()
		logger.Debug("compacted pruned block store range", "keys", class.name, "from", a, "to", b, "skipped", live)
		// Losing this write only means compacting the range again.
		if err := c.db.Set(compactedKey, bz[:]); err != nil {
			logger.Error("saving the block store compaction cursor failed", "err", err)
		}

		if live {
			continue
		}
		select {
		case <-c.quit:
			return
		case <-time.After(c.pause):
		}
	}
	c.mtx.Lock()
	logger := c.logger
	c.mtx.Unlock()
	if chunks+skipped > 0 {
		logger.Info("compacted pruned block store ranges",
			"headers_from", from[0], "headers_to", to[0],
			"bodies_from", from[1], "bodies_to", to[1],
			"chunks", chunks, "skipped", skipped, "took", time.Since(start))
	}
}

// stop makes the worker return after its current chunk and waits for it.
func (c *compactor) stop() {
	c.mtx.Lock()
	if !c.closed {
		c.closed = true
		close(c.quit)
	}
	c.mtx.Unlock()
	c.wg.Wait()
}

// idle reports whether the worker is stopped. For tests.
func (c *compactor) idle() bool {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	return !c.running
}
