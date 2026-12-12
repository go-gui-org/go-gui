//go:build (unix || windows) && !ios && !android

package instance

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

// fakePrimary reads one message from conn and replies with ack. It
// runs on its own goroutine and ends when the reply is written or
// the pipe closes.
func fakePrimary(conn net.Conn, ack []byte) {
	if _, err := readMsg(conn); err != nil {
		return
	}
	if len(ack) > 0 {
		if _, err := conn.Write(ack); err != nil {
			return
		}
	}
	if err := conn.Close(); err != nil {
		return
	}
}

// A primary that replies with the wrong byte gives an error without a
// cause. Before the fix the message ended in "%!w(<nil>)", because the
// read error was nil and was still formatted into the message.
func TestForwardWrongAckByte(t *testing.T) {
	client, server := net.Pipe()
	go fakePrimary(server, []byte{0x00})

	err := forward(client, []string{"a"})
	if err == nil {
		t.Fatal("forward = nil, want an error for a wrong ack byte")
	}
	if msg := err.Error(); strings.Contains(msg, "%!") || strings.Contains(msg, "<nil>") {
		t.Fatalf("forward error = %q, want no formatting of a nil error", msg)
	}
	if errors.Unwrap(err) != nil {
		t.Fatalf("forward error wraps %v, want no cause", errors.Unwrap(err))
	}
}

// A primary that closes without a reply gives an error that wraps the
// read error, so a caller can test it with errors.Is.
func TestForwardNoAckWrapsReadError(t *testing.T) {
	client, server := net.Pipe()
	go fakePrimary(server, nil)

	err := forward(client, []string{"a"})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("forward error = %v, want one that wraps io.EOF", err)
	}
}

// A primary that replies with ackByte gives no error.
func TestForwardAck(t *testing.T) {
	client, server := net.Pipe()
	go fakePrimary(server, []byte{ackByte})

	if err := forward(client, []string{"a"}); err != nil {
		t.Fatalf("forward = %v, want nil", err)
	}
}
