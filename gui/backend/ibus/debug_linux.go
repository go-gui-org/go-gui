//go:build linux

package ibus

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// Setting GOGUI_IBUS_DEBUG dumps every raw UpdatePreeditText body, and
// every failed input-context call, to stderr.
//
// Which IBusAttribute marks the focused clause is engine convention
// rather than specification, so the only way to know what an engine
// actually sends is to watch it compose. The attribute shapes in
// text_test.go were captured this way from ibus-mozc; the next engine
// that renders wrongly is diagnosed the same way, which is why this
// outlives the issue that prompted it.
var debugPreedit = sync.OnceValue(func() bool {
	return os.Getenv("GOGUI_IBUS_DEBUG") != ""
})

func debugDumpPreedit(body []any) {
	if !debugPreedit() {
		return
	}
	fmt.Fprintf(os.Stderr, "IBUS preedit body: %#v\n", body)
}

// debugCallFailure reports a failed input-context call and what the
// client did about it. A slow engine is the usual cause of an IME that
// "stops working", and the elapsed time is the evidence (#1556).
func debugCallFailure(method string, elapsed time.Duration, err error, outcome string) {
	if !debugPreedit() {
		return
	}
	fmt.Fprintf(os.Stderr, "IBUS %s failed after %v: %v; %s\n", method, elapsed, err, outcome)
}

// debugCloseDetached reports a Close that left the transport open or
// returned without joining the readers or the writer, so a shutdown
// that leaks a wedged daemon's connection is diagnosable.
func debugCloseDetached(reason string) {
	if !debugPreedit() {
		return
	}
	fmt.Fprintf(os.Stderr, "IBUS Close detached: %s\n", reason)
}

// debugReconnect reports how a background redial ended (#1560).
func debugReconnect(err error) {
	if !debugPreedit() {
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "IBUS redial failed: %v; retrying after backoff\n", err)
		return
	}
	fmt.Fprintln(os.Stderr, "IBUS redial connected; adopting on next call")
}
