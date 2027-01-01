# Interaction rules

Each rule has an ID. The conformance test uses the same IDs. A rule with a gap
number (G1 to G11) is not obeyed by all widgets yet. See
[components.md](components.md#known-gaps).

## Focus and tab order

- **FOCUS-ORDER**: Tab MUST move focus to the next focusable widget, and
  Shift+Tab to the previous one.
- **FOCUS-REACH**: Each interactive widget SHOULD be a tab stop by default.
- **FOCUS-GROUP**: A group that holds one selection (radio group, segmented
  control, tab bar) MUST be one tab stop. The arrow keys MUST move and select
  inside the group. (G1)
- **FOCUS-VISIBLE**: Keyboard focus MUST show a visible cue. A pointer press
  MUST NOT show the cue on a control that takes no text (#1720).
- **FOCUS-DISABLED**: A disabled widget MUST NOT be a tab stop.

## Activation

- **ACT-SPACE**: Space MUST activate a button, checkbox, switch and radio. The
  key press shows the pressed look, and the key release does the click.
- **ACT-ENTER**: Enter MUST activate a button and a disclosure header. A
  checkbox, switch or radio does not use Enter.
- **ACT-TITLEBAR**: A double-click on a title bar that the app draws SHOULD
  maximize or restore the window. A left press and move MUST move it, unless it
  is the second press of that double-click.

## Navigation keys

- **NAV-ARROW**: The arrow keys MUST move the highlight or the value inside a
  composite widget.
- **NAV-END**: Home and End MUST go to the first and last item of a list, tree,
  menu, tab bar, or to the minimum and maximum of a slider. (G4)
- **NAV-PAGE**: PageUp and PageDown MUST move one page in a list or tree that
  scrolls, and one large step in a slider. (G5)
- **NAV-WRAP**: Tabs, segmented controls, breadcrumbs and menus MUST wrap from
  the last item to the first. Lists, trees and tables MUST stop at the end.
- **TYPE-AHEAD**: A printable character SHOULD move the highlight to the next
  item whose label starts with the typed text. This applies to Select, Listbox,
  Tree and menus. A pause of one second starts a new search. (G6)

## Popups

A popup is a dropdown, menu, popover, calendar, dialog or drawer.

- **POPUP-OPEN**: A closed dropdown MUST open on Enter, Space, Up and Down. (G2)
- **POPUP-ESCAPE**: Escape MUST close the innermost popup. Focus MUST return to
  the widget that opened the popup.
- **POPUP-TAB**: Tab on an open dropdown MUST close it and move focus to the
  next widget. (G3)
- **POPUP-OUTSIDE**: A press outside a non-modal popup SHOULD close it. A press
  outside a dialog MUST close it only when the app sets `ClickOutsideDismiss`.
- **POPUP-HOVER**: The pointer on a popup panel MUST NOT hover a widget under
  the panel.
- **POPUP-MODAL**: A dialog MUST keep focus inside itself. When it closes, focus
  MUST return to the widget that had focus before.
- **POPUP-BLUR**: When the window loses focus, dropdowns and menus MUST close.

## Right-to-left

- **RTL**: Under right-to-left text direction, Left and Right MUST follow the
  direction of the layout on the screen. Up and Down do not change. Tab bars
  obey this rule (#1359). (G7)

## Pointer shape

- **CURSOR**: A control MUST show the arrow cursor. (G11)
  - The pointing hand MUST show only on a text link: a RichLink, a markdown link
    and a breadcrumb.
  - A text field shows the I-beam.
  - A splitter and a column edge show a resize cursor.
  - A surface that the user can drag to scroll shows a grab cursor.

## States

- **STATE-DISABLED**: A disabled widget MUST look dimmed, ignore input, and
  announce the disabled state.
- **STATE-PRESSED**: The pressed fill of a neutral button (default and ghost)
  MUST be `ColorActive`. A filled variant (primary, danger) uses the pressed
  color of its own ramp. See [theme tokens](../theme-tokens.md). (G8)
- **STATE-READONLY**: A read-only field MUST look different from an editable
  field. It keeps focus and text selection, and it announces the read-only
  state. (G9)
- **STATE-INVALID**: An invalid field MUST show an error border and a message,
  and MUST announce the invalid state. A required field MUST announce the
  required state. (G10)

The precedence of the hover, press and focus looks is set by `ColorSet` (#690).
