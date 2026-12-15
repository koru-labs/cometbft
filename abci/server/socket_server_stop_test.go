package server

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/abci/types"
)

// heldListener hands out each accepted connection only once the test lets it,
// so the test can stop the server between Accept and the server registering
// the connection.
type heldListener struct {
	net.Listener
	accepted chan struct{}
	release  chan struct{}
}

func (l *heldListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.accepted <- struct{}{}
	<-l.release
	return conn, nil
}

// TestConnAcceptedWhileStoppingIsClosed: a connection accepted just before
// Stop was registered after OnStop had closed every registered connection,
// and the stopped server kept answering it forever.
func TestConnAcceptedWhileStoppingIsClosed(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ln := &heldListener{Listener: inner, accepted: make(chan struct{}), release: make(chan struct{})}

	srv := NewSocketServerWithListener(ln, types.NewBaseApplication())
	require.NoError(t, srv.Start())

	conn, err := net.Dial("tcp", inner.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })

	<-ln.accepted // Accept has the connection; the server has not registered it
	require.NoError(t, srv.Stop())
	close(ln.release)

	// The server must close the connection, not serve it. A write may already
	// fail on the closed connection; the read below decides.
	_ = types.WriteMessage(types.ToRequestEcho("still there?"), conn)
	_ = types.WriteMessage(types.ToRequestFlush(), conn)
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(2*time.Second)))
	res := &types.Response{}
	err = types.ReadMessage(conn, res)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatal("the stopped server kept the connection open")
	}
	require.Error(t, err, "the stopped server answered: %v", res)
}
