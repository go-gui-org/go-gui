// Package ibus is a minimal input-method client spoken over D-Bus.
//
// It exists so the X11 backend can support IME (CJK and anything else
// driven by an input method) without XIM, which has no pure-Go
// implementation. It speaks the IBus protocol, which IBus and fcitx 5
// serve, and falls back to fcitx's own InputContext1 interface, which is
// the one fcitx 4 has (#1646).
//
// Only the input-context half of each API is implemented: enough to
// forward key events, receive preedit and commit, and tell the panel
// where the caret is. Candidate windows are left to the IME panel.
package ibus
