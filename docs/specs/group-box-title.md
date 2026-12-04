# Group-box titles

Issue #1238. Status: **implemented**.

## Problem

`ContainerCfg.Title` draws a label in a container's top border, like an HTML
fieldset legend (any corner since `TitleCorner`, below). `addGroupBoxTitle`
built it as two `Float` children, an eraser rectangle and a text shape,
positioned half the label's height above the box.

Floats are lifted out of the tree into layers drawn above it, sorted by
`FloatZIndex` and then by tree order. Every popup defaults to Z 0, so the title
was drawn over any tooltip, `Select` or `Combobox` list, menu or context menu
whose owner came earlier in the tree. The report was a tooltip on a button,
covered by the title of the radio group below it.

Being a float did more harm than the draw order:

- **Clipping.** A float escapes every ancestor clip. A titled box scrolled out
  of a viewport kept drawing its title over the header above, or below the
  footer.
- **Transforms.** A float is placed from its anchor's layout box, so the title
  of a rotated or scaled box stayed behind, unrotated.
- **Hover.** The title layer sat above the main tree in the hit test, so it took
  the hover state of whatever lay under it.
- **Disabled.** Floats are not stamped by `layoutDisables`, so the eraser was
  dimmed by hand, and the dimmed eraser let the border show through the title.

`TitleBG` defaulted to transparent, so an app that did not set it got the border
line through its title. Its doc said it must match the parent's background, and
`RadioButtonGroupCfg.TitleBG` had no doc at all.

## Decision

The code is in `gui/group_box_title.go`.

**The container draws its title itself.** The text shape hangs off
`Shape.fx.groupTitle` (with `titleBG` beside it), not off `Shape`, which sits at
312 of the 320 bytes `TestShapeFitsSizeClass` allows; it is the `imageSurface`
precedent. `renderLayoutDepth` draws the container's own shape, then calls
`renderLayoutChildren`, which opens the clip, stencil, clip-radius and
quarter-turn brackets around the children and closes them as it returns, then
calls `renderGroupBoxTitle`. So the title is drawn after the children, in the
parent's clip, but inside the box's transform and filter brackets. It is in the
main layer, under every popup, and it turns and filters with its box.

The split is not cosmetic. A first version deferred `renderGroupBoxTitle` inside
`renderLayoutDepth`. That was the function's eighth `defer`, with two `return`
statements, past the compiler's limits for open-coded defers (eight defers, and
defers times returns at most 15). Every defer in this per-shape, per-frame
function became a runtime record, about 15–19% slower on the flat render
benchmark. Check with `go build -gcflags=-d=defer ./gui/`.

**The box reserves room for its title.** With only the first change, a title
obeyed its parent's clip but still stuck out above its box. A scroll viewport
clips its children to its content box, so the first titled box in any scroll
view lost the top half of its title at rest; a `RotatedBox`, which clips at its
child's edges, did the same. Now `containerBody` draws the fill, shadow, border
and rounded stencil half the label's height below the box's top, and
`addGroupBoxTitle` sets the top padding so the content starts below the label:
half the label's first line above the border, plus the caller's padding or the
rest of the label, whichever is larger. Both follow the label's measured height,
so a larger title font reserves more. A box sized by its content grows; a box
with a fixed or filling height keeps its size and its content area shrinks, the
breaking part of the change. HTML fieldsets, Win32 group boxes and GTK frames
all use this model.

A title with a newline is measured whole, since every renderer breaks a line
there; `TextHeight` is called only then. Its first line sits on the border, and
`shapeEffects.titleBand` keeps half that line, because the label's height is no
longer twice the band.

The label starts `groupTitleInset` from the leading edge, or at the corner's
radius when that is larger (`groupTitleLead`, clamped to half the body's shorter
side as the renderers clamp it), so neither the label nor its eraser sits on the
curve: an eraser in the box's fill there squared off the corner. In a
right-to-left box the label mirrors to the right edge with the same inset.

A `Circle` draws its circle in the body too, so its title sits on the line the
circle's top touches, as it did as a float. Its border rings that circle instead
of stroking the body, which a band leaves wider than tall, and its clip radius
and its `ClipContents` mask are that circle too. One helper, `circleRing`,
places it for all four. The mask used the container's corner radius before, a
rounded square around every `Circle`, titled or not.

**An unset `TitleBG` takes the color drawn under the border.** The border lies
at the top of the box's body, so the default eraser covers the label from the
border line down, and starts half a border width higher because the web and PDF
backends centre a stroke on its path, but not above the box, which a border
thicker than the label would reach. It ends at the body's bottom in a box
shorter than the label. `backdropColor` composites the fills drawn there, the
box's own first and then its ancestors', as `renderContainer` paints them
(opacity, the disabled dim, a hover fill), down to the first opaque one or the
window's clear color. It gives up, and no eraser is drawn, at a gradient or
shader fill, at the box's own blurred fill (its soft top edge lies under the
eraser), at a non-container ancestor, past a `ColorFilter` (the eraser is drawn
inside the filter, the fills further out are not), at a float that is not opaque
(a lifted float's `Parent` still points into the tree it hangs from), and on a
see-through window. It also draws none when the box has no border to hide. An
explicit `TitleBG` is a patch behind the whole label, painted as given, never
dimmed; `ColorTransparent` turns the eraser off.

A box an overflowing row hid (`shapeNone`) draws no title, and a title whose ink
is invisible (`ColorBorder` transparent beside a `BorderGradient`) draws
nothing, so no eraser cuts a gap in the border.

An empty titled box keeps its padding (`hasLayoutContent`): the sizing passes
collapse a container with no children to 0 on its cross axis, which a closed
`Sidebar` relies on, and the float children used to keep a group box out of that
rule. The clip radius a rounded clipping box hands its images
(`resolveClipRadius`) measures from the body's corner, not the box's.

## Title corner

Issue #1409. Status: **implemented**.

`ContainerCfg.TitleCorner` picks one of four corners: `TitleTopStart` (zero, the
behavior above), `TitleTopEnd`, `TitleBottomStart` and `TitleBottomEnd`. Start
and end are logical, so RTL swaps them. A value outside the constants acts as
`TitleTopStart`.

A bottom corner is the vertical mirror of the top: the label's last line is
centred on the bottom border, `containerBody` gives up the band at the bottom,
the bottom padding grows, and the default eraser covers the label from the
border up. The horizontal scrollbar sits at the box's bottom edge, so it moves
up by the label's height (`groupTitleFootprint`).

Rejected:

- **Reuse `FloatAttach` as a title anchor.** It names physical left and right,
  which would stop the title from mirroring under RTL, and five of its nine
  values (middle and centre) mean nothing for a border label.
- **Two bools, `TitleBottom` and `TitleEnd`.** One choice split over two fields,
  and less easy to find than four named corners.
- **Centre positions.** Not asked for. The enum can take them later.

## What it does not do

- A title wider than its box still overhangs the side away from its corner, and
  a clipping parent cuts what overhangs it; the box's width does not count the
  title.
- A box whose fixed height is under its title's does not shrink the title: the
  label and an explicit `TitleBG` patch hang below the box (above it at a bottom
  corner), like any content too big for a box that does not clip. Trimming only
  the patch would leave the overhanging text without its ground, and clipping
  the label would hide the title the reservation exists to show.
- Siblings drawn underneath, as in a `Stack`, are not part of the backdrop: the
  eraser takes the container's color over them. Set `TitleBG` there.
- There is no per-box title style; every title uses the theme's
  `TextStyleTitleSmall`.
- The title is not in the accessibility tree; it was not before either.

## Rejected approaches

- **Raise the tooltip's default `FloatZIndex`.** Fixes the report only. Select,
  Combobox, menus and context menus stay under titles, and the clipping and
  transform defects remain.
- **Give the title floats a Z below every popup.** A titled box inside a
  floating panel would draw its title under its own panel, and the clipping
  defects remain.
- **Keep the title as children, out of flow (`outOfFlow`), drawn after the
  content.** Children are positioned from the flow cursor, which includes the
  scroll offset and alignment, so each title shape needed a positioning hook,
  and a titled container that clips (any scrolling group box) cut its own title
  off, because its children draw inside its content box.
- **Keep the overhang and draw the title in the clipping parent's padding box,
  as scrollbars do.** Still cut by a parent with no padding (`RotatedBox`), a
  title scrolled past the edge lingers in the padding after its border is gone,
  and the title still overlaps whatever sits above the box.
- **Clip the default eraser to the box's rounded corner.** The part outside the
  curve would show the parent again, but the curved border still runs through
  the label: the stroke's outer half lies outside that clip.
- **Draw a multi-line title as one line**, a newline as a space, as an HTML
  legend does. Every go-gui renderer breaks a line at a newline; the title would
  be the one text that did not.
- **Cut a gap in the border instead of drawing an eraser.** Exact on any
  background, but it takes three scissored border strokes per box, and a scissor
  is axis-aligned in the window, so it breaks under a rotation or a quarter
  turn.
