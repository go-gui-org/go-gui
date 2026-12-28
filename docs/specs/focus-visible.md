# Spec: the focus ring shows for keyboard use only

Issue #1720. Status: **implemented**, not yet released.

## Problem

A click on a control left its focus ring on. Every paint site asked only
`w.IsFocus(id)`, and nothing recorded which device the user used last.

## The rule

The window records whether the last input that counts was a press or a key. A
focus cue shows when the control has focus and that input was a key. The cue is
the glow, the outline, the focus border and the focus fill.

- A mouse press, a touch tap and the drag-scroll tap replay set "press". All
  three go through `pressWalk`.
- A key down sets "key". A modifier alone does not. A Ctrl, Alt or Super chord
  does not, so Cmd+C after a click shows no ring. The arrows, Home, End, PageUp
  and PageDown count with any modifier. Tab counts plain or with Shift.
- `SetFocus` from code changes nothing: the last device decides. A dialog that a
  click opens shows no ring on its button until a key.
- A text field shows its cue in both cases, because the cue says where typing
  goes. `InputGroup` does so while its focused segment is a text field.
- An assistive technology's action counts as a key.
- The zero value is "key", so focus set at startup shows its ring.

Paint sites ask `focusCue` or `shapeFocusCue` (`gui/focus_ring.go`). Logic (key
dispatch, caret, IME, blur) asks `IsFocus`. A custom look reads
`InteractionState.FocusVisible`, which is for non-text controls: a look around a
text field reads `Focused` or `FocusWithin`.

The inspector is a dev tool. Its keys, and a press that it takes to pick a
widget, do not change the record.

The Tree focused-row fill, `ListboxRowState.Focused` and the Table active row do
not follow the rule. They show a position in a list, not keyboard focus.

A selectable `Text` draws a caret, so app code that marks its frame from
`IsFocus` is correct to keep the mark after a click. `examples/scroll_demo` does
this.

## Rejected Approaches

- **Store the device with each focus change.** A click on a list and then an
  arrow key does not change focus, so no ring shows. The patch for that is a
  key-down hook, which is the chosen design.
- **`IsFocus` returns false after a click.** Key dispatch, the caret, IME and
  blur commit all read `IsFocus`.
- **A `Cfg` or `Theme` option for always-on rings.** Per-widget flags are out of
  scope in the issue, and there is no request for a theme switch.
- **An exported `Window.IsFocusVisible`.** The only caller outside `gui` that
  paints from `IsFocus` is the selectable text above. A custom control has
  `InteractionState.FocusVisible`. Add the method when a caller needs it.
- **Hide only the glow and keep the focus border.** In a theme with no glow
  (GNOME, WinUI) the border is the ring, so a click still shows it.
