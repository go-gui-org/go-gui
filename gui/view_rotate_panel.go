package gui

// RotatePanelCfg configures a RotatePanel view.
type RotatePanelCfg struct {
	Content      View // single child
	QuarterTurns int  // 1=90° CW, 2=180°, 3=270° CW
}

// RotatePanel rotates its child content by quarter turns.
// Returns the child directly when turns == 0 (no rotation).
// It was named RotatedBox before #1508.
//
// The layout sizes the content of a turned panel first, then swaps the width
// and height of the panel (for 90° and 270°). The nodes around the panel are
// sized once, with the size it keeps: the panel takes no Fill space, and a
// Fit parent or Fit grid track shrinks to it.
func RotatePanel(cfg RotatePanelCfg) View {
	turns := ((cfg.QuarterTurns % 4) + 4) % 4
	if turns == 0 || cfg.Content == nil {
		if cfg.Content != nil {
			return cfg.Content
		}
		return &rotatedBoxView{turns: 0}
	}
	return &rotatedBoxView{
		turns:        uint8(turns),
		contentSlice: []View{cfg.Content},
	}
}

type rotatedBoxView struct {
	// contentSlice is built once in the factory so GenerateLayout does
	// not allocate a one-element slice per node per frame.
	contentSlice []View
	turns        uint8
}

func (v *rotatedBoxView) GenerateLayout(w *Window) Layout {
	layout := Layout{
		Shape: w.allocShape(Shape{
			shapeType:    shapeRectangle,
			Axis:         axisTopToBottom,
			QuarterTurns: v.turns,
			Clip:         true,
			Sizing:       FitFit,
			Opacity:      1.0,
		}),
	}
	appendChildViews(w, &layout, v.contentSlice)
	return layout
}

// RotatedBoxCfg is the old name of RotatePanelCfg.
//
// Deprecated: use [RotatePanelCfg]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
type RotatedBoxCfg = RotatePanelCfg

// RotatedBox is the old name of RotatePanel.
//
// Deprecated: use [RotatePanel]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
func RotatedBox(cfg RotatePanelCfg) View { return RotatePanel(cfg) }
