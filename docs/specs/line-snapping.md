# Lines at fractional device scales

Issue #1436. Status: **landed**. Follows #1434.

## Problem

Backends round each device edge of a box. A 1 px line was then 1 or 2 device
pixels thick by position (#1434). The first fix moved one edge of a marked line
in the backend. The box beside the line did not move with it, so a 1 px seam
showed, or a fill erased part of a border (#1436). A backend cannot see the
neighbors of a line.

## Decision

Layout gives a marked line (`SnapRule`) a width of whole device pixels:
`round(width*scale)/scale`, at least one pixel. The backends round edges in one
way for all boxes. Because `round(p*s+n) - round(p*s) = n` for a whole `n`, the
line has one thickness at every position, and neighbors share its edges.

- `snapRuleShape` (`gui/snap_rule.go`) runs at layout generation. It changes the
  border width, or the short side of a fill with no border.
- Table and data grid snap their border width first, because their negative
  spacing and column math must use the same value.
- `SnapRect` moves an exact half pixel up, because the two edges of a line are
  different float32 sums.
- A backend that changes `Window.BackingScale` calls `InvalidateLayout`.

## Limits

- At a fractional scale, a marked line changes the logical layout by a fraction
  of a pixel.
- A box that overlaps a marked border by the unsnapped width does not meet it.
- The first frame of a window is laid out before the scale is known. The first
  draw requests a second layout.
- A position that is within one float32 step of the rounding point can still put
  the two edges of a line on different sides of it.

## Rejected Approaches

- **Move one edge of the line in the backend** (the #1434 form). It leaves the
  seam on one side. To move the other edge only changes the side.
- **Widen the line to cover the seam.** The thickness varies again.
- **Pass the snapped edges of each line to its neighbors in a render pass.** It
  needs new `RenderCmd` fields, per-frame scratch and a neighbor search. A
  missed neighbor keeps the seam.
- **Snap all layout positions to device pixels.** It changes text placement,
  every widget's geometry and custom drawing.
