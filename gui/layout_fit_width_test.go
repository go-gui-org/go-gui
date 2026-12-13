package gui

import "testing"

// Tests for ContainerCfg.FitWidth (#1457): the width a container counts
// as when a parent of Fit width measures its content.

// fitWidthProbe renders parent inside a Fill root and returns the
// arranged shapes of the parent and of the child with ID "c".
func fitWidthProbe(t *testing.T, parent func(child View) View, child ContainerCfg) (Shape, Shape) {
	t.Helper()
	child.ID = "c"
	child.Padding = NoPadding
	child.SizeBorder = NoBorder
	child.Content = []View{Rectangle(RectangleCfg{Width: 300, Height: 10, Sizing: FixedFixed})}
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 1000, Height: 400})
	layout := w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Padding: NoPadding,
			Content: []View{parent(Column(child))},
		})
	})
	p, ok := layout.FindByID("p")
	if !ok {
		t.Fatal("no parent")
	}
	c, ok := layout.FindByID(ScopeID("p", "c"))
	if !ok {
		t.Fatal("no child")
	}
	return *p.Shape, *c.Shape
}

func fitWidthColumn(child View) View {
	return Column(ContainerCfg{
		ID: "p", Sizing: FitFit, Padding: NoPadding, SizeBorder: NoBorder,
		Content: []View{child, Rectangle(RectangleCfg{Width: 150, Height: 10, Sizing: FixedFixed})},
	})
}

func fitWidthRow(child View) View {
	return Row(ContainerCfg{
		ID: "p", Sizing: FitFit, Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
		Content: []View{child, Rectangle(RectangleCfg{Width: 50, Height: 10, Sizing: FixedFixed})},
	})
}

func fitWidthCanvas(child View) View {
	return Canvas(ContainerCfg{
		ID: "p", Sizing: FitFit, Padding: NoPadding, SizeBorder: NoBorder,
		Content: []View{child, Rectangle(RectangleCfg{Width: 150, Height: 10, Sizing: FixedFixed})},
	})
}

func TestFitWidthHint(t *testing.T) {
	tests := []struct {
		name       string
		parent     func(View) View
		child      ContainerCfg
		wantParent float32
		wantChild  float32
	}{
		{"unset counts the content", fitWidthColumn,
			ContainerCfg{Sizing: FillFit, Clip: true}, 300, 300},
		{"Fill child below its content", fitWidthColumn,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 100}, 150, 150},
		{"Fill child above its content", fitWidthColumn,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 400}, 400, 400},
		{"MinWidth above the hint", fitWidthColumn,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 100, MinWidth: 200}, 200, 200},
		{"MaxWidth below the hint", fitWidthColumn,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 400, MaxWidth: 250}, 250, 250},
		{"Fit child keeps the width of its content", fitWidthColumn,
			ContainerCfg{Sizing: FitFit, Clip: true, FitWidth: 100}, 150, 300},
		{"Fixed child ignores the hint", fitWidthColumn,
			ContainerCfg{Sizing: FixedFit, Width: 320, Clip: true, FitWidth: 100}, 320, 320},
		{"in a row", fitWidthRow,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 100}, 150, 100},
		// A canvas places its children; it sizes none of them.
		{"in a canvas", fitWidthCanvas,
			ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: 100}, 150, 300},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, c := fitWidthProbe(t, tt.parent, tt.child)
			if p.Width != tt.wantParent {
				t.Errorf("parent width = %v, want %v", p.Width, tt.wantParent)
			}
			if c.Width != tt.wantChild {
				t.Errorf("child width = %v, want %v", c.Width, tt.wantChild)
			}
		})
	}
}

// A non-finite hint is ignored: the child counts its content.
func TestFitWidthHintNotFinite(t *testing.T) {
	inf := float32(1)
	for range 40 {
		inf *= 10
	}
	p, _ := fitWidthProbe(t, fitWidthColumn, ContainerCfg{Sizing: FillFit, Clip: true, FitWidth: inf})
	if p.Width != 300 {
		t.Errorf("parent width = %v, want 300", p.Width)
	}
}

// The hint changes only what the parent measures: Fill siblings in a
// row of fixed width share it as they do without the hint.
func TestFitWidthHintKeepsFillShares(t *testing.T) {
	shares := func(hint float32) (float32, float32) {
		w := NewTestWindow(t, WindowCfg{State: new(int), Width: 1000, Height: 400})
		fill := func(id string, content, fitWidth float32) View {
			return Row(ContainerCfg{
				ID: id, Sizing: FillFit, Clip: true, FitWidth: fitWidth,
				Padding: NoPadding, SizeBorder: NoBorder,
				Content: []View{Rectangle(RectangleCfg{Width: content, Height: 10, Sizing: FixedFixed})},
			})
		}
		layout := w.TestRender(func(*Window) View {
			return Column(ContainerCfg{
				Sizing:  FillFill,
				Padding: NoPadding,
				Content: []View{Row(ContainerCfg{
					ID: "p", Width: 500, Sizing: FixedFit, Padding: NoPadding,
					SizeBorder: NoBorder, Spacing: NoSpacing,
					Content: []View{fill("a", 100, 0), fill("b", 400, hint)},
				})},
			})
		})
		a, _ := layout.FindByID(ScopeID("p", "a"))
		b, _ := layout.FindByID(ScopeID("p", "b"))
		return a.Shape.Width, b.Shape.Width
	}
	wantA, wantB := shares(0)
	if gotA, gotB := shares(100); gotA != wantA || gotB != wantB {
		t.Errorf("shares with FitWidth = %v and %v, without = %v and %v", gotA, gotB, wantA, wantB)
	}
}

// A Fit parent keeps counting its child at FitWidth when a quarter turn
// inside the child changes the child's width: the rotation recomputes
// the widths of the Fit containers above it.
func TestFitWidthHintAfterRotation(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 1000, Height: 600})
	layout := w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Padding: NoPadding,
			Content: []View{Column(ContainerCfg{
				ID: "p", Sizing: FitFit, Padding: NoPadding, SizeBorder: NoBorder,
				Content: []View{Column(ContainerCfg{
					Sizing: FitFit, Padding: NoPadding, SizeBorder: NoBorder,
					Clip: true, FitWidth: 100,
					Content: []View{RotatePanel(RotatePanelCfg{
						QuarterTurns: 1,
						Content:      Rectangle(RectangleCfg{Width: 300, Height: 50, Sizing: FixedFixed}),
					})},
				})},
			})},
		})
	})
	p, ok := layout.FindByID("p")
	if !ok {
		t.Fatal("no parent")
	}
	if p.Shape.Width != 100 {
		t.Errorf("parent width = %v, want its child's FitWidth 100", p.Shape.Width)
	}
}
