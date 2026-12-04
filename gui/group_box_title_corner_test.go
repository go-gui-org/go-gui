package gui

import (
	"math"
	"testing"
)

// ContainerCfg.TitleCorner puts a group-box title in any of the box's
// four corners. Start and end are logical, so RTL swaps them.

// Each corner, in both directions: where the text and its eraser are
// drawn, which padding grows, and which side of the box the body gives
// up to the title's band. The box is 300 x 100 with no caller padding.
// The test title is one 16 px line, so the band is 8.
func TestGroupBoxTitleCorners(t *testing.T) {
	const band, sb = float32(8), float32(2)
	for _, tc := range []struct {
		name          string
		corner        TitleCorner
		bottom, right bool // right is the LTR side
	}{
		{"top start", TitleTopStart, false, false},
		{"top end", TitleTopEnd, false, true},
		{"bottom start", TitleBottomStart, true, false},
		{"bottom end", TitleBottomEnd, true, true},
		{"out of range", TitleCorner(200), false, false},
	} {
		for _, dir := range []TextDirection{TextDirLTR, TextDirRTL} {
			for _, bg := range []Color{{}, RGB(9, 8, 7)} {
				name := tc.name
				if dir == TextDirRTL {
					name += " rtl"
				}
				if bg.IsSet() {
					name += " titleBG"
				}
				t.Run(name, func(t *testing.T) {
					w, box := titledOn(t, ContainerCfg{}, ContainerCfg{
						TitleCorner: tc.corner, TitleBG: bg, TextDir: dir,
						Width: 300, Height: 100, Sizing: FixedFixed,
						Padding: PaddingNone, SizeBorder: BorderPx(sb),
						Color: RGB(230, 210, 90),
					})
					s := box.Shape
					th := s.fx.groupTitle.Height
					eraserW := s.fx.groupTitle.Width + 2*groupTitlePad - 1
					wantX := s.X + groupTitleInset
					if tc.right != (dir == TextDirRTL) {
						wantX = s.X + s.Width - groupTitleInset - eraserW
					}
					wantY := s.Y
					wantBody := drawClip{X: s.X, Y: s.Y + band, Width: s.Width, Height: s.Height - band}
					// The side with the title reserves the band plus
					// the rest of the label; the other keeps the
					// caller's zero padding.
					wantTop, wantBottom := band+(th-band-sb), float32(0)
					// The eraser starts half a border above the line
					// and ends at the label's bottom.
					wantEraser := drawClip{Y: s.Y + band - sb/2, Height: th - band + sb/2}
					if tc.bottom {
						wantY = s.Y + s.Height - th
						wantBody.Y = s.Y
						wantTop, wantBottom = wantBottom, wantTop
						// The mirror: from the label's top to half a
						// border below the line.
						wantEraser.Y = wantY
					}
					if bg.IsSet() {
						wantEraser = drawClip{Y: wantY, Height: th}
					}
					if s.Padding.Top != wantTop || s.Padding.Bottom != wantBottom {
						t.Errorf("padding top %v bottom %v, want %v and %v",
							s.Padding.Top, s.Padding.Bottom, wantTop, wantBottom)
					}
					if got := containerBody(s); got != wantBody {
						t.Errorf("body = %+v, want %+v", got, wantBody)
					}
					ti := cmdIndex(w.renderers, isText(titleTestText))
					if ti < 0 {
						t.Fatal("title not drawn")
					}
					c := w.renderers[ti]
					if c.X != wantX+groupTitlePad || c.Y != wantY {
						t.Errorf("title at %v,%v, want %v,%v", c.X, c.Y, wantX+groupTitlePad, wantY)
					}
					e := w.renderers[ti-1]
					if e.Kind != RenderRect || e.X != wantX || e.W != eraserW ||
						e.Y != wantEraser.Y || e.H != wantEraser.Height {
						t.Errorf("eraser %v x=%v w=%v y=%v h=%v, want x=%v w=%v y=%v h=%v",
							e.Kind, e.X, e.W, e.Y, e.H,
							wantX, eraserW, wantEraser.Y, wantEraser.Height)
					}
				})
			}
		}
	}
}

// The content ends above a bottom title, and a bottom padding of half
// the title or more is kept as it is, above the band.
func TestGroupBoxBottomTitleClearsLastChild(t *testing.T) {
	for _, pad := range []Padding{PaddingNone, PadAll(30)} {
		_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
			Padding: pad, TitleCorner: TitleBottomStart,
		})
		s := box.Shape
		h := s.fx.groupTitle.Height
		child := box.Children[0].Shape
		if child.Y+child.Height > s.Y+s.Height-h {
			t.Errorf("padding %v: child ends at %v, inside the title (top %v)",
				pad.Bottom, child.Y+child.Height, s.Y+s.Height-h)
		}
		if pad.Bottom >= h/2 {
			if got, want := s.Padding.Bottom, pad.Bottom+h/2; got != want {
				t.Errorf("padding %v: bottom padding = %v, want %v", pad.Bottom, got, want)
			}
		}
	}
}

// A border thicker than a bottom title does not drop the eraser below
// the box's bottom edge.
func TestGroupBoxBottomTitleThickBorderEraser(t *testing.T) {
	w, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		SizeBorder: BorderPx(30), TitleCorner: TitleBottomStart,
	})
	ti := cmdIndex(w.renderers, isText(titleTestText))
	if ti <= 0 {
		t.Fatal("title not drawn")
	}
	s, e := box.Shape, w.renderers[ti-1]
	if e.Kind != RenderRect || e.Y+e.H != s.Y+s.Height {
		t.Errorf("eraser %v ends at %v, want the box's bottom %v", e.Kind, e.Y+e.H, s.Y+s.Height)
	}
	if e.Y != w.renderers[ti].Y {
		t.Errorf("eraser starts at %v, want the title's top %v", e.Y, w.renderers[ti].Y)
	}
}

// Over a rounded corner a title at the bottom end moves in to the
// radius, as it does at the top start.
func TestGroupBoxBottomTitleClearsRoundedCorner(t *testing.T) {
	w, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		Radius: RadiusPx(30), TitleCorner: TitleBottomEnd, Color: RGB(230, 210, 90),
		Width: 300, Height: 80, Sizing: FixedFixed,
	})
	s := box.Shape
	ti := cmdIndex(w.renderers, isText(titleTestText))
	if ti < 0 {
		t.Fatal("title not drawn")
	}
	eraserW := s.fx.groupTitle.Width + 2*groupTitlePad - 1
	if got, want := w.renderers[ti].X, s.X+s.Width-30-eraserW+groupTitlePad; got != want {
		t.Errorf("title x = %v, want %v", got, want)
	}
}

// A rounded clipping box hands its images the same clip radius with the
// title at the bottom as at the top: the band is an inset on neither.
func TestGroupBoxBottomTitleClipRadius(t *testing.T) {
	radius := func(c TitleCorner) float32 {
		_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
			TitleCorner: c, Radius: RadiusPx(40), Clip: true, Padding: PadAll(12),
			Width: 300, Height: 100, Sizing: FixedFixed,
		})
		return resolveClipRadius(0, box.Shape)
	}
	if top, bottom := radius(TitleTopStart), radius(TitleBottomStart); top != bottom || top <= 0 {
		t.Errorf("clip radius top %v, bottom %v, want equal and positive", top, bottom)
	}
}

// A titled Circle with a bottom title draws its circle above the band.
func TestGroupBoxBottomTitleCircleBody(t *testing.T) {
	const size = float32(160)
	w := renderTitled(t, WindowCfg{}, func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Circle(ContainerCfg{
				ID: "c", Title: titleTestText, TitleCorner: TitleBottomStart,
				Width: size, Height: size, Sizing: FixedFixed,
			}),
		}})
	})
	ly, ok := w.layout.FindByID("c")
	if !ok {
		t.Fatal("circle not found")
	}
	_, _, cy, r := circleRing(ly.Shape)
	if want := (size - 8) / 2; r != want || cy != ly.Shape.Y+want {
		t.Errorf("ring centre y %v radius %v, want %v and %v", cy, r, ly.Shape.Y+want, want)
	}
}

// A box shorter than its bottom title is still culled by what the title
// reaches, which is above the box.
func TestGroupBoxBottomTitleShortBoxNotCulled(t *testing.T) {
	_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		TitleCorner: TitleBottomStart, Height: 4, Sizing: FillFixed, Content: []View{},
	})
	s := box.Shape
	// Taller than the cull margin, which would hide a miss.
	s.fx.groupTitle.Height = 200
	// A clip above the box, past the margin, that only the title reaches.
	clip := drawClip{
		X: s.X, Y: s.Y + s.Height - 200,
		Width: s.Width, Height: 200 - s.Height - cullMargin - 1,
	}
	if childClippedOut(s, clip) {
		t.Errorf("culled with the title inside the clip %+v", clip)
	}
}

// boxScrollbar returns the box's scrollbar of one orientation. A
// scrollable box carries both, the horizontal one as wide as it is flat.
func boxScrollbar(t *testing.T, box *Layout, o ScrollbarOrientation) *Shape {
	t.Helper()
	for i := range box.Children {
		c := box.Children[i].Shape
		if c.OverDraw && (c.Width > c.Height) == (o == ScrollbarHorizontal) {
			return c
		}
	}
	t.Fatalf("no scrollbar of orientation %v", o)
	return nil
}

// A horizontal scrollbar stays clear of a bottom title.
func TestGroupBoxBottomTitleHorizontalScrollbar(t *testing.T) {
	_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		TitleCorner: TitleBottomStart, Scrollable: true, ScrollMode: ScrollHorizontalOnly,
		Width: 100, Height: 100, Sizing: FixedFixed,
		Content: []View{Rectangle(RectangleCfg{Width: 500, Height: 20, Sizing: FixedFixed})},
	})
	s := box.Shape
	bar := boxScrollbar(t, box, ScrollbarHorizontal)
	if top := s.Y + s.Height - s.fx.groupTitle.Height; bar.Y+bar.Height > top {
		t.Errorf("scrollbar ends at %v, below the title's top %v", bar.Y+bar.Height, top)
	}
}

// A title with invisible ink draws nothing but still reserves its band,
// so the horizontal scrollbar stays where it is with visible ink: inside
// the painted box.
func TestGroupBoxBottomTitleInvisibleInkScrollbar(t *testing.T) {
	barY := func(ink Color) float32 {
		_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
			TitleCorner: TitleBottomStart, ColorBorder: ink,
			Scrollable: true, ScrollMode: ScrollHorizontalOnly,
			Width: 100, Height: 100, Sizing: FixedFixed,
			Content: []View{Rectangle(RectangleCfg{Width: 500, Height: 20, Sizing: FixedFixed})},
		})
		return boxScrollbar(t, box, ScrollbarHorizontal).Y - box.Shape.Y
	}
	if visible, hidden := barY(RGB(100, 100, 100)), barY(ColorTransparent); visible != hidden {
		t.Errorf("scrollbar y = %v with invisible ink, want %v", hidden, visible)
	}
}

// A box shorter than its bottom title and scrollbar keeps the bar inside
// itself: lifting it by the whole label would draw it over whatever lies
// above the box.
func TestGroupBoxBottomTitleShortBoxScrollbar(t *testing.T) {
	_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		TitleCorner: TitleBottomStart, Scrollable: true, ScrollMode: ScrollHorizontalOnly,
		Width: 100, Height: 12, Sizing: FixedFixed,
		Content: []View{Rectangle(RectangleCfg{Width: 500, Height: 4, Sizing: FixedFixed})},
	})
	if bar := boxScrollbar(t, box, ScrollbarHorizontal); bar.Y < box.Shape.Y {
		t.Errorf("scrollbar at y=%v, above the box's top %v", bar.Y, box.Shape.Y)
	}
}

// brokenMeasurer answers every measurement with one value.
type brokenMeasurer struct {
	stubTextMeasurer
	v float32
}

func (m *brokenMeasurer) TextWidth(string, TextStyle) float32  { return m.v }
func (m *brokenMeasurer) TextHeight(string, TextStyle) float32 { return m.v }
func (m *brokenMeasurer) FontHeight(TextStyle) float32         { return m.v }

// A measurer that answers a title with a non-finite or negative size does
// not poison the box: the padding and the body it gives up stay finite.
func TestGroupBoxTitleBrokenMeasurement(t *testing.T) {
	for _, v := range []float32{
		float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -40,
	} {
		for _, corner := range []TitleCorner{TitleTopStart, TitleBottomEnd} {
			w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400})
			w.textMeasurer = &brokenMeasurer{v: v}
			shape := &Shape{shapeType: shapeRectangle, Width: 100, Height: 50}
			addGroupBoxTitle("a\nb", corner, Color{}, RGB(1, 2, 3), w, shape)
			title, body := shape.fx.groupTitle, containerBody(shape)
			for _, got := range []float32{
				title.Width, title.Height, shape.Padding.Top, shape.Padding.Bottom,
				body.Y, body.Height,
			} {
				if !f32IsFinite(got) || got < 0 {
					t.Errorf("measure %v corner %v: got %v, want finite and not negative",
						v, corner, got)
				}
			}
		}
	}
}

// A bottom title with a newline puts its last line on the border: the
// band is half that line, and the lines above it lie inside the box,
// below the content.
func TestGroupBoxBottomTitleMultiLine(t *testing.T) {
	w := renderTitled(t, WindowCfg{}, func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Padding: PadAll(20), Content: []View{
			Column(ContainerCfg{
				ID: "box", Title: "Account\nSettings", TitleCorner: TitleBottomStart,
				Content: []View{Text(TextCfg{Text: "body"})},
			}),
		}})
	})
	box, ok := w.layout.FindByID("box")
	if !ok {
		t.Fatal("box not found")
	}
	s := box.Shape
	const line, block = float32(16), float32(32)
	if body := containerBody(s); body.Y+body.Height != s.Y+s.Height-line/2 {
		t.Errorf("border at %v, want the last line's middle %v",
			body.Y+body.Height, s.Y+s.Height-line/2)
	}
	ti := cmdIndex(w.renderers, isText("Account\nSettings"))
	if ti < 0 || w.renderers[ti].Y != s.Y+s.Height-block {
		t.Errorf("title drawn %v, want its top at %v", ti >= 0, s.Y+s.Height-block)
	}
	if child := box.Children[0].Shape; child.Y+child.Height > s.Y+s.Height-block {
		t.Errorf("content ends at %v, inside the title (top %v)",
			child.Y+child.Height, s.Y+s.Height-block)
	}
}

// A box sized by its content is as high with the title at the bottom as
// at the top, with content and without.
func TestGroupBoxBottomTitleFitHeight(t *testing.T) {
	for _, content := range [][]View{{}, {Text(TextCfg{Text: "body"})}} {
		height := func(c TitleCorner) float32 {
			_, box := titledOn(t, ContainerCfg{}, ContainerCfg{TitleCorner: c, Content: content})
			return box.Shape.Height
		}
		top, bottom := height(TitleTopStart), height(TitleBottomStart)
		if top != bottom || top <= 0 {
			t.Errorf("%d children: height top %v, bottom %v, want equal", len(content), top, bottom)
		}
	}
}

// The vertical scrollbar of a box ends above a bottom title.
func TestGroupBoxBottomTitleVerticalScrollbar(t *testing.T) {
	_, box := titledOn(t, ContainerCfg{}, ContainerCfg{
		TitleCorner: TitleBottomStart, Scrollable: true, ScrollMode: ScrollVerticalOnly,
		Width: 100, Height: 100, Sizing: FixedFixed,
		Content: []View{Rectangle(RectangleCfg{Width: 20, Height: 500, Sizing: FixedFixed})},
	})
	s := box.Shape
	bar := boxScrollbar(t, box, ScrollbarVertical)
	// The border may overlap the padding, so the bar ends at the
	// padding's edge.
	if want := s.Y + s.Height - s.Padding.Bottom; bar.Y+bar.Height > want {
		t.Errorf("scrollbar ends at %v, below %v", bar.Y+bar.Height, want)
	}
}

// TitleCorner on a box with no Title changes nothing.
func TestTitleCornerWithoutTitle(t *testing.T) {
	w := renderTitled(t, WindowCfg{}, func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Column(ContainerCfg{
				ID: "box", TitleCorner: TitleBottomEnd, Padding: PadAll(7),
				Width: 100, Height: 50, Sizing: FixedFixed,
			}),
		}})
	})
	box, ok := w.layout.FindByID("box")
	if !ok {
		t.Fatal("box not found")
	}
	s := box.Shape
	if s.Padding.Top != 7 || s.Padding.Bottom != 7 {
		t.Errorf("padding top %v bottom %v, want 7", s.Padding.Top, s.Padding.Bottom)
	}
	if got, want := containerBody(s), shapeBounds(s); got != want {
		t.Errorf("body = %+v, want the bounds %+v", got, want)
	}
}

// One broken measurement does not discard a good one: each is checked
// before the two heights are compared.
func TestGroupBoxTitleOneBrokenMeasurement(t *testing.T) {
	nan := float32(math.NaN())
	for _, tc := range []struct {
		name              string
		line, block, want float32
	}{
		{"line broken", nan, 32, 32},
		{"block broken", 16, nan, 16},
	} {
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400})
		w.textMeasurer = &titleMeasurer{
			stubTextMeasurer: stubTextMeasurer{charWidth: 8, fontHeight: tc.line},
			block:            tc.block,
			asked:            map[string]TextStyle{},
		}
		shape := &Shape{shapeType: shapeRectangle, Width: 100, Height: 50}
		addGroupBoxTitle("a\nb", TitleTopStart, Color{}, RGB(1, 2, 3), w, shape)
		if got := shape.fx.groupTitle.Height; got != tc.want {
			t.Errorf("%s: title height = %v, want %v", tc.name, got, tc.want)
		}
	}
}
