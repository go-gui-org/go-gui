package gui

import (
	"fmt"
)

const (
	capInspector         = 8
	inspectorScrollPanel = "gui:inspector:panel"
	// Absolute, and it has to be. The tree is a child of the ID-bearing
	// panel above, so a plain leaf would resolve to
	// "gui:inspector:panel:<leaf>" — while inspectorSelect and the
	// expansion helpers, which run from event handlers rather than from
	// generation, would keep writing the bare constant. The wireframe
	// would still follow the pick (it keys on nsInspector) and the tree
	// would never show the row. Containing IDSep makes this the identity
	// the Tree widget stores under, so both halves agree.
	inspectorTreeID         = "gui:inspector:tree"
	inspectorPanelMinWidth  = float32(300)
	inspectorResizeStep     = float32(50)
	inspectorMargin         = float32(10)
	inspectorPropPrefix     = "__prop_"
	inspectorPropTextID     = "__prop_text"
	inspectorPropIDID       = "__prop_id"
	inspectorPropPosID      = "__prop_pos"
	inspectorPropSizeID     = "__prop_size"
	inspectorPropSizingID   = "__prop_sizing"
	inspectorPropPaddingID  = "__prop_pad"
	inspectorPropSpacingID  = "__prop_spacing"
	inspectorPropColorID    = "__prop_color"
	inspectorPropRadiusID   = "__prop_radius"
	inspectorPropFocusID    = "__prop_focus"
	inspectorPropScrollID   = "__prop_scroll"
	inspectorPropAlignID    = "__prop_align"
	inspectorPropFloatID    = "__prop_float"
	inspectorPropClipID     = "__prop_clip"
	inspectorPropOpacityID  = "__prop_opacity"
	inspectorPropEventsID   = "__prop_events"
	inspectorPropChildrenID = "__prop_children"
	// Leaf of the placeholder child that marks a collapsed node as
	// expandable. It is not a layout path, so selection ignores it.
	inspectorDummyLeaf = "__dummy__"
)

func inspectorToggle(w *Window) {
	if w == nil {
		return
	}
	w.inspectorEnabled = !w.inspectorEnabled
	w.InvalidateLayout()
}

// isInspectorLayer reports whether ly is the root of the inspector's own
// top-level layer. The panel is identified by its reserved ID, not by its
// position, so a layout that is one frame stale after F12 still answers
// correctly.
func isInspectorLayer(ly *Layout) bool {
	return ly != nil && ly.Shape != nil &&
		ly.Shape.idKey() == inspectorScrollPanel
}

func inspectorIsLeft(w *Window) bool {
	if w == nil {
		return false
	}
	side := StateReadOr(w, nsInspector, "side", "")
	return side == "left"
}

func inspectorToggleSide(w *Window) {
	if w == nil {
		return
	}
	sm := StateMap[string, string](w, nsInspector, capInspector)
	// Default "": absent key means inspector is on the right side.
	side := sm.GetOr("side", "")
	if side == "left" {
		sm.Delete("side")
	} else {
		sm.Set("side", "left")
	}
	w.InvalidateLayout()
}

func inspectorPanelWidth(w *Window) float32 {
	if w == nil {
		return inspectorPanelMinWidth
	}
	width := StateReadOr(
		w, nsInspectorWidth, "width", inspectorPanelMinWidth)
	return f32Max(width, inspectorPanelMinWidth)
}

func inspectorResize(delta float32, w *Window) {
	if w == nil {
		return
	}
	maxWidth := float32(w.windowWidth) * 0.8
	maxWidth = max(maxWidth, inspectorPanelMinWidth)
	width := f32Clamp(
		inspectorPanelWidth(w)+delta,
		inspectorPanelMinWidth,
		maxWidth,
	)
	StateMap[string, float32](w, nsInspectorWidth, capInspector).
		Set("width", width)
	w.InvalidateLayout()
}

func inspectorFloatingPanel(w *Window) View {
	if w == nil {
		return nil
	}
	panelHeight := f32Max(0, float32(w.windowHeight)-inspectorMargin*2)
	panelWidth := inspectorPanelWidth(w)
	inspectorApplyScrollTo(panelHeight, w)

	left := inspectorIsLeft(w)
	scrollbarPad := guiTheme.ScrollbarStyle.Size +
		guiTheme.ScrollbarStyle.GapEdge*2
	// One value per axis: sharing a single *ScrollbarCfg would let
	// interaction state on one axis leak into the other.
	scrollbarCfgX := &ScrollbarCfg{
		ColorThumb: guiTheme.ScrollbarStyle.colorThumb,
	}
	scrollbarCfgY := &ScrollbarCfg{
		ColorThumb: guiTheme.ScrollbarStyle.colorThumb,
	}

	return Column(ContainerCfg{
		Float:         true,
		FloatAnchor:   inspectorFloatAttach(left),
		FloatTieOff:   inspectorFloatAttach(left),
		FloatOffsetX:  inspectorFloatOffsetX(left),
		FloatOffsetY:  inspectorMargin,
		Sizing:        FixedFixed,
		Width:         panelWidth,
		Height:        panelHeight,
		Color:         guiTheme.inspectorStyle.ColorPanel,
		Radius:        RadiusPx(8),
		Clip:          true,
		ID:            inspectorScrollPanel,
		Scrollable:    true,
		ScrollbarCfgX: scrollbarCfgX,
		ScrollbarCfgY: scrollbarCfgY,
		Padding:       NewPadding(0, scrollbarPad, 0, 0),
		Spacing:       NoSpacing,
		// The inspector panel overlays the app being inspected; clicks
		// on it must not reach through and mutate what is under study.
		OnClick: func(ctx EventCtx) {
			ctx.Consume()
		},
		// Nor may the app under study hover through it; see popupPanelOnHover.
		hoverStatic: true,
		OnHover:     popupPanelOnHover,
		Content: []View{
			inspectorHelpBar(),
			inspectorTreeView(w),
		},
	})
}

func inspectorFloatAttach(left bool) FloatAttach {
	if left {
		return FloatTopLeft
	}
	return FloatTopRight
}

func inspectorFloatOffsetX(left bool) float32 {
	if left {
		return inspectorMargin
	}
	return -inspectorMargin
}

func inspectorHelpBar() View {
	return Text(TextCfg{
		Text: "  F12 toggle  Alt+Left/Right resize  Alt+Up side",
		TextStyle: TextStyle{
			Size:  guiTheme.SizeTextXSmall,
			Color: guiTheme.inspectorStyle.colorTextHelp,
		},
	})
}

func inspectorInjectWireframe(w *Window) {
	if w == nil {
		return
	}
	selected := inspectorSelectedPath(w)
	if selected == "" {
		return
	}
	node, ok := inspectorFindByPath(&w.layout, selected)
	if !ok || node == nil || node.Shape == nil {
		return
	}
	shape := node.Shape
	// Runs from updateLayout after arrange, outside generation: name
	// the window rather than the installed frame cache.
	insp := w.Theme().inspectorStyle
	emitRenderer(RenderCmd{
		Kind:      RenderStrokeRect,
		X:         shape.X,
		Y:         shape.Y,
		W:         shape.Width,
		H:         shape.Height,
		Radius:    shape.Radius,
		Color:     insp.colorWireframe,
		Thickness: 2,
	}, w)

	if shape.Padding.IsNone() && shape.SizeBorder == 0 {
		return
	}
	var padX float32
	if effectiveTextDir(shape) == TextDirRTL {
		padX = shape.Padding.Right + shape.SizeBorder
	} else {
		padX = shape.PaddingLeft()
	}
	emitRenderer(RenderCmd{
		Kind:      RenderStrokeRect,
		X:         shape.X + padX,
		Y:         shape.Y + shape.PaddingTop(),
		W:         f32Max(0, shape.Width-shape.paddingWidth()),
		H:         f32Max(0, shape.Height-shape.paddingHeight()),
		Color:     insp.colorPadding,
		Thickness: 1,
	}, w)
}

func inspectorColorString(c Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

func inspectorApplyScrollTo(panelHeight float32, w *Window) {
	if w == nil || panelHeight <= 0 {
		return
	}
	sm := StateMap[string, string](w, nsInspector, capInspector)
	target, ok := sm.Get("scroll_to")
	if !ok || target == "" {
		return
	}
	sm.Delete("scroll_to")

	expanded := treeExpandedState(w, inspectorTreeID)
	rowIdx := inspectorFlatRowIndex(w.inspectorTreeCache, expanded, target)
	if rowIdx < 0 {
		return
	}
	rowHeight := treeEstimateRowHeight(TreeCfg{
		Nodes:   w.inspectorTreeCache,
		Spacing: SpacingPx(1),
	}, w)
	targetY := float32(rowIdx) * rowHeight
	newScroll := -(targetY - rowHeight*2)
	newScroll = min(newScroll, 0)
	w.scrollY().Set(inspectorScrollPanel, newScroll)
	// A direct write ends any ease or fling on the panel (#1110).
	scrollSmoothCancel(w, inspectorScrollPanel, scrollAxisY)
}

func inspectorFlatRowIndex(
	nodes []TreeNodeCfg,
	expanded map[string]bool,
	target string,
) int {
	stack := []inspectorStackFrame{{nodes: nodes}}
	idx := 0
	for len(stack) > 0 {
		last := len(stack) - 1
		if stack[last].pos >= len(stack[last].nodes) {
			stack = stack[:last]
			continue
		}
		node := stack[last].nodes[stack[last].pos]
		stack[last].pos++
		id := treeNodeID(node)
		if id == target {
			return idx
		}
		idx++
		if expanded[id] && len(node.Nodes) > 0 {
			stack = append(stack, inspectorStackFrame{
				nodes: node.Nodes,
			})
		}
	}
	return -1
}
