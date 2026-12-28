# Click count on pointer presses

Issue #1708. Status: **field and DataGrid done; other detectors planned**

## Problem

A caller could not see a double-click, so each widget timed presses by hand. The
rules differed. DataGrid counted frames, which is wrong: the frame counter
advances only when a frame runs, and an idle window runs few. Two clicks seconds
apart could count as a double-click.

## Decision

`Event.ClickCount int`, set on every pointer press. 0 on every other event and
on keyboard or assistive activation.

- A run continues while the button is the same, the gap is at most 500 ms, and
  the distance is at most 4 px (mouse) or `gestureDoubleTapRadius` (touch).
- A nonzero count from the backend wins, so the system's settings apply. macOS
  gives `clickCount`, web gives `detail`. X11, Wayland and Win32 use the rule
  above.
- The count is per window and position, not per widget. A handler with several
  targets compares its own target.
- The 500 ms and pixel limits apply only where the backend reports no count.

`stampClickCount` (`gui/click_count.go`) runs once per press that reaches
dispatch: a backend press in `handleMouseDownEvent`, a touch press in
`synthMouse`. A press the mouse lock drops is not part of a run. The
`DragScroll` tap replay copies the press's count and does not stamp again.

## Press numbers

`ClickCount` says two presses were quick and close, not that nothing came
between them. A handler with several targets records its target, and without
more it cannot know that the press it sees next is the next press of the window.

`Event.PressSeq uint64` numbers every press that reaches dispatch. It is set and
read like `ClickCount`, except that no backend supplies it. DataGrid needs
`PressSeq == recorded+1` beside its row, cell or column check.

## Rejected

- **`OnDoubleClick` on canvas and container.** A second path for the same press,
  with unclear order and consume rules against `OnClick`, and no triple-click.
- **An exported click-tracker helper.** Each caller keeps its own state and
  picks its own rule, which is the duplication to remove.
- **Timing in frames.** A frame is not a unit of time.
- **Dropping the record at each other press site.** Tried first. A widget takes
  its own press, so the grid never sees one on a filter input or on a button in
  a detail row, and every new control reopens the gap. Reading the focus to
  guess at such a press failed too.
- **Restarting `ClickCount` when the press target changes.** It ties the count
  to widget identity, and targets without an ID would still pair.
- **A time on each record.** A second timer, which ignores the system's setting.

## Remaining

The text widgets (`view_text_select.go`, `view_input_click.go`,
`view_rtf_select.go`, `markdown_select.go`) and the file browser still time
presses themselves.

Windows uses the fixed 500 ms, not `GetDoubleClickTime`.
