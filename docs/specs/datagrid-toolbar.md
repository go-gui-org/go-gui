# Spec: data grid toolbar, column chooser and filter row

Issue #1451 (part of #1415). Status: **implemented** (unreleased).

## Problem

The grid stacked a band for each part above its rows: the CRUD buttons, the
quick filter, then the column chooser, which opened as a second band of switches
inside the scroll body. The header was fixed only with `FreezeHeader: true`, so
by default the header and the filter row scrolled away with the rows. The filter
row's inputs had no border, the quick filter had none in the light theme, and
the Columns and CRUD buttons were bare text. Most grids (AG Grid, MUI, Excel
tables) keep the header and the filters in place and put the column picker in a
popup.

## Decision

- `DataGridCfg.FreezeHeader` is a `*bool`. Unset means fixed. The filter row
  joins the header's band, so both stay at the top and scroll sideways with the
  rows. This breaks code that sets it; the migration is in `CHANGELOG.md`.
- One toolbar above the header holds two groups: the search field, the match
  count, Clear and the Columns button; then the CRUD buttons and status. When
  both groups fit, they share one line and the search input grows to
  `dataGridQuickFilterWidth` (240). When they do not, the CRUD group moves to a
  second line. Each line scrolls sideways when even its smallest content is
  wider than the grid, so the toolbar never widens the grid past a narrow parent
  (#1368).
- The Columns button opens a popup: a float under the button that flips above it
  when there is no room. It takes the theme's popover look (`ColorPanel`,
  `ColorBorder`, `RadiusMedium`, `ShadowPopover`), so a `ThemeMaker` theme
  restyles it. It adds no styling API. `DataGridCfg.ColumnChooserMaxHeight` caps
  its height (0 takes 320); past it the popup scrolls.
- A click on the toolbar's empty room goes on to the grid, which takes the
  focus, as for a click on the header's empty room. The old quick filter band
  handed it to its input; the search group now stretches to the CRUD buttons, so
  that put the caret in a field far from the click.
- A wheel over the toolbar scrolls nothing. One over the fixed header or the
  filter row still scrolls the rows.
- The filter row's inputs have a border, set by the new
  `DataGridCfg.SizeBorderFilter` (default: the border of the theme's other
  inputs, so a border set in `ThemeCfg.Input` counts, #1507). `NoBorder` shows
  the old plain cells. In a row too short for a line of text they give up the
  gap around them first, then the border. Since #1456 the header grows to hold a
  line of the filter text with the inputs' border, so a grid gives up only the
  gap.
- The toolbar buttons are theme buttons. `ColorQuickFilter` fills the search
  input, hovered too.
- An app that wants its own toolbar builds it from the controlled `Query` and
  `HiddenColumnIDs`; `examples/data_grid_toolbar/` shows how.

### Line count

The build picks one line or two from what the last frame measured
(`dataGridToolbarAmend`): the room inside a line, and the room one line needs
for both groups with the input at its full width. Neither figure depends on the
line count, so the choice is stable. The first frame has no measure and shows
two lines; when the measure asks for one, the hook asks for one more frame. With
more such toolbars than the measure map holds, a grid whose entry is not in the
full map asks for no frame, as the viewport map does: each frame would evict
another grid's entry, and the requests would not end.

Because the build knows the line count, the scroll math knows the toolbar's
height (`dataGridScrollViewportHeight`) without measuring it.

### Popup keyboard

The popup works like a menu. It keeps the focus and its switches take none: a
key goes to the focused shape only, so a focused switch would get Escape and the
popup would not. Up and Down move the highlighted switch, Space and Enter flip
it, Escape closes the popup and gives the focus back to the button. A click on a
switch flips it and moves the highlight there. When the focus moves anywhere
else, the popup's `AmendLayout` closes it and asks for a frame without it.

Tab closes the popup and hands the focus to the button without consuming the
key, so traversal goes on from the button. The popup is not a tab stop
(`FocusSkip`), and traversal from it would start over at the window's first or
last stop.

The popup grows to `ColumnChooserMaxHeight` (default 320 px), but no more than
the room beside the button when it opened (80 px at least) and no more than the
window, and scrolls past that. A float taller than the window runs past its
edge, and the switches there could not be scrolled into view. It opens at the
top, where the highlight starts. Up and Down scroll the highlighted switch into
view by the least amount: the key handler reads the popup as the last frame
placed it and calls `ScrollVerticalBy`.

The popup is never wider than the window (`dataGridColumnChooserMaxWidth`). A
column title wider than that is cut off at the popup's edge rather than wrapped:
a `Toggle` draws its label on one line, and a label built beside the switch
would lose the switch's hover, cursor and click sound.

## Testing

- `view_data_grid_toolbar_test.go`: the line count and the input width at two
  window widths, the toolbar lines in the viewport, and the popup: open, click,
  keys, Escape, focus loss, a second click on Columns, and a popup of 40
  switches that stops at its height cap and keeps the highlight in view.
- `view_data_grid_chooser_test.go`: the popup in a short window and in a narrow
  one, reopened after a scroll, and left with Tab; a click on a toolbar button's
  bottom edge; more toolbars than the measure map holds.
- `gui/view_scrollbar_hover_test.go`: a hover-only bar with nothing to scroll
  stays hidden, and a bar with nothing to scroll passes a press on.
- `gui/touch_press_idle_bar_test.go`: a sideways swipe from a button's bottom
  edge, under such a bar, scrolls the page around it, with and without drag to
  scroll, as a swipe from the button's middle does; a bar with a custom `Thumb`
  uses its own `MinThumbSize` to decide whether it can scroll.
- `view_data_grid_filter_look_test.go`: the input look with and without a
  border, for a column that cannot be filtered, and in short rows, counting the
  cell's own border; a fixed band too short for the header and the filter row to
  share a line.
- `view_data_grid_row_lines_test.go`: the header and the filter row share one
  line in the fixed band.
- `view_data_grid_narrow_test.go`: a toolbar with the search group in a narrow
  parent scrolls its last control into view.
- Goldens `data_grid_toolbar`, `data_grid_toolbar_two_lines`,
  `data_grid_toolbar_chooser`, `data_grid_filter_row_focus`,
  `data_grid_filter_row_scrolling` and `data_grid_filter_row_plain`, dark and
  light.

## Rejected Approaches

- **Keep `FreezeHeader` a `bool`, header scrolling by default.** The filter row
  would still scroll out of view, which few grids do.
- **A new `ScrollHeader` field and a deprecated `FreezeHeader`.** Two names for
  one setting, for one release cycle, to avoid one compile error per caller.
- **Slot functions for the toolbar parts.** More API, and the scroll math needs
  fixed band heights that a slot cannot promise. The controlled `Query` and
  `HiddenColumnIDs` already let an app build any toolbar.
- **Per-part `Cfg` structs, a `FilterInputsPlain` bool, a `FilterStyle` enum, a
  separate filter border color.** `SizeBorderFilter` and the theme cover the
  cases asked for.
- **A toolbar that only scrolls sideways, or two fixed toolbar lines.** One
  hides controls in a narrow grid, the other wastes a line in a wide one.
- **A `Wrap` container for the toolbar.** It does not stretch a Fill child after
  it breaks a line, so the search input stayed at its minimum. Its smallest
  width is its widest child, which widened the grid in a narrow parent, and in a
  `Fit` grid its width is the one-line sum.
- **Focusable switches in the popup.** Escape on a focused switch never reaches
  the popup's `OnKeyDown`.
- **The chooser as a dropdown or `gui.Popover`.** A dropdown needs a menu button
  (#1415 item 46), `Popover` is #1415 item 49. The internal popup can move to
  either later without an API change.
- **Filter popups in the header (Excel), a filters panel (MUI), a side panel (AG
  Grid).** Larger changes for a later issue.
