package gui

import "strings"

// Group-box titles (#1238): ContainerCfg.Title draws a label on the
// container's top or bottom border (ContainerCfg.TitleCorner), like an
// HTML fieldset legend. The label is not a child. It hangs off
// Shape.fx.groupTitle and the container draws it itself, after its
// children and in its parent's clip, so it sits in the main layer under
// every popup and is clipped like its box. As two Float children it was
// drawn over any popup earlier in the tree and escaped every clip. See
// docs/specs/group-box-title.md.

// TitleCorner is the corner of a container that its group-box title
// sits in (ContainerCfg.TitleCorner). Start and end are logical: start
// is the left side in a left-to-right box and the right side in a
// right-to-left one. A value outside the constants acts as
// TitleTopStart.
type TitleCorner uint8

const (
	// TitleTopStart is the top border at the leading edge, the default.
	TitleTopStart TitleCorner = iota
	// TitleTopEnd is the top border at the trailing edge.
	TitleTopEnd
	// TitleBottomStart is the bottom border at the leading edge.
	TitleBottomStart
	// TitleBottomEnd is the bottom border at the trailing edge.
	TitleBottomEnd
)

func (c TitleCorner) isBottom() bool {
	return c == TitleBottomStart || c == TitleBottomEnd
}

func (c TitleCorner) isEnd() bool {
	return c == TitleTopEnd || c == TitleBottomEnd
}

// A group-box title starts groupTitleInset from the side of its corner,
// and its eraser keeps groupTitlePad clear on each side of the text.
const (
	groupTitleInset float32 = 20
	groupTitlePad   float32 = 5
)

// addGroupBoxTitle gives a titled container its label and reserves the
// room it takes. For a top corner, the label's first line is centred on
// the top border. The half above the border is a band at the top of the
// box: the border, fill and shadow are drawn that much lower
// (containerBody). The rest of the label lies where the top padding is,
// and a top padding smaller than that grows to it, so neither the label
// nor its eraser covers the first child. A bottom corner is the mirror:
// the last line is centred on the bottom border, the band is at the
// bottom, and the bottom padding grows. Both amounts follow the label's
// measured height, so a larger title font, or a title with more lines,
// reserves more. The label is then wholly inside the box, where a scroll
// viewport, a clipping parent or a RotatePanel keeps it whole.
func addGroupBoxTitle(title string, corner TitleCorner,
	titleBG, colorBorder Color, w *Window, shape *Shape) {
	if len(title) == 0 {
		return
	}
	// A group-box title is a heading role and takes a title role
	// (visual-refresh §2.2); the border color below is the only
	// restyle.
	ts := guiTheme.TextStyleTitleSmall

	// Every renderer breaks a line at a CR or LF, so a title with one is
	// measured whole; the second measurement is paid only then.
	breaks := strings.ContainsAny(title, "\r\n")
	var textWidth, lineHeight, textHeight float32
	if w != nil && w.textMeasurer != nil {
		textWidth = titleExtent(w.textMeasurer.TextWidth(title, ts))
		lineHeight = titleExtent(w.textMeasurer.FontHeight(ts))
		textHeight = lineHeight
		if breaks {
			// Each height is checked before max, which passes a NaN on.
			textHeight = max(lineHeight,
				titleExtent(w.textMeasurer.TextHeight(title, ts)))
		}
	} else {
		// Fallback for tests without a text measurer.
		textWidth = float32(len(title)) * 8
		lineHeight = 16
		// CR LF is one break, as for the measurer.
		textHeight = lineHeight * float32(1+strings.Count(title, "\n")+
			strings.Count(title, "\r")-strings.Count(title, "\r\n"))
	}
	// Undimmed: renderGroupBoxTitle stamps the container's Disabled,
	// inherited or its own, and renderText dims once (issue #341).
	ts.Color = colorBorder
	// A title with a line break is measured as lines above, so it is
	// drawn as lines: a single-line text shows a break as a space (#1452).
	mode := TextModeSingleLine
	if breaks {
		mode = TextModeMultiline
	}
	// Position, opacity and Disabled are the container's, copied at
	// render, so a render-only frame follows a scroll or a fade.
	text := w.allocShape(Shape{
		shapeType: shapeText,
		Width:     textWidth,
		Height:    textHeight,
		Color:     colorBorder,
		Opacity:   1.0,
		// Both from the view-phase arena: a literal here and &ts each
		// moved to the heap, two allocations per titled container per
		// frame.
		TC: w.allocTextConfig(ShapeTextConfig{
			Text:      title,
			TextStyle: w.allocTextStyle(ts),
			TextMode:  mode,
		}),
	})
	if shape.fx == nil {
		shape.fx = w.allocEffects(shapeEffects{})
	}
	shape.fx.groupTitle = text
	shape.fx.titleBG = titleBG
	half := lineHeight / 2
	shape.fx.titleBand = half
	shape.fx.titleCorner = corner
	sb := shape.SizeBorder
	if !f32IsFinite(sb) || sb < 0 {
		sb = 0
	}
	side := &shape.Padding.Top
	if corner.isBottom() {
		side = &shape.Padding.Bottom
	}
	*side = half + max(*side, textHeight-half-sb)
}

// titleExtent returns a measured title size, or 0 for one that is
// negative or not finite. Such a size would reach the box's padding, its
// body and the place of its scrollbar.
func titleExtent(v float32) float32 {
	if !f32IsFinite(v) || v < 0 {
		return 0
	}
	return v
}

// groupTitleOf returns the title a container draws, or nil. A container
// an overflowing row hid (hideOverflowChild makes it a shapeNone) draws
// none, nor does a title whose ink is invisible: a ColorBorder of
// ColorTransparent beside a BorderGradient leaves nothing to show, and
// an eraser would only cut a gap in the border.
func groupTitleOf(shape *Shape) *Shape {
	fx := shape.fx
	if fx == nil || fx.groupTitle == nil || shape.shapeType == shapeNone {
		return nil
	}
	if fx.groupTitle.TC.TextStyle.Color.A == 0 {
		return nil
	}
	return fx.groupTitle
}

// groupTitleBand returns the height of the band a group-box title
// reserves outside its border: half the title's line on that border,
// capped at the box's height. Zero for a container with no title.
func groupTitleBand(shape *Shape) float32 {
	fx := shape.fx
	if fx == nil || fx.groupTitle == nil {
		return 0
	}
	return max(0, min(fx.titleBand, shape.Height))
}

// groupTitleFootprint returns the height a bottom-corner title takes at
// the foot of its box. Zero for a top corner or no title. A title with
// invisible ink counts: its room is reserved all the same, so the test
// is groupTitleBand's, not groupTitleOf's.
func groupTitleFootprint(shape *Shape) float32 {
	fx := shape.fx
	if fx == nil || fx.groupTitle == nil || !fx.titleCorner.isBottom() {
		return 0
	}
	return fx.groupTitle.Height
}

// groupTitleLead returns how far a title's eraser is from the side of
// its corner: groupTitleInset, or a larger rounded corner's radius, so
// the title and its eraser sit on the straight part of the border.
// Over the curve an eraser in the box's fill would square off the
// corner, and the border would run through the title.
func groupTitleLead(s *Shape) float32 {
	if s.shapeType != shapeRectangle || !(s.Radius > groupTitleInset) {
		return groupTitleInset
	}
	body := containerBody(s)
	// The renderers clamp a radius to half the shorter side.
	return max(groupTitleInset, min(s.Radius, body.Width/2, body.Height/2))
}

// containerBody returns the rectangle a container paints its fill,
// shadow and border over, and its rounded stencil follows: its bounds,
// less the band a group-box title reserves above its top border or
// below its bottom one.
func containerBody(shape *Shape) drawClip {
	b := shapeBounds(shape)
	band := groupTitleBand(shape)
	if band > 0 && !shape.fx.titleCorner.isBottom() {
		b.Y += band
	}
	b.Height -= band
	return b
}

// renderGroupBoxTitle draws a titled container's label over an eraser
// that hides the border line behind it. clip is the parent's: the label
// is inside the box's bounds but outside its content box, so the box's
// own clip would cut it. An end corner puts the label on the right, and
// RTL swaps the two sides, with the same inset.
func renderGroupBoxTitle(layout *Layout, clip drawClip, w *Window) {
	s := layout.Shape
	text := s.fx.groupTitle
	eraserW := text.Width + 2*groupTitlePad - 1
	lead := groupTitleLead(s)
	eraserX := s.X + lead
	corner := s.fx.titleCorner
	if corner.isEnd() != (effectiveTextDir(s) == TextDirRTL) {
		eraserX = s.X + s.Width - lead - eraserW
	}
	// Assigned, not accumulated: a render-only frame draws the same
	// shape again.
	text.X = eraserX + groupTitlePad
	text.Y = s.Y
	if corner.isBottom() {
		// The label ends at the box's bottom, so its last line is
		// centred on the border, one band up.
		text.Y = s.Y + s.Height - text.Height
	}
	text.TextDir = s.TextDir
	text.inheritedDir = s.inheritedDir
	text.Opacity = s.Opacity
	text.Disabled = s.Disabled
	if r, c, ok := groupTitleEraser(layout, eraserX, eraserW, w); ok &&
		rectsOverlap(r, clip) {
		emitRenderer(RenderCmd{
			Kind:  RenderRect,
			X:     r.X,
			Y:     r.Y,
			W:     r.Width,
			H:     r.Height,
			Color: c,
			Fill:  true,
		}, w)
	}
	renderText(text, clip, w)
}

// groupTitleEraser returns the patch that hides the border line behind
// a group-box title, its color, and false when none is drawn. x and
// width place it across the label.
//
// An explicit TitleBG is a patch behind the whole label. A disabled box does
// not dim it, as it stands for the ground behind the box; a faded box fades it
// with everything else. ColorTransparent turns it off.
//
// Unset, the patch is drawn only where there is a border to hide, over
// the label below the border: the border lies at the top of the box's
// body (containerBody), and the band above shows what is behind the box
// anyway. It starts half a border width higher, because the web and
// PDF backends centre a stroke on its path, but never above the box,
// which a border thicker than the label would reach; and it ends at the
// body's bottom in a box shorter than the label. At a bottom corner the
// patch is the mirror: over the label above the border, ending half a
// border width below it but never below the box. Its color is what is
// drawn there (backdropColor), when that is one opaque color; where
// none is, the border shows through as it did before #1238.
func groupTitleEraser(layout *Layout, x, width float32, w *Window) (drawClip, Color, bool) {
	s := layout.Shape
	text := s.fx.groupTitle
	r := drawClip{X: x, Y: text.Y, Width: width, Height: text.Height}
	if bg := s.fx.titleBG; bg.IsSet() {
		if s.Opacity < 1 {
			bg = bg.WithOpacity(s.Opacity)
		}
		return r, bg, bg.A > 0
	}
	if !(s.SizeBorder > 0) ||
		(s.ColorBorder.A == 0 && s.fx.BorderGradient == nil) {
		return r, Color{}, false
	}
	body := containerBody(s)
	var top, bottom float32
	if s.fx.titleCorner.isBottom() {
		top = max(text.Y, body.Y)
		bottom = min(body.Y+body.Height+s.SizeBorder/2, s.Y+s.Height)
	} else {
		top = max(body.Y-s.SizeBorder/2, s.Y)
		bottom = min(text.Y+text.Height, body.Y+body.Height)
	}
	r.Y, r.Height = top, bottom-top
	c, ok := backdropColor(layout, w)
	if !ok || c.A < 255 || !(r.Height > 0) {
		return r, Color{}, false
	}
	return r, c, true
}

// backdropColor composites the fills drawn under the body of layout,
// its own first and then its ancestors', as renderContainer paints them
// (opacity, the disabled dim, a hover fill already applied in arrange),
// down to the first opaque one or else the window's clear color.
//
// It reports false when no one color matches what is drawn there: a
// gradient or shader fill; the box's own blurred fill, whose soft edge
// lies under the patch; an ancestor that is not a container (an
// image, a canvas); whatever shows through a float that is not opaque;
// and fills outside a ColorFilter bracket the patch is drawn inside,
// which the filter changes for the patch but not for them. Siblings
// drawn underneath, as in a Stack, are not seen: the patch takes the
// container's color over them, and TitleBG names the right one.
func backdropColor(layout *Layout, w *Window) (Color, bool) {
	acc := Color{}
	depth := 0
	for p := layout; p != nil; p = p.Parent {
		if overMaxDepth(depth) {
			return Color{}, false
		}
		depth++
		s := p.Shape
		if s == nil {
			continue
		}
		switch s.shapeType {
		case shapeRectangle:
		case shapeNone, shapeText, shapeRTF:
			continue
		default:
			return Color{}, false
		}
		fx := s.fx
		if fx != nil && (fx.Gradient != nil || fx.Shader != nil) {
			return Color{}, false
		}
		if p == layout && fx != nil && fx.BlurRadius > 0 &&
			fx.ColorFilter == nil && s.Color.A > 0 {
			return Color{}, false
		}
		fill := s.Color
		if s.Opacity < 1 {
			fill = fill.WithOpacity(s.Opacity)
		}
		if fillDims(s) {
			fill = dimAlpha(fill)
		}
		acc = acc.Over(fill)
		if acc.A == 255 {
			return acc, true
		}
		// The patch is drawn inside this shape's filter bracket and its
		// own fill too; the fills further out are not.
		if fx != nil && fx.ColorFilter != nil {
			return Color{}, false
		}
		// A lifted float keeps its Parent pointer into the tree it
		// hangs from (layoutRemoveFloatingLayouts), but it is drawn in
		// a layer of its own, over whatever lies at its position. Past
		// it the walk would blend the anchor's ancestors instead.
		if s.Float {
			return Color{}, false
		}
	}
	return acc.Over(w.FrameBackground()), true
}
