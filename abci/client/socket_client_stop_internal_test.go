package abcicli

import (
	"testing"
	"time"

	"github.com/cometbft/cometbft/abci/types"
)

func requireReleased(t *testing.T, reqres *ReqRes) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		reqres.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request was never released: its caller would wait forever")
	}
}

// TestTrackRequestAfterFlushReleasesIt covers the send routine picking a
// request off the queue while the client stops: the stop's flush did not see
// it (it had left the queue) and it is not tracked yet. It used to be dropped
// silently, and its caller waited forever.
func TestTrackRequestAfterFlushReleasesIt(t *testing.T) {
	cli := NewSocketClient("unix:///nonexistent.sock", false).(*socketClient)
	cli.flushQueue() // what OnStop does

	reqres := NewReqRes(types.ToRequestFinalizeBlock(&types.RequestFinalizeBlock{}))
	if cli.trackRequest(reqres) {
		t.Fatal("a request reaching the send routine after the stop must not be sent")
	}
	requireReleased(t, reqres)
}

// TestQueueRequestAfterFlushIsRefused covers a request queued after the
// stop's flush: nothing reads the queue any more.
func TestQueueRequestAfterFlushIsRefused(t *testing.T) {
	cli := NewSocketClient("unix:///nonexistent.sock", false).(*socketClient)
	cli.flushQueue()

	reqres, err := cli.queueRequest(t.Context(), types.ToRequestFlush())
	if err == nil {
		// Without the fix the request sits in the queue and nobody releases it.
		requireReleased(t, reqres)
		t.Fatal("a request queued after the stop must be refused")
	}
}

// TestFlushQueueReleasesEachRequestOnce checks that a response arriving after
// the stop's flush cannot release a request a second time (sync.WaitGroup
// panics on a negative counter).
func TestFlushQueueReleasesEachRequestOnce(t *testing.T) {
	cli := NewSocketClient("unix:///nonexistent.sock", false).(*socketClient)
	reqres := NewReqRes(types.ToRequestEcho("x"))
	cli.reqSent.PushBack(reqres)

	cli.flushQueue()
	requireReleased(t, reqres)

	err := cli.didRecvResponse(types.ToResponseEcho("x"))
	if err == nil {
		t.Fatal("a response after the flush must be unexpected, not matched to a released request")
	}
}
