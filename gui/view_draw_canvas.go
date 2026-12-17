package gui

// DrawCanvasCfg configures a draw canvas view.
type DrawCanvasCfg struct {
	// OnDraw draws into a DrawContext in local coordinates: (0, 0) is
	// the top-left of the content area, inside Padding. It runs during
	// the render pass, and only on a cache miss: a Version bump, a
	// size or scale change, AlwaysRedraw, or an empty ID (no cache).
	// A panic in OnDraw drops the canvas for that pass and warns once
	// per window; only a Version bump (or AlwaysRedraw) retries.
	OnDraw func(*DrawContext)
	// OnClick runs on a left press only, as it does on every other widget.
	OnClick func(EventCtx)
	// OnAnyClick runs on a press of any mouse button, and replaces OnClick
	// when both are set. Read ctx.Event.MouseButton to tell the buttons
	// apart. Use it for a canvas that is its own input surface: go-term's
	// grid sends right and middle presses to the program in the terminal.
	//
	// exportaudit:keep — go-term forwards right and middle presses to the
	// terminal's child through it
	OnAnyClick func(EventCtx)
	// OnHover runs in each layout pass while the pointer is over the
	// canvas, as on ContainerCfg. MouseX/MouseY on its event are
	// window coordinates, not shape-local: subtract ctx.Layout.Shape.X
	// and Y.
	OnHover func(EventCtx)
	// OnMouseMove runs as the pointer moves over the canvas.
	// MouseX/MouseY are shape-local; MouseDX/MouseDY carry the move.
	OnMouseMove func(EventCtx)
	// OnMouseUp runs when a mouse button is released over the canvas.
	OnMouseUp func(EventCtx)
	// OnMouseLeave runs when the pointer leaves the canvas. Tracking
	// needs a non-empty ID; without one this never fires.
	OnMouseLeave func(EventCtx)
	// OnGesture runs for a touch gesture recognized over the canvas.
	// Read GestureType and GesturePhase, the pan deltas GestureDX and
	// GestureDY, PinchScale, GestureRotation, and the touch centroid
	// CentroidX and CentroidY from ctx.Event.
	OnGesture func(EventCtx)
	// OnMouseScroll runs on wheel or trackpad scroll over the canvas.
	// ScrollX and ScrollY are in text lines; ScrollPrecise marks a
	// high-resolution delta instead of whole notches.
	OnMouseScroll func(EventCtx)
	// OnFileDrop runs when files are dropped onto the canvas. The
	// dropped path is ctx.Event.FilePath.
	OnFileDrop func(EventCtx)
	// OnKeyDown runs on a key press while the canvas is focused:
	// Focusable set and a non-empty ID, as focus requires both.
	OnKeyDown func(EventCtx)
	ID        string
	A11YCfg
	// Version is the cache version of the tessellation, stamped at
	// view generation. Bump it when anything OnDraw reads changes.
	// The render pass reuses the cached triangles while the version,
	// the size and the scale stay the same. VersionFn replaces it
	// when set; AlwaysRedraw ignores it. An empty ID skips the cache,
	// so OnDraw runs on every pass and Version has no effect.
	Version uint64
	// VersionFn, when set, replaces Version. The render pass calls it
	// each time it draws the canvas, and runs OnDraw again only when the
	// value differs from the one it drew last.
	//
	// It is what lets a canvas whose content changes between frames
	// repaint under a render-only refresh (InvalidateRender,
	// AnimationRefreshRenderOnly). Version is written during view
	// generation, which such a frame skips, so a Version bump made
	// between frames would not reach the cache. AlwaysRedraw also
	// works there but runs OnDraw on every pass, changed or not.
	//
	// Two rules. OnDraw must read the same live state VersionFn does:
	// values the view captured into the OnDraw closure are as stale as
	// Version. And VersionFn runs under the window lock, as AmendLayout
	// does, so it must be cheap and must not call window APIs; an atomic
	// load is the intended shape. A panic in it falls back to Version.
	//
	// exportaudit:keep — the canvas half of a render-only refresh; go-term,
	// go-map and go-charts repaint canvases from live state
	VersionFn func() uint64
	Padding   Padding
	Width     float32
	Height    float32
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32
	Radius    float32 // ergonomics-audit:opt-plain — a canvas is a primitive: radius 0 (sharp) is a real choice, theme default not applicable
	// Focusable opts the canvas into focus and tab order. Focus also
	// needs a non-empty ID. A focusable canvas advertises a button
	// role to assistive tech; a non-focusable one advertises an image.
	Focusable bool
	Color     Color
	Sizing    Sizing
	// Clip clips the drawing to the content area: the canvas bounds
	// minus Padding, intersected with the parent clip. Without it,
	// drawing can paint outside the bounds.
	Clip bool

	// AlwaysRedraw re-runs OnDraw on every render pass, ignoring
	// Version.
	//
	// It is one way to make an animated canvas work under
	// AnimationRefreshRenderOnly; VersionFn is the other, and redraws
	// only when the value moves. That refresh kind rebuilds the
	// renderers from the layout already in hand and never re-runs the
	// view function — which is the point, since a canvas animating off
	// its own state has no reason to rebuild the widgets around it —
	// but Version is stamped onto the shape during view generation, so
	// a version bump made between frames would never reach the cache
	// and the canvas would freeze on its first frame.
	//
	// Costs nothing where it is wanted: a canvas that bumps Version
	// every frame never gets a cache hit anyway. The tessellation
	// buffers are still pooled across redraws either way.
	//
	// exportaudit:keep — the app-side half of
	// AnimationRefreshRenderOnly; an animated canvas is unusable with
	// that refresh kind without it
	AlwaysRedraw bool
}

// drawCanvasView implements View for user-drawn canvas content.
type drawCanvasView struct {
	cfg DrawCanvasCfg
}

// DrawCanvas creates a canvas with user-drawn geometry.
func DrawCanvas(cfg DrawCanvasCfg) View {
	cfg.Sizing = cfg.Sizing.Or(FixedFixed)
	if !cfg.Color.IsSet() {
		cfg.Color = ColorTransparent
	}
	return &drawCanvasView{cfg: cfg}
}

func (dv *drawCanvasView) GenerateLayout(w *Window) Layout {
	c := &dv.cfg

	// OnAnyClick wins over OnClick and lifts the left-only filter, the same
	// rule ContainerCfg uses. Without it every non-left press is dropped
	// before it reaches the canvas.
	onClick, clickBtn := c.OnClick, clickLeftOnly
	if c.OnAnyClick != nil {
		onClick, clickBtn = c.OnAnyClick, clickAnyButton
	}
	var events *eventHandlers
	if onClick != nil || c.OnHover != nil || c.OnMouseMove != nil ||
		c.OnMouseUp != nil || c.OnMouseLeave != nil || c.OnGesture != nil ||
		c.OnMouseScroll != nil || c.OnFileDrop != nil ||
		c.OnKeyDown != nil || c.OnDraw != nil {
		events = w.allocEventHandlers(eventHandlers{
			OnClick:       onClick,
			clickButton:   clickBtn,
			OnHover:       c.OnHover,
			OnMouseMove:   c.OnMouseMove,
			OnMouseUp:     c.OnMouseUp,
			OnMouseLeave:  c.OnMouseLeave,
			OnGesture:     c.OnGesture,
			OnMouseScroll: c.OnMouseScroll,
			OnFileDrop:    c.OnFileDrop,
			OnKeyDown:     c.OnKeyDown,
			OnDraw:        c.OnDraw,
			versionFn:     c.VersionFn,
		})
	}

	// Focusable canvas advertises as a button to assistive tech
	// so screen readers announce it as interactive.
	a11yRole := AccessRoleImage
	if c.Focusable {
		a11yRole = AccessRoleButton
	}

	layout := Layout{
		Shape: w.allocShape(Shape{
			shapeType: shapeDrawCanvas,
			ID:        c.ID,
			Version:   c.Version,
			// No Opacity knob on the cfg yet; default opaque
			// so the emit paths can treat 0 as transparent.
			Opacity:      1.0,
			A11YRole:     a11yRole,
			a11Y:         c.a11yInfo(w, ""),
			Width:        c.Width,
			Height:       c.Height,
			MinWidth:     c.MinWidth,
			MaxWidth:     c.MaxWidth,
			MinHeight:    c.MinHeight,
			MaxHeight:    c.MaxHeight,
			Sizing:       c.Sizing,
			Padding:      c.Padding.Or(PaddingNone),
			Clip:         c.Clip,
			alwaysRedraw: c.AlwaysRedraw,
			Color:        c.Color,
			Radius:       c.Radius,
			Focusable:    c.Focusable,
			events:       events,
		}),
	}
	warnFixedSizingConflict(w, layout.Shape)
	applyFixedSizingConstraints(layout.Shape)
	return layout
}
