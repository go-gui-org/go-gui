//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
)

// fakeIMEPlatform is a nativePlatform on a document that has only what
// IMEStart and IMEStop touch. Node has no DOM.
func fakeIMEPlatform() *nativePlatform {
	doc := js.Global().Call("eval", `({
		createElement: () => ({style: {}, setAttribute() {}, remove() {}}),
		body: {appendChild() {}},
	})`)
	canvas := js.Global().Call("eval", `({focus() {}})`)
	return &nativePlatform{doc: doc, canvas: canvas}
}

// The render pass reports the caret on every frame, so an unchanged rect
// must not write to the DOM. A new hidden input starts at 0,0 and must be
// placed even when the rect is the one already sent (#1679).
func TestIMESetRectSkipsUnchanged(t *testing.T) {
	n := fakeIMEPlatform()
	left := func() string { return n.imeInput.Get("style").Get("left").String() }

	n.IMEStart()
	n.IMESetRect(10, 20, 2, 16)
	if got := left(); got != "10px" {
		t.Fatalf("left = %q, want 10px", got)
	}

	// A write would replace the mark.
	n.imeInput.Get("style").Set("left", "mark")
	n.IMESetRect(10, 20, 2, 16)
	if got := left(); got != "mark" {
		t.Fatalf("unchanged rect wrote left = %q", got)
	}
	n.IMESetRect(11, 20, 2, 16)
	if got := left(); got != "11px" {
		t.Fatalf("left after a move = %q, want 11px", got)
	}

	n.IMEStop()
	n.IMEStart()
	n.IMESetRect(11, 20, 2, 16)
	if got := left(); got != "11px" {
		t.Fatalf("left on a new input = %q, want 11px", got)
	}
}
