package gui

import "testing"

// OnHover and OnMouseLeave hand the callback shape-local coordinates, the
// same space OnClick sees (#1602). The two dispatch sites used to pass the
// layout-space pointer through, so every caller had to subtract the shape
// origin by hand.
func TestHoverLeaveCoordsAreShapeLocal(t *testing.T) {
	type pt struct{ x, y float32 }
	var hover, click []pt
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	view := func(*Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Padding: PaddingNone,
			Content: []View{
				Column(ContainerCfg{
					Padding:   PaddingNone,
					Transform: Translate(30, 20),
					Content: []View{
						Row(ContainerCfg{
							ID: "h", Width: 100, Height: 40, Sizing: FixedFixed,
							OnHover: func(ctx EventCtx) {
								hover = append(hover, pt{ctx.Event.MouseX, ctx.Event.MouseY})
							},
							OnClick: func(ctx EventCtx) {
								click = append(click, pt{ctx.Event.MouseX, ctx.Event.MouseY})
							},
						}),
					},
				}),
			},
		})
	}
	w.TestRender(view)
	cx, cy := xfCenter(mustShape(t, w, "h"))
	// A point inside the drawn row, off its center so a wrong origin shows.
	px, py := cx+10, cy+5

	w.EventFn(&Event{Type: EventMouseMove, MouseX: px, MouseY: py})
	w.settle()
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: px, MouseY: py})
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: px, MouseY: py})
	w.settle()
	if len(hover) == 0 || len(click) == 0 {
		t.Fatalf("hover=%v click=%v: both callbacks must fire", hover, click)
	}
	h, c := hover[len(hover)-1], click[len(click)-1]
	if h != c {
		t.Errorf("OnHover got %v, OnClick got %v at the same point; "+
			"one pointer must read as one coordinate", h, c)
	}
	if h.x < 0 || h.x > 100 || h.y < 0 || h.y > 40 {
		t.Errorf("OnHover %v is outside the 100x40 shape: not shape-local", h)
	}
}

// A hand-built shape at (100,50): OnHover and OnMouseLeave see the pointer
// minus that origin. OnMouseLeave has no public ContainerCfg field, so the
// leave half builds the layout by hand.
func TestHoverLeaveCoordsMinusShapeOrigin(t *testing.T) {
	w := &Window{}
	var gotHover, gotLeave [2]float32
	var hovered, left bool
	shape := &Shape{
		shapeType: shapeRectangle,
		ID:        "s",
		X:         100, Y: 50, Width: 60, Height: 60,
		shapeClip: drawClip{X: 100, Y: 50, Width: 60, Height: 60},
		Opacity:   1,
		events: &eventHandlers{
			OnHover: func(ctx EventCtx) {
				hovered = true
				gotHover = [2]float32{ctx.Event.MouseX, ctx.Event.MouseY}
			},
			OnMouseLeave: func(ctx EventCtx) {
				left = true
				gotLeave = [2]float32{ctx.Event.MouseX, ctx.Event.MouseY}
			},
		},
	}
	layout := Layout{Shape: shape}

	w.viewState.mousePosX, w.viewState.mousePosY = 150, 80
	layoutHover(&layout, w)
	layoutMouseLeave(&layout, w)
	if !hovered || gotHover != [2]float32{50, 30} {
		t.Errorf("OnHover got %v (fired=%v), want [50 30]", gotHover, hovered)
	}

	w.viewState.mousePosX, w.viewState.mousePosY = 300, 200
	layoutMouseLeave(&layout, w)
	if !left || gotLeave != [2]float32{200, 150} {
		t.Errorf("OnMouseLeave got %v (fired=%v), want [200 150]", gotLeave, left)
	}
}
