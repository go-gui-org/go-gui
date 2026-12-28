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

A handler that pairs presses through its own record must drop the record when a
press lands on something else: the count does not say that nothing came between,
and a record has no age. DataGrid does this in `view_data_grid_click.go` for its
header cells and controls, rows, detail rows, detail toggle and delete button.
The grid root drops it for a press that no child takes, such as on a band row or
the background. A filter input takes its own press, so the grid looks for the
focus there. It reads nothing else into a focus move: `OnSelectionChange` may
move the focus, and a `FocusDisabled` grid cannot keep it. Gaps that remain,
each needing two presses within 4 px of the old target: the pager buttons, a
filter input on a `FocusDisabled` grid (cells), and a filter input that already
had the focus at the first press, such as one that `OnSelectionChange` focused.

## Rejected

- **`OnDoubleClick` on canvas and container.** A second path for the same press,
  with unclear order and consume rules against `OnClick`, and no triple-click.
- **An exported click-tracker helper.** Each caller keeps its own state and
  picks its own rule, which is the duplication to remove.
- **Timing in frames.** A frame is not a unit of time.

## Remaining

The text widgets (`view_text_select.go`, `view_input_click.go`,
`view_rtf_select.go`, `markdown_select.go`) and the file browser still time
presses themselves.

Windows uses the fixed 500 ms, not `GetDoubleClickTime`.
