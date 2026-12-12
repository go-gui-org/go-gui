//go:build (unix || windows) && !ios && !android

package instance

import (
	"fmt"
	"io"
)

// forward sends args to the primary over conn and waits for its
// acknowledgement, so a secondary exits only once the primary has the
// arguments.
func forward(conn io.ReadWriteCloser, args []string) error {
	defer func() { _ = conn.Close() }()
	if err := writeMsg(conn, args); err != nil {
		return fmt.Errorf("instance: forward: %w", err)
	}
	var ack [1]byte
	// A failed read and a wrong reply are two cases. Only the first has
	// an error to wrap; formatting a nil error with %w prints "%!w(<nil>)".
	if _, err := io.ReadFull(conn, ack[:]); err != nil {
		return fmt.Errorf("instance: forward: no acknowledgement: %w", err)
	}
	if ack[0] != ackByte {
		return fmt.Errorf("instance: forward: acknowledgement byte %#x, want %#x",
			ack[0], ackByte)
	}
	return nil
}
