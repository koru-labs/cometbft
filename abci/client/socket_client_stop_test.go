package abcicli_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abcicli "github.com/cometbft/cometbft/abci/client"
	"github.com/cometbft/cometbft/abci/server"
	"github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/libs/service"
)

// setupUnixClientServer is setupClientServer over a unix socket in a fresh
// directory, so the test never takes a TCP port.
func setupUnixClientServer(t *testing.T, app types.Application) (service.Service, abcicli.Client) {
	t.Helper()

	// os.MkdirTemp, not t.TempDir: macOS caps a socket path at 104 bytes.
	dir, err := os.MkdirTemp("", "abci")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	addr := fmt.Sprintf("unix://%s", filepath.Join(dir, "app.sock"))

	s := server.NewSocketServer(addr, app)
	require.NoError(t, s.Start())
	t.Cleanup(func() {
		if s.IsRunning() {
			_ = s.Stop()
		}
	})

	c := abcicli.NewSocketClient(addr, true)
	require.NoError(t, c.Start())
	t.Cleanup(func() {
		if c.IsRunning() {
			_ = c.Stop()
		}
	})
	return s, c
}

// returnsWithin runs call and fails the test if it does not return within d.
func returnsWithin(t *testing.T, d time.Duration, what string, call func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- call() }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		t.Fatalf("%s did not return within %v: the request was lost", what, d)
		return nil
	}
}

// TestFinalizeBlockAfterAppDiedReturnsError is the dev01 incident of
// 2026-12-12: the application died while CometBFT was about to send
// FinalizeBlock. The client had already stopped on the EOF and flushed its
// queues; the request queued after that was never answered nor released, so
// consensus waited for it forever and the node could not shut down.
func TestFinalizeBlockAfterAppDiedReturnsError(t *testing.T) {
	s, c := setupUnixClientServer(t, types.NewBaseApplication())

	// Make sure the connection works first.
	_, err := c.Echo(context.Background(), "hello")
	require.NoError(t, err)

	// The application goes away: the client reads EOF and stops itself.
	require.NoError(t, s.Stop())
	select {
	case <-c.Quit():
	case <-time.After(5 * time.Second):
		t.Fatal("client did not stop after the server closed the connection")
	}

	// Consensus now calls FinalizeBlock, as it did at height 2,163,557.
	err = returnsWithin(t, 2*time.Second, "FinalizeBlock", func() error {
		_, err := c.FinalizeBlock(context.Background(), &types.RequestFinalizeBlock{Height: 1})
		return err
	})
	require.Error(t, err, "a request to a stopped client must fail, not succeed with no response")
	require.ErrorIs(t, err, c.Error(), "the error names why the client stopped")
}

// TestEveryCallReturnsWhenAppDies kills the application at a different moment
// in each round while a caller keeps sending FinalizeBlock, the way consensus
// does. Every call must return; none may wait forever.
func TestEveryCallReturnsWhenAppDies(t *testing.T) {
	const rounds = 300
	for i := range rounds {
		s, c := setupUnixClientServer(t, types.NewBaseApplication())

		callerDone := make(chan struct{})
		go func() {
			defer close(callerDone)
			for {
				if _, err := c.FinalizeBlock(context.Background(), &types.RequestFinalizeBlock{Height: 1}); err != nil {
					return
				}
			}
		}()

		// Let a few calls through, then pull the application away mid-stream.
		time.Sleep(time.Duration(i%7) * 100 * time.Microsecond)
		require.NoError(t, s.Stop())

		select {
		case <-callerDone:
		case <-time.After(2 * time.Second):
			t.Fatalf("round %d: a FinalizeBlock call never returned after the application died", i)
		}
		_ = c.Stop()
	}
}
