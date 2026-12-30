# Tooltip gap, custom card and quick re-show

Issue #1721. Status: **shipped**

## Decision

`WithTooltipCfg` takes `Card func(*Window) []View`, `OffsetX` and `OffsetY`.

- A closed tooltip builds no card, so a window full of tooltips pays nothing.
- The offsets have the same names and meaning as on `TooltipCfg`.
- The default card is 4 px from its control, on the side that `Anchor` and
  `TieOff` put it. The old default of -3 on both axes overlapped the control and
  moved the card sideways.
- While a `WithTooltip` card is open, or for 300 ms after it closes, the next
  hover opens at once. A hover that never opened a card does not count.

The gap and the re-show time are not public: no caller needs to change them. The
RichText run tooltip (`gui/view_rtf.go`) builds its own popup and keeps its
position and delay.

## Rejected Approaches

- **`Card []View` and `Gap`.** The card is built each frame, also while closed.
  `Gap` cannot move a card sideways, and toolbars still wait at each button.
- **A nested `Tooltip TooltipCfg`.** The card is built each frame, and `Delay`,
  `TextStyle` and `ID` would be there but not read.
- **`OverlayCfg` on `WithTooltip`.** It breaks callers of `Anchor` and `TieOff`,
  and its dismiss fields have no meaning for a hover card.
- **A public re-show time or theme token.** No caller needs one yet.
