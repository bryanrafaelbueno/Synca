package server

import (
	"errors"
	"net"
	"testing"
	"time"
)

type fakeClient struct {
	written []byte
	err     error
	closed  bool
	onWrite func()
}

func (f *fakeClient) WriteMessage(_ int, data []byte) error {
	if f.onWrite != nil {
		f.onWrite()
	}
	if f.err != nil {
		return f.err
	}
	f.written = append(f.written, data...)
	return nil
}

func (f *fakeClient) Close() error {
	f.closed = true
	return nil
}

func (f *fakeClient) RemoteAddr() net.Addr {
	return nil
}

func TestBroadcastClientsContinuesAfterFailure(t *testing.T) {
	failing := &fakeClient{err: errors.New("connection gone")}
	healthy := &fakeClient{}

	failed := broadcastClients([]clientWriter{failing, healthy}, []byte(`{"ok":true}`))
	if len(failed) != 1 || failed[0] != failing {
		t.Fatalf("failed clients = %v, want only the failing client", failed)
	}
	if !failing.closed {
		t.Fatal("failing client was not closed")
	}
	if string(healthy.written) != `{"ok":true}` {
		t.Fatalf("healthy client received %q", healthy.written)
	}
}

func TestBroadcastDoesNotHoldLockWhileWriting(t *testing.T) {
	server := &WebSocketServer{clients: make(map[clientWriter]struct{})}
	done := make(chan struct{})
	client := &fakeClient{
		onWrite: func() {
			// If broadcast still holds server.mu during I/O, this deadlocks
			// and the test times out instead of returning.
			server.mu.Lock()
			server.mu.Unlock()
			close(done)
		},
	}
	server.clients[client] = struct{}{}

	go server.broadcast([]byte(`{"ok":true}`))

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("broadcast held the server lock while writing to a client")
	}
}
