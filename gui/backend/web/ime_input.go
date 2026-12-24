//go:build js && wasm

package web

import "syscall/js"

// The hidden <input> that the browser's input method composes into: it exists
// while an editable text has focus, and it sits at the caret.

func (n *nativePlatform) IMEStart() {
	if n.imeInput.Truthy() {
		return
	}
	input := n.doc.Call("createElement", "input")
	input.Set("type", "text")
	input.Call("setAttribute", imeInputAttr, "")
	st := input.Get("style")
	st.Set("position", "absolute")
	st.Set("opacity", "0")
	st.Set("width", "1px")
	st.Set("height", "1px")
	st.Set("pointerEvents", "none")
	st.Set("left", "0px")
	st.Set("top", "0px")
	n.doc.Get("body").Call("appendChild", input)
	n.imeInput = input
	n.imeHavePos = false
	// Not focused here. The gui side calls ShowSoftKeyboard right
	// after IMEStart, and that sets inputmode before the first focus:
	// a mobile browser picks its keyboard at focus, so focusing first
	// would open the text keyboard and then swap it (issue #770).
}

func (n *nativePlatform) IMEStop() {
	if !n.imeInput.Truthy() {
		return
	}
	n.imeInput.Call("remove")
	n.imeInput = js.Value{}
	n.imeHavePos = false
	n.canvas.Call("focus")
}

func (n *nativePlatform) IMESetRect(x, y, _, _ int32) {
	if !n.imeInput.Truthy() {
		return
	}
	pos := [2]int32{x, y}
	if n.imeHavePos && n.imePos == pos {
		return
	}
	n.imePos, n.imeHavePos = pos, true
	st := n.imeInput.Get("style")
	st.Set("left", itoa(int(x))+"px")
	st.Set("top", itoa(int(y))+"px")
}
