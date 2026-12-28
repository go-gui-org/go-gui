//go:build linux && !js && !android

package gl

import (
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// floodSource yields n events and then reports a closed connection.
// closed, when not nil, closes as the source reports the closed connection.
type floodSource struct {
	n      int
	closed chan struct{}
}

func (s *floodSource) WaitForEvent() (xgb.Event, xgb.Error) {
	if s.n == 0 {
		if s.closed != nil {
			close(s.closed)
		}
		return nil, nil
	}
	s.n--
	return xproto.ExposeEvent{}, nil
}

// Once RunAppE has returned, nothing reads the event channel. A forwarder
// with more events than the channel holds must still end, or it and its
// backend stay for the life of the process (#1706).
func TestForwardXEventsEndsWithNoReader(t *testing.T) {
	events := make(chan taggedEvent, 1)
	done := make(chan struct{})
	close(done)
	ended := make(chan struct{})
	go func() {
		forwardXEvents(&Backend{}, &floodSource{n: 500}, events, done)
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("forwarder is still blocked")
	}
}

// Run has the same leak on its own channel: nothing reads it after Run
// returns, and the process goes on.
func TestStartXPumpReleaseLetsThePumpEnd(t *testing.T) {
	src := &floodSource{n: 500, closed: make(chan struct{})}
	_, release := startXPump(src)
	release()
	select {
	case <-src.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("pump is still blocked")
	}
}
