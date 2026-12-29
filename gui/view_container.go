package gui

import "time"

func applyContainerDefaults(cfg *ContainerCfg) (spacing, sizeBorder, radius float32, padding Padding) {
	d := &defaultContainerStyle
	return cfg.Spacing.Or(d.Spacing),
		cfg.SizeBorder.Or(d.SizeBorder),
		cfg.Radius.Or(d.Radius),
		cfg.Padding.Or(d.Padding)
}

// containerView implements View for container-based layouts.
// ContainerCfg is stored by value; the Shape is built per
// GenerateLayout call using pooled allocs (allocShape,
// allocEventHandlers, allocEffects). This eliminates the
// factory-phase &Shape{} heap alloc at the cost of rebuilding
// ~70 fields each frame. Cached views (combobox/command-palette
// dropdowns) re-pay the build cost without heap allocs.
type containerView struct {
	cfg     ContainerCfg
	content []View

	// Button-specific fields — set only by Button (step 4 fold-in).
	isButton        bool
	userOnHover     func(EventCtx)
	userAmendLayout func(EventCtx)
	opticalDigits   bool
	selected        bool
	noFocusRing     bool
	loading         bool
	holdDuration    time.Duration
	holdAction      func(EventCtx)
	holdSound       SoundCue
	// colors is the button's resolved ColorSet, carried whole rather
	// than fanned into flat fields and packed back into a set at the
	// shape (#690).
	colors ColorSet
	// labelColor, when set, is a filled variant's ColorTextOnAccent:
	// buttonAmendLayout recolors label shapes carrying the
	// defaulted-color marker with it (visual-refresh §6).
	labelColor Color
}

func (cv *containerView) GenerateLayout(w *Window) Layout {
	// A titled container is a group box: its fill is transparent, so
	// its border and heading are its only separation from the page.
	// The hairline wash (Theme.ColorBorder) is calibrated for filled
	// controls and reads as nothing on a transparent ground
	// (visual-refresh §4.1), so a group box resolves its own ink from
	// the theme's body text. Both defaults resolve here, each frame,
	// so a theme change is picked up at once; they cannot live in
	// buildContainerShape, whose cfg is the caller's own.
	cfg := cv.cfg
	if cfg.Title != "" {
		if !cfg.ColorBorder.IsSet() {
			cfg.ColorBorder = groupBoxInk()
		}
		if !cfg.SizeBorder.IsSet() && defaultContainerStyle.SizeBorder == 0 {
			// Light presets default the container border to 0, which
			// would leave the group box edge-less; a titled container
			// wants at least the hairline. A theme that states a
			// border keeps it (applyContainerDefaults resolves it);
			// NoBorder is explicit and wins. Fixed px, not
			// BorderThin: a borderless theme has a zero width,
			// and the group box would lose its only edge (#867).
			cfg.SizeBorder = BorderPx(sizeBorderDef)
		}
	}
	layout := Layout{
		Shape: w.allocShape(buildContainerShape(&cfg, w)),
	}
	if cv.isButton && layout.Shape.events != nil {
		cv.attachButton(w, layout.Shape)
	}
	addGroupBoxTitle(cfg.Title, cfg.TitleCorner, cfg.TitleBG, cfg.ColorBorder,
		w, layout.Shape)
	appendChildViews(w, &layout, cv.content)
	return layout
}

// groupBoxInkAlpha is the one de-emphasis amount a group box's
// border and heading share: body text at this alpha reads on both
// polarities where the hairline wash does not. A named constant, so
// the ergonomics-audit visual gate treats it as a role source, not a
// call-site literal.
const groupBoxInkAlpha = 0.6

// groupBoxInk returns the contrast-matched ink a titled container's
// border and heading use when the caller leaves ColorBorder unset. It
// derives from the theme's own body text, so every theme — preset or
// custom — gets an edge that reads on its page without a per-theme
// literal (visual-refresh §4.1 keeps the wash for filled controls).
func groupBoxInk() Color {
	ts := guiTheme.TextStyleDef
	if !ts.Color.IsSet() {
		ts = defaultTextStyle
	}
	return ts.Color.WithOpacity(groupBoxInkAlpha)
}

func makeContainerEffects(c *ContainerCfg) (shapeEffects, bool) {
	if c.Shadow == nil && c.Gradient == nil &&
		c.BorderGradient == nil && c.Shader == nil &&
		c.ColorFilter == nil && c.BlurRadius == 0 {
		return shapeEffects{}, false
	}
	return shapeEffects{
		Shadow:         c.Shadow,
		Gradient:       c.Gradient,
		BorderGradient: c.BorderGradient,
		Shader:         c.Shader,
		ColorFilter:    c.ColorFilter,
		BlurRadius:     c.BlurRadius,
	}, true
}

func makeContainerEvents(c *ContainerCfg) (eventHandlers, bool) {
	if c.OnClick == nil && c.OnChar == nil &&
		c.OnKeyDown == nil && c.OnKeyUp == nil &&
		c.OnMouseMove == nil && c.OnMouseUp == nil &&
		c.OnMouseDown == nil &&
		c.OnHover == nil && !c.Hover.isSet() && c.OnGesture == nil &&
		c.OnFileDrop == nil && c.OnIMECommit == nil &&
		c.OnScroll == nil && c.OnMouseScroll == nil &&
		c.AmendLayout == nil && c.ScrollLinkX == "" &&
		c.ScrollExtentX == 0 && c.FitWidth == 0 &&
		!c.inkScrollX && !c.AcceptsTextInput &&
		c.Sound == SoundNone {
		return eventHandlers{}, false
	}
	return eventHandlers{
		OnClick:       c.OnClick,
		OnChar:        c.OnChar,
		OnKeyDown:     c.OnKeyDown,
		OnKeyUp:       c.OnKeyUp,
		OnMouseMove:   c.OnMouseMove,
		OnMouseDown:   c.OnMouseDown,
		OnMouseUp:     c.OnMouseUp,
		OnHover:       c.OnHover,
		hover:         c.Hover,
		OnGesture:     c.OnGesture,
		OnFileDrop:    c.OnFileDrop,
		onIMECommit:   c.OnIMECommit,
		onScroll:      c.OnScroll,
		OnMouseScroll: c.OnMouseScroll,
		AmendLayout:   c.AmendLayout,
		clickButton:   c.clickButton,
		amendOnRender: c.amendOnRender,
		hoverStatic:   c.hoverStatic,
		pointerAmend:  c.pointerAmend,
		scrollLinkX:   c.ScrollLinkX,
		scrollWindow:  c.scrollWindow,
		inkScrollX:    c.inkScrollX,
		clickOnSpace:  c.ClickOnSpace,
		clickOnEnter:  c.ClickOnEnter,
		soundCue:      c.Sound,
		rowClick:      c.rowClick,

		acceptsTextInput: c.AcceptsTextInput,

		scrollExtentX:   c.ScrollExtentX,
		scrollExtentMin: c.ScrollExtentMin,
		fitWidth:        c.FitWidth,
		fitOverMin:      c.fitOverMin,
	}, true
}

func makeContainerA11Y(c *ContainerCfg, w *Window) *accessInfo {
	if c.a11Y != nil {
		return c.a11Y
	}
	info := c.a11yInfo(w, "")
	if !c.A11YValue.IsSet() {
		return info
	}
	// a11yInfo returns nil when there is no label or description, and a
	// fresh arena slot otherwise, so filling in the value never touches a
	// shared accessInfo.
	if info == nil {
		info = w.allocAccessInfo(accessInfo{})
	}
	info.ValueNum = c.A11YValue.Now
	info.ValueMin = c.A11YValue.Min
	info.ValueMax = c.A11YValue.Max
	return info
}

func deriveContainerA11YRole(c *ContainerCfg) AccessRole {
	if c.A11YRole != AccessRoleNone {
		return c.A11YRole
	}
	if c.Scrollable {
		return AccessRoleScrollArea
	}
	return AccessRoleNone
}

// buildContainerShape constructs a Shape from a ContainerCfg.
// Uses pooled allocs for effects and events via w.
func buildContainerShape(cfg *ContainerCfg, w *Window) Shape {
	if cfg.DragScroll && !cfg.Scrollable {
		panic("gui: container with DragScroll:true requires Scrollable:true")
	}
	// A containerView built past container() — a widget that makes one
	// directly — still reaches here ID-less. The factory path above is
	// the main one; this keeps such a view off a shared scroll slot.
	if cfg.ID == "" {
		switch {
		case cfg.Scrollable:
			cfg.ID = w.autoLeaf("scroll")
		case cfg.Overflow:
			cfg.ID = w.autoLeaf("overflow")
		}
	}
	spacing, sizeBorder, radius, padding := applyContainerDefaults(cfg)
	shapeType := cfg.shapeType
	if shapeType == shapeNone {
		shapeType = shapeRectangle
	}
	shape := Shape{
		shapeType:            shapeType,
		ID:                   cfg.ID,
		Focusable:            cfg.Focusable,
		Axis:                 cfg.axis,
		scrollbarOrientation: cfg.scrollbarOrientation,
		touchDragAxis:        cfg.touchDragAxis,
		X:                    cfg.X,
		Y:                    cfg.Y,
		Width:                cfg.Width,
		MinWidth:             cfg.MinWidth,
		MaxWidth:             cfg.MaxWidth,
		Height:               cfg.Height,
		MinHeight:            cfg.MinHeight,
		MaxHeight:            cfg.MaxHeight,
		Clip:                 cfg.Clip,
		clipContents:         cfg.ClipContents,
		FocusSkip:            cfg.FocusSkip,
		Spacing:              spacing,
		Sizing:               cfg.Sizing,
		Padding:              padding,
		HAlign:               cfg.HAlign,
		VAlign:               cfg.VAlign,
		TextDir:              cfg.TextDir,
		Radius:               radius,
		Color:                cfg.Color,
		SizeBorder:           sizeBorder,
		ColorBorder:          cfg.ColorBorder,
		colorDisabled:        cfg.colorDisabled,
		Disabled:             cfg.Disabled,
		Float:                cfg.Float,
		floatAutoFlip:        cfg.FloatAutoFlip,
		floatMinAnchorWidth:  cfg.floatMinAnchorWidth,
		floatWindowFixed:     cfg.floatWindowFixed,
		overflowToAlign:      cfg.overflowToAlign,
		FloatAnchor:          cfg.FloatAnchor,
		FloatTieOff:          cfg.FloatTieOff,
		FloatOffsetX:         cfg.FloatOffsetX,
		FloatOffsetY:         cfg.FloatOffsetY,
		FloatZIndex:          cfg.FloatZIndex,
		Scrollable:           cfg.Scrollable,
		DragScroll:           cfg.DragScroll,
		OverDraw:             cfg.OverDraw,
		ScrollMode:           cfg.ScrollMode,
		Hero:                 cfg.Hero,
		AnimSnap:             cfg.AnimSnap,
		snapAsRule:           cfg.SnapAsRule,
		Wrap:                 cfg.Wrap,
		Overflow:             cfg.Overflow,
		tab:                  cfg.tab,
		Opacity:              cfg.Opacity.Get(1.0),
		A11YRole:             deriveContainerA11YRole(cfg),
		A11YState:            cfg.A11YState,
		a11Y:                 makeContainerA11Y(cfg, w),
	}
	snapRuleShape(&shape, w.BackingScale)
	if fx, ok := makeContainerEffects(cfg); ok {
		shape.fx = w.allocEffects(fx)
	}
	if ev, ok := makeContainerEvents(cfg); ok {
		shape.events = w.allocEventHandlers(ev)
	}
	// An identity transform with no TransformFn draws and hits like no
	// transform, so it costs no pointer.
	if cfg.TransformFn != nil || !cfg.Transform.IsIdentity() || cfg.inert {
		shape.xf = w.allocTransform(shapeTransform{
			static: cfg.Transform,
			fn:     cfg.TransformFn,
			inert:  cfg.inert,
		})
	}
	warnFixedSizingConflict(w, &shape)
	applyFixedSizingConstraints(&shape)
	return shape
}

// container is the fundamental layout builder. Factory
// functions (Column, Row, etc.) set axis then delegate here.
func container(cfg ContainerCfg) View {
	// Scroll offsets and the overflow count are keyed by ID, and the
	// scrollbars built below capture it now. An ID-less scrolling or
	// overflowing container therefore takes its generated leaf here, at
	// generation time, before anything reads cfg.ID (#881).
	if cfg.ID == "" && (cfg.Scrollable || cfg.Overflow) {
		kind := "scroll"
		if !cfg.Scrollable {
			kind = "overflow"
		}
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf(kind)
			return container(autoCfg)
		})
	}
	if cfg.Invisible { // after the auto-ID branch: a hidden one keeps its count (#1549)
		return invisibleContainerView()
	}
	// Resolve click handler.
	if cfg.OnAnyClick != nil {
		cfg.OnClick = cfg.OnAnyClick
	} else {
		cfg.clickButton = clickLeftOnly
	}
	if cfg.DragScroll {
		wrapDragScrollHover(&cfg)
	}

	content := cfg.Content
	if cfg.Scrollable {
		content = make([]View, 0, len(cfg.Content)+2)
		content = append(content, cfg.Content...)
		content = appendScrollbar(content, cfg.ScrollbarCfgX,
			ScrollbarHorizontal, cfg.ID)
		content = appendScrollbar(content, cfg.ScrollbarCfgY,
			ScrollbarVertical, cfg.ID)
	}

	return &containerView{
		cfg:     cfg,
		content: content,
	}
}

// Column arranges content top to bottom.
func Column(cfg ContainerCfg) View {
	cfg.axis = axisTopToBottom
	return container(cfg)
}

// Row arranges content left to right.
func Row(cfg ContainerCfg) View {
	cfg.axis = axisLeftToRight
	return container(cfg)
}

// Wrap arranges content left to right, flowing to the next
// line when container width is exceeded.
//
// Fit width on a Wrap resolves as fit-content (issue #379): the container
// takes min(single-row sum, its nearest definite-width ancestor's
// available), so it wraps within its parent instead of rendering one
// unwrapped row wider than it. A Fit chain with no definite ancestor — no
// Fixed/Fill width anywhere above — has no width to wrap within and keeps
// the single-row sum (a Row). Prefer Fill width when the wrap should fill
// the parent regardless.
//
// Setting Overflow on the same container is ignored: the two express
// contradictory strategies for the same condition and wrap wins (issue
// #380). gui.Debug reports the combination.
func Wrap(cfg ContainerCfg) View {
	cfg.axis = axisLeftToRight
	cfg.Wrap = true
	return container(cfg)
}

// Canvas places each child at its own X/Y and does not arrange them. Each
// child is still sized: a Fit child takes its content's size, and a Fill
// child is not stretched to the Canvas, so it takes its content's size too.
// HAlign and VAlign have no effect: a child at X 0 is at the left edge,
// inside the padding, in either text direction (#1358).
func Canvas(cfg ContainerCfg) View {
	return container(cfg)
}

// Circle creates a circular container.
func Circle(cfg ContainerCfg) View {
	cfg.axis = axisTopToBottom
	cfg.shapeType = shapeCircle
	return container(cfg)
}

func appendScrollbar(content []View, override *ScrollbarCfg, orientation ScrollbarOrientation, id string) []View {
	if override != nil {
		if override.Overflow == ScrollbarHidden {
			return content
		}
		merged := *override
		merged.Orientation = orientation
		merged.scrollID = id
		return append(content, scrollbar(merged))
	}
	return append(content, scrollbar(ScrollbarCfg{
		Orientation: orientation,
		scrollID:    id,
	}))
}

// invisibleContainerView provides a singleton immutable
// invisible placeholder. Since containerView is now
// cfg-by-value (no mutable template shape), a single instance
// is safe across the lifetime of the package.
var invisibleContainerViewSingleton = &containerView{
	cfg: ContainerCfg{
		Disabled: true,
		OverDraw: true,
		Padding:  NoPadding,
	},
}

func invisibleContainerView() *containerView {
	return invisibleContainerViewSingleton
}
