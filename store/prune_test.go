package store

import (
	"crypto/rand"
	"io/fs"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/types"
)

var pruneT0 = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// blockTime is the time of height h in these tests: one block a second.
func blockTime(h int64) time.Time { return pruneT0.Add(time.Duration(h) * time.Second) }

// pruneTestState returns a state whose evidence age is maxAgeBlocks blocks
// and maxAgeBlocks seconds.
func pruneTestState(t *testing.T, maxAgeBlocks int64) sm.State {
	t.Helper()
	vals, _ := types.RandValidatorSet(1, 10)
	state := sm.State{
		Version:         sm.InitStateVersion,
		ChainID:         "prune-test",
		InitialHeight:   1,
		Validators:      vals,
		NextValidators:  vals.CopyIncrementProposerPriority(1),
		LastValidators:  vals,
		ConsensusParams: *types.DefaultConsensusParams(),
	}
	state.ConsensusParams.Evidence.MaxAgeNumBlocks = maxAgeBlocks
	state.ConsensusParams.Evidence.MaxAgeDuration = time.Duration(maxAgeBlocks) * time.Second
	return state
}

// at returns state as it is after committing height h.
func at(state sm.State, h int64) sm.State {
	state.LastBlockHeight = h
	state.LastBlockTime = blockTime(h)
	return state
}

// saveBlocks saves heights [from, to] with a transaction of txBytes random
// bytes each (random so that goleveldb's compression cannot shrink them).
func saveBlocks(t *testing.T, bs *BlockStore, state sm.State, from, to int64, txBytes int) {
	t.Helper()
	for h := from; h <= to; h++ {
		var txs []types.Tx
		if txBytes > 0 {
			tx := make([]byte, txBytes)
			_, err := rand.Read(tx)
			require.NoError(t, err)
			txs = []types.Tx{tx}
		}
		block, err := state.MakeBlock(h, txs, new(types.Commit), nil, state.Validators.GetProposer().Address)
		require.NoError(t, err)
		block.Time = blockTime(h)
		partSet, err := block.MakePartSet(types.BlockPartSizeBytes)
		require.NoError(t, err)
		bs.SaveBlockWithExtendedCommit(block, partSet, makeTestExtCommit(h, blockTime(h)))
	}
}

// headerKeys counts the H:, C: and EC: keys of height h.
func headerKeys(t *testing.T, db dbm.DB, h int64) int {
	t.Helper()
	n := 0
	for _, k := range [][]byte{calcBlockMetaKey(h), calcBlockCommitKey(h), calcExtCommitKey(h)} {
		ok, err := db.Has(k)
		require.NoError(t, err)
		if ok {
			n++
		}
	}
	return n
}

// countHeaderOrphans counts heights below `below` that still have an H:, C:
// or EC: key.
func countHeaderOrphans(t *testing.T, db dbm.DB, below int64) int {
	t.Helper()
	n := 0
	for h := int64(1); h < below; h++ {
		if headerKeys(t, db, h) > 0 {
			n++
		}
	}
	return n
}

// Retain fewer blocks than the evidence age and prune at every height, as a
// node with retain_blocks below the evidence age does. Headers and commits
// must go once their evidence age has passed, and stay while it has not.
func TestPruneDeletesHeadersOnceEvidenceExpires(t *testing.T) {
	const (
		maxAge = 10
		retain = 3
		top    = 200
	)
	state := pruneTestState(t, maxAge)
	db := dbm.NewMemDB()
	bs := NewBlockStore(db)
	saveBlocks(t, bs, state, 1, retain-1, 0)
	for h := int64(retain); h <= top; h++ {
		saveBlocks(t, bs, state, h, h, 0)
		_, _, err := bs.PruneBlocks(h-retain+1, at(state, h))
		require.NoError(t, err)
	}

	// Expired: older than maxAge blocks and maxAge seconds, so below top-maxAge.
	assert.Zero(t, countHeaderOrphans(t, db, top-maxAge), "headers and commits left after their evidence age")
	for h := int64(top - maxAge); h < top-retain+1; h++ {
		require.NotNil(t, bs.LoadBlockMeta(h), "header %d is inside the evidence age", h)
		require.NotNil(t, bs.LoadBlockCommit(h), "commit %d is inside the evidence age", h)
		require.Nil(t, bs.LoadBlock(h), "block %d is below base", h)
	}
	assert.EqualValues(t, top-maxAge, bs.headerBase)

	// headerBase is saved with the deletes, so a reopen needs no scan.
	saved, found := loadHeaderBase(db)
	require.True(t, found)
	assert.EqualValues(t, top-maxAge, saved)
	reopened := NewBlockStore(db)
	assert.EqualValues(t, top-maxAge, reopened.headerBase)
}

// A store written by an older binary has headers and commits below base but
// no headerBase key. Opening it must find them, and pruning must delete them.
func TestPruneCleansUpWhatOlderBinariesLeft(t *testing.T) {
	state := pruneTestState(t, 50)
	db := dbm.NewMemDB()
	bs := NewBlockStore(db)
	saveBlocks(t, bs, state, 1, 300, 0)

	// Prune with every height inside the evidence age: headers 1..199 stay.
	_, _, err := bs.PruneBlocks(200, at(pruneTestState(t, 1000), 200))
	require.NoError(t, err)
	require.Equal(t, 199, countHeaderOrphans(t, db, 200))

	// Make it look like an older binary wrote it.
	require.NoError(t, db.Delete(headerBaseKey))
	old := NewBlockStore(db)
	assert.EqualValues(t, 1, old.headerBase, "the lowest leftover header")

	// Later, heights below 250 have expired.
	_, _, err = old.PruneBlocks(260, at(state, 300))
	require.NoError(t, err)
	assert.Zero(t, countHeaderOrphans(t, db, 250))
	assert.EqualValues(t, 250, old.headerBase)
}

// The sweep visits at most headerSweepBudget heights per call.
func TestPruneHeaderSweepIsBudgeted(t *testing.T) {
	defer func(b int64) { headerSweepBudget = b }(headerSweepBudget)
	headerSweepBudget = 100

	const maxAge = 1000
	state := pruneTestState(t, maxAge)
	db := dbm.NewMemDB()
	bs := NewBlockStore(db)
	saveBlocks(t, bs, state, 1, 1600, 0)
	_, _, err := bs.PruneBlocks(501, at(state, 600))
	require.NoError(t, err)
	require.Equal(t, 500, countHeaderOrphans(t, db, 501))

	// All 500 have expired now; each call may delete only 100.
	for call := 1; call <= 5; call++ {
		_, _, err = bs.PruneBlocks(501, at(state, 1600))
		require.NoError(t, err)
		assert.Equal(t, 500-100*call, countHeaderOrphans(t, db, 501), "after call %d", call)
	}
}

// The sweep never deletes a header or commit still inside the evidence age,
// even far below base.
func TestPruneHeaderSweepKeepsEvidence(t *testing.T) {
	state := pruneTestState(t, 100)
	db := dbm.NewMemDB()
	bs := NewBlockStore(db)
	saveBlocks(t, bs, state, 1, 400, 0)
	_, _, err := bs.PruneBlocks(300, at(pruneTestState(t, 1000), 300))
	require.NoError(t, err)
	require.Equal(t, 299, countHeaderOrphans(t, db, 300), "all inside the evidence age")

	// At height 350 only heights below 250 have expired.
	_, _, err = bs.PruneBlocks(300, at(state, 350))
	require.NoError(t, err)
	assert.Zero(t, countHeaderOrphans(t, db, 250))
	for h := int64(250); h < 300; h++ {
		assert.Equal(t, 3, headerKeys(t, db, h), "height %d is inside the evidence age", h)
	}
}

// ---------------------------------------------------------------------------
// Background compaction

type compactCall struct{ start, limit string }

// recordingDB records Compact calls; block, if set, holds every Compact until
// it is closed.
type recordingDB struct {
	dbm.DB
	mtx     sync.Mutex
	calls   []compactCall
	block   chan struct{}
	entered chan struct{} // receives once a Compact call is waiting on block
}

func (r *recordingDB) Compact(start, limit []byte) error {
	if r.block != nil {
		select {
		case r.entered <- struct{}{}:
		default:
		}
		<-r.block
	}
	r.mtx.Lock()
	defer r.mtx.Unlock()
	r.calls = append(r.calls, compactCall{string(start), string(limit)})
	return r.DB.Compact(start, limit)
}

func (r *recordingDB) callsFor(prefix string) []compactCall {
	r.mtx.Lock()
	defer r.mtx.Unlock()
	var out []compactCall
	for _, c := range r.calls {
		if len(c.start) >= len(prefix) && c.start[:len(prefix)] == prefix &&
			// "C:" must not match "SC:" or "EC:": the height follows the prefix.
			c.start[len(prefix)] >= '0' && c.start[len(prefix)] <= '9' {
			out = append(out, c)
		}
	}
	return out
}

func waitIdle(t *testing.T, bs *BlockStore) {
	t.Helper()
	require.Eventually(t, bs.compactor.idle, 30*time.Second, 5*time.Millisecond)
}

// covered checks that the compacted ranges of a prefix hold every key of the
// heights [from, to) and that each range stays within one digit length.
func covered(t *testing.T, calls []compactCall, prefix, sep string, from, to int64) {
	t.Helper()
	require.NotEmpty(t, calls, prefix)
	for _, c := range calls {
		a, err := strconv.ParseInt(c.start[len(prefix):len(c.start)-len(sep)], 10, 64)
		require.NoError(t, err, c.start)
		require.True(t, len(c.limit) > len(prefix) && c.limit[len(c.limit)-1] == '\xff', c.limit)
		last, err := strconv.ParseInt(c.limit[len(prefix):len(c.limit)-1-len(sep)], 10, 64)
		require.NoError(t, err, c.limit)
		assert.Equal(t, len(strconv.FormatInt(a, 10)), len(strconv.FormatInt(last, 10)),
			"range %q..%q crosses a power of ten", c.start, c.limit)
	}
	for h := from; h < to; h++ {
		key := prefix + strconv.FormatInt(h, 10) + sep
		if sep != "" {
			key += "0" // part 0
		}
		in := false
		for _, c := range calls {
			if key >= c.start && key < c.limit {
				in = true
				break
			}
		}
		require.True(t, in, "key %q of a pruned height is in no compacted range", key)
	}
}

// Pruning hands the emptied ranges to the background compactor, which
// compacts every pruned height's keys, split at powers of ten, and saves its
// cursor.
func TestCompactionCoversPrunedRanges(t *testing.T) {
	const maxAge = 100
	state := pruneTestState(t, maxAge)
	rdb := &recordingDB{DB: dbm.NewMemDB()}
	bs := NewBlockStore(rdb, WithCompaction(true, 100))
	bs.compactor.pause = 0
	saveBlocks(t, bs, state, 1, 1500, 0)

	_, _, err := bs.PruneBlocks(1200, at(state, 1500))
	require.NoError(t, err)
	waitIdle(t, bs)

	// Everything below 1200 has expired, so headers go with the bodies.
	// Heights 1..999 have fewer digits than the live ones (1200..1500), so
	// their key ranges also hold live keys ("P:1" < "P:1300:0" < "P:9") and
	// are skipped; 1000..1199 is compacted.
	require.EqualValues(t, 1200, bs.headerBase)
	covered(t, rdb.callsFor("P:"), "P:", ":", 1000, 1200)
	covered(t, rdb.callsFor("SC:"), "SC:", "", 1000, 1200)
	covered(t, rdb.callsFor("H:"), "H:", "", 1000, 1200)
	covered(t, rdb.callsFor("C:"), "C:", "", 1000, 1200)
	covered(t, rdb.callsFor("EC:"), "EC:", "", 1000, 1200)
	noLiveKeys(t, rdb, 1200, 1500)

	// The cursor is saved: a reopened store only compacts what is new.
	require.NoError(t, bs.Close())
	rdb2 := &recordingDB{DB: rdb.DB}
	bs2 := NewBlockStore(rdb2, WithCompaction(true, 100))
	bs2.compactor.pause = 0
	assert.EqualValues(t, 1200, bs2.compactor.bodyDone)
	assert.EqualValues(t, 1200, bs2.compactor.headerDone)
	_, _, err = bs2.PruneBlocks(1300, at(state, 1500))
	require.NoError(t, err)
	waitIdle(t, bs2)
	for _, c := range rdb2.callsFor("P:") {
		assert.GreaterOrEqual(t, c.start, "P:1200:", "recompacted %q", c.start)
	}
	covered(t, rdb2.callsFor("P:"), "P:", ":", 1200, 1300)
	noLiveKeys(t, rdb2, 1300, 1500)
}

// noLiveKeys checks that no compacted range holds a key of a height in
// [from, to]: compacting a range the node still writes into never ends.
func noLiveKeys(t *testing.T, r *recordingDB, from, to int64) {
	t.Helper()
	r.mtx.Lock()
	defer r.mtx.Unlock()
	for h := from; h <= to; h++ {
		n := strconv.FormatInt(h, 10)
		for _, key := range []string{"P:" + n + ":0", "SC:" + n, "H:" + n, "C:" + n, "EC:" + n} {
			for _, c := range r.calls {
				require.False(t, key >= c.start && key < c.limit,
					"compacted range %q..%q holds live key %q", c.start, c.limit, key)
			}
		}
	}
}

func TestOverlapsLive(t *testing.T) {
	for _, tc := range []struct {
		a, b, liveLow, top int64
		want               bool
	}{
		{1, 10, 1200, 1500, true},                     // "H:1".."H:9\xff" holds "H:1200".."H:1500"
		{10, 100, 1200, 1500, true},                   // "H:12".."H:15" prefixes
		{100, 1000, 1200, 1500, true},                 // "H:120".."H:150" prefixes
		{1000, 1200, 1200, 1500, false},               // same digits, all below the live heights
		{100, 110, 1200, 1500, false},                 // prefixes 120..150 are not in 100..109
		{1000000, 1001000, 1317000, 1617000, false},   // dev01: one digit count throughout
		{9990000, 9991000, 10000000, 10300000, false}, // just past a power of ten: "999" vs "100".."103"
		{1000000, 1001000, 10000000, 10300000, true},  // "1000" prefixes of 10,000,000..
		{50, 60, 60, 99, false},
		{50, 60, 55, 99, true}, // defensive: the range itself is live
	} {
		assert.Equal(t, tc.want, overlapsLive(tc.a, tc.b, tc.liveLow, tc.top), "%+v", tc)
	}
}

// On a real goleveldb, with a block saved and pruned at every height as a node
// does, the compactor finishes run after run. A range holding live keys would
// keep goleveldb's CompactRange going for as long as blocks are written.
func TestCompactionKeepsUpWhileWriting(t *testing.T) {
	db, err := dbm.NewGoLevelDB("blockstore", t.TempDir())
	require.NoError(t, err)
	state := pruneTestState(t, 300)
	bs := NewBlockStore(db, WithCompaction(true, 100))
	bs.compactor.pause = 0
	defer bs.Close()
	saveBlocks(t, bs, state, 1, 49, 4096)
	for h := int64(50); h <= 1500; h++ {
		saveBlocks(t, bs, state, h, h, 4096)
		_, _, err := bs.PruneBlocks(h-49, at(state, h))
		require.NoError(t, err)
		time.Sleep(2 * time.Millisecond) // a block every few ms, not a busy loop
	}
	c := bs.compactor
	c.mtx.Lock()
	runs, bodyDone, bodyTo := c.runs, c.bodyDone, c.bodyTo
	c.mtx.Unlock()
	t.Logf("while writing: runs %d, bodies compacted below %d of %d", runs, bodyDone, bodyTo)
	assert.GreaterOrEqual(t, runs, int64(8), "the compactor stopped finishing its runs")
	// Within a run or two of what is pruned.
	assert.GreaterOrEqual(t, bodyDone, bodyTo-300, "the compactor fell behind")
}

// Below the interval nothing is compacted.
func TestCompactionWaitsForInterval(t *testing.T) {
	state := pruneTestState(t, 10)
	rdb := &recordingDB{DB: dbm.NewMemDB()}
	bs := NewBlockStore(rdb, WithCompaction(true, 500))
	bs.compactor.pause = 0
	saveBlocks(t, bs, state, 1, 400, 0)
	_, _, err := bs.PruneBlocks(300, at(state, 400))
	require.NoError(t, err)
	waitIdle(t, bs)
	assert.Empty(t, rdb.callsFor("P:"))
}

// Compaction never runs on the pruning (commit) path, and Close waits for it.
func TestCompactionRunsInTheBackground(t *testing.T) {
	state := pruneTestState(t, 10)
	rdb := &recordingDB{DB: dbm.NewMemDB(), block: make(chan struct{}), entered: make(chan struct{}, 1)}
	bs := NewBlockStore(rdb, WithCompaction(true, 10))
	bs.compactor.pause = 0
	saveBlocks(t, bs, state, 1, 200, 0)

	done := make(chan struct{})
	go func() {
		_, _, err := bs.PruneBlocks(150, at(state, 200))
		assert.NoError(t, err)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("PruneBlocks waited for compaction")
	}
	select {
	case <-rdb.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("no compaction started")
	}
	require.False(t, bs.compactor.idle(), "compaction should be running")

	closed := make(chan struct{})
	go func() {
		assert.NoError(t, bs.Close())
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while a compaction was running")
	case <-time.After(200 * time.Millisecond):
	}
	close(rdb.block)
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("Close did not return")
	}
}

func dirSize(t *testing.T, dir string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		n += info.Size()
		return nil
	}))
	return n
}

// On a real goleveldb, pruning alone does not give the space back; the
// background compaction does, while the store stays open and in use.
func TestCompactionGivesSpaceBackOnGoLevelDB(t *testing.T) {
	for _, compact := range []bool{false, true} {
		t.Run("compact="+strconv.FormatBool(compact), func(t *testing.T) {
			const (
				top    = 2000
				retain = 200
			)
			state := pruneTestState(t, 10)
			dir := t.TempDir()
			db, err := dbm.NewGoLevelDB("blockstore", dir)
			require.NoError(t, err)
			bs := NewBlockStore(db, WithCompaction(compact, 1000))
			if compact {
				bs.compactor.pause = 0
			}
			saveBlocks(t, bs, state, 1, top, 32*1024)
			full := dirSize(t, dir)

			// Prune at every height, as a node does.
			for h := int64(top - 400); h <= top; h++ {
				_, _, err := bs.PruneBlocks(h-retain+1, at(state, h))
				require.NoError(t, err)
			}
			if compact {
				waitIdle(t, bs)
			}
			// Keep writing for a while so goleveldb's own compactions run.
			saveBlocks(t, bs, state, top+1, top+100, 1024)
			after := dirSize(t, dir)
			t.Logf("block store: %d MB full, %d MB after pruning %d of %d heights",
				full>>20, after>>20, top-retain, top)

			if compact {
				assert.Less(t, after, full/4, "compaction should give the pruned space back")
			} else {
				assert.Greater(t, after, full/2, "without compaction goleveldb keeps the space (test premise)")
			}
			require.NoError(t, bs.Close())
		})
	}
}
