package gui

import "time"

// ContainerCfg configures container views ([Column], [Row], [Canvas],
// [Circle], [Wrap]). Containers layout children vertically,
// horizontally, or freely with sizing, alignment, scrolling,
// floating, borders, and event handling.
//
// # Title and group-box style
//
// When Title is set, the container renders a group-box label in its
// border, like an HTML fieldset/legend. TitleCorner picks the corner;
// the default is the top border at the leading edge. The box reserves
// room for the label on that side: the border, or a Circle's circle,
// moves in, and the padding grows if it is small. The label stays
// inside the box and its parent's clip; a label wider than the box
// overhangs the side away from its corner. A patch behind the label
// hides the border line; see TitleBG.
type ContainerCfg struct {
	// ColorFilter post-processes what the container and its subtree
	// render (tint, grayscale, blur and the like). Nil is no filter.
	ColorFilter *ColorFilter
	// Shadow draws a drop shadow behind the container's rounded
	// rect. Nil is no shadow. The value is shared, never mutated
	// per frame: theme elevation shadows (ShadowPopover and
	// ShadowDialog) are built once and handed round.
	Shadow *BoxShadow
	// Gradient fills the container with a gradient in place of
	// Color. Nil fills with Color.
	Gradient *GradientDef
	// BorderGradient paints the border with a gradient in place of
	// ColorBorder. Nil borders with ColorBorder.
	BorderGradient *GradientDef
	// Shader paints the fill with a custom GPU shader in place of
	// Color. Nil paints with Color (or Gradient).
	Shader *Shader

	a11Y *accessInfo

	// Event handlers
	OnClick     func(EventCtx)
	OnAnyClick  func(EventCtx)
	OnChar      func(EventCtx)
	OnKeyDown   func(EventCtx)
	OnKeyUp     func(EventCtx)
	OnMouseMove func(EventCtx)
	OnMouseDown func(EventCtx)
	OnMouseUp   func(EventCtx)

	// clickButton filters OnClick by mouse button (zero = any).
	// Set to clickLeftOnly for left-click-only widgets; avoids the
	// per-frame closure allocation a wrapper callback would cost.
	clickButton clickFilter
	// amendOnRender re-runs AmendLayout before the container is drawn in
	// a render-only frame, which skips view generation and layout. It is
	// for the looping built-in widgets whose animation changes only how
	// they are drawn: their hook reads the animation value, rewrites
	// paint (a child's position inside a clipping track, gradient stops,
	// a canvas Version) and refreshes the animation's view-bound
	// heartbeat. A hook that sets this must be idempotent on the
	// arranged tree and must not move anything another shape is sized
	// or placed from.
	amendOnRender bool
	// hoverStatic marks OnHover as depending only on whether the
	// pointer is over the shape, never on where inside it. A pointer
	// move that stays inside the shape then needs no rebuild
	// (window_idle_move.go, #973). Set only for a built-in hover whose
	// callback reads no position and calls no app code.
	hoverStatic bool
	// floatMinAnchorWidth makes a Float container at least as wide as
	// its anchor. See Shape.floatMinAnchorWidth.
	floatMinAnchorWidth bool

	// floatWindowFixed keeps a window-covering float where its AmendLayout
	// put it. See Shape.floatWindowFixed.
	floatWindowFixed bool
	// overflowToAlign: see Shape.overflowToAlign.
	overflowToAlign bool
	// pointerAmend marks an AmendLayout that reads the pointer position
	// (WithTooltip's enter and leave test). A move into or out of the
	// shape then rebuilds, so the hook sees it.
	pointerAmend bool

	// SnapAsRule marks the shape as a line for device-pixel snapping, so
	// that equal lines look equal at a fractional scale: layout gives the
	// line a width of whole device pixels; see [SnapRule]. [Separator]
	// sets it.
	SnapAsRule SnapRule
	// inkScrollX marks a scroll container whose sideways overflow is
	// only ink that an unbreakable text run paints past the right edge
	// of its box (Shape.inkOverflowW). That ink is on the right in
	// either direction, so the X offset is not mirrored under RTL
	// (scrollMirrorsX). Input sets it on its field.
	inkScrollX bool
	// scrollWindow makes a container with ScrollLinkX a window onto the
	// part of the linked container's content that moves, when that
	// container has a ScrollExtentX. [Window.ScrollWindow] sets it. See
	// scroll_window.go for what else it changes.
	scrollWindow bool
	// inert takes the container and everything in it out of input, the
	// way the HTML inert attribute does: no hit tests, no tab stops, no
	// accessibility nodes. It still draws. FlipPanel sets it on the face
	// that is turned away. It rides on the transform record, so setting
	// it gives the container one (see shapeTransform.inert).
	inert bool
	// rowClick is the click target of a list-like row, read by the
	// shared rowOnClick (row_click.go).
	rowClick *rowClick
	// colorDisabled is the explicit disabled fill a widget built on a
	// container passes down from its ColorSet.Disabled (#741). See
	// Shape.colorDisabled.
	colorDisabled Color

	// ClickOnSpace makes Space press the focused widget on key down and
	// fire OnClick on key up, like a mouse press and release. The press
	// shows in [Window.IsPressed] while the key is held; a focus change,
	// window blur or Escape cancels it without a click. The space
	// character is claimed so it does not type. Avoids the per-frame
	// closure allocation from spacebarToClick.
	// exportaudit:keep — caller-facing config (issue #372)
	ClickOnSpace bool

	// ClickOnEnter fires OnClick on Enter key via the key-down
	// dispatch path. Avoids the per-frame closure allocation from
	// enterToClick.
	// exportaudit:keep — caller-facing config (issue #372)
	ClickOnEnter bool

	// AcceptsTextInput marks a focusable container as an editable text
	// area for the platform input method (IME). Set it on the focus
	// holder of a custom-painted editor, such as a code editor or a
	// terminal drawn on a DrawCanvas. While the container holds focus,
	// the input method is active: CJK composition works, and preedit
	// text arrives through Window.IMECompText and commits through
	// OnChar.
	//
	// Leave it false for anything that does not take typed text. An
	// active input method claims keys for composition: on macOS,
	// Option+I turns into a dead key instead of a shortcut (#393). Set
	// it false while the editor is read-only, too. Input and the other
	// text fields need no flag; they enable the input method on their
	// own.
	// exportaudit:keep — caller-facing config (issue #999)
	AcceptsTextInput bool

	// Sound is the cue emitted when OnClick fires. SoundNone (the
	// zero value) is silent. Widget factories resolve this from the
	// theme's SoundSet before building the container, so a caller
	// setting it here overrides the theme for this instance.
	// Nothing is audible until the app installs a SoundPlayer.
	// exportaudit:keep — caller-facing config (issue #446)
	Sound SoundCue

	// OnScroll fires when the container receives scroll events.
	// Requires Scrollable and a scrollable Overflow/ScrollMode.
	// exportaudit:keep — caller-facing config (issue #372)
	OnScroll func(EventCtx)

	// OnMouseScroll fires when the mouse wheel turns over the container.
	// Unlike OnScroll it needs no Scrollable: a custom slider, stepper or
	// picker can take the wheel. Coordinates are shape-relative; read
	// ctx.Event.ScrollX and ScrollY. Call ctx.Consume() to keep the wheel
	// from also scrolling the scroll container below (#664).
	OnMouseScroll func(EventCtx)

	// AmendLayout runs after sizing to reposition overlays
	// (color picker circles, splitter handles) or manage hover
	// indicators. Coordinates are absolute.
	AmendLayout func(EventCtx)

	OnHover func(EventCtx)
	// Hover is a hover fill and cursor that gui paints itself. Prefer
	// it to an OnHover that only sets those: a pointer move inside the
	// shape then needs no rebuild (#977). See [HoverStyle].
	Hover      HoverStyle
	OnGesture  func(EventCtx)
	OnFileDrop func(EventCtx)
	// OnIMECommit fires when an IME composition commits. Requires
	// an active input session; use with IsIMEEnabled.
	// exportaudit:keep — caller-facing config (issue #372)
	OnIMECommit func(string, EventCtx)

	// ScrollbarCfgX/Y override scrollbar appearance for this
	// container. nil uses theme defaults. Only active when
	// Scrollable.
	ScrollbarCfgX *ScrollbarCfg
	ScrollbarCfgY *ScrollbarCfg

	// Identity
	ID string

	// Title renders a group-box label in the border. See the type doc.
	Title string

	// ScrollLinkX is the effective ID of a Scrollable container whose
	// horizontal offset this container follows. Its children move
	// sideways with that container's content, but this container does
	// not scroll itself: a frozen header above the rows of a grid uses
	// it, so each header stays above its column (#1293). Set Clip as
	// well, or the children are drawn past the edges. A wheel or
	// trackpad scroll over this container scrolls the linked one. The
	// offset is read after it was clamped for the frame, so the two
	// never drift apart, not even for one frame during a resize. Give
	// this container the same axis and horizontal padding as the linked
	// one, so both place their children at the same x. Keep both in the
	// same layer (the main tree, or one Float or dialog), or the linked
	// one in the main tree: a floating layer is laid out after the main
	// tree, so a main-tree container cannot follow a container inside a
	// float. Ignored on a Scrollable container, and when no Scrollable
	// container laid out before it in the frame has that ID, even if one
	// had it before.
	ScrollLinkX string

	// ScrollExtentX, when above 0 on a Scrollable container, is the width
	// of what the container scrolls sideways, in place of its widest
	// child. The container then keeps its children in place, and only the
	// scroll windows linked to it move their content: a grid whose first
	// columns stay in place sets it on its body to the width of a row and
	// builds each row with [Window.ScrollWindow].
	// exportaudit:keep — caller-facing config (issue #1364)
	ScrollExtentX float32
	// ScrollExtentMin is the narrowest a child row of a container with
	// ScrollExtentX can be. In a viewport narrower than that the first
	// part of the scroll range moves the rows themselves, so their end
	// can still be reached.
	// exportaudit:keep — caller-facing config (issue #1364)
	ScrollExtentMin float32
	// FitWidth, when above 0, is the width the container counts as when
	// its parent measures its content, in place of the width of its own
	// content. The parent's measure then carries it up: a parent of Fit
	// width sizes to it, and a Fill parent starts from that measure when
	// it shares a row with Fill siblings. The container
	// itself still takes the width its Sizing gives it, and shares a row
	// with its own Fill siblings as before. It suits a container that
	// scrolls or clips its content: content wider than FitWidth spills
	// over the container's neighbours otherwise. A data grid sets it on
	// its body, so the widths its flex columns grow to do not make a
	// parent of Fit width wider (#1457). Ignored on a Fixed width.
	// exportaudit:keep — caller-facing config (issue #1457)
	FitWidth float32
	A11YCfg

	// Content holds the child views displayed inside this container.
	Content []View

	// FloatZIndex is the stacking order among Float siblings:
	// higher draws later (on top). Equal values keep declaration
	// order.
	FloatZIndex int

	// Padding is the inset between the container's border and its
	// children. Unset takes the theme container padding.
	Padding Padding

	// Layout
	Spacing    Spacing
	SizeBorder Border
	Radius     Radius
	Opacity    Opt[float32]
	// Transform moves, turns, scales or skews how the container and
	// everything in it is drawn. Layout
	// ignores it: the container keeps its place, and so do its
	// neighbours. The zero value changes nothing. See [Transform].
	Transform Transform
	// TransformFn, when set, is read each time the container is drawn
	// and wins over Transform. Use it to animate: return a spring's or
	// tween's current value, and the view moves in render-only frames
	// with no rebuild. It runs under the frame lock, so it must only
	// read state and return. Do not change the window from it.
	// exportaudit:keep — caller-facing config (#1019)
	TransformFn func() Transform
	Width       float32
	Height      float32
	// MinWidth floors the arranged width, except on a Fixed-width
	// axis with a positive Width, where it is overwritten with
	// Width and never takes effect (issue #635). Zero means unset.
	MinWidth float32
	// MaxWidth caps the arranged width, except on a Fixed-width
	// axis with a positive Width, where it is overwritten with
	// Width and never takes effect (issue #635). Zero means unset.
	MaxWidth float32
	// MinHeight floors the arranged height, except on a
	// Fixed-height axis with a positive Height, where it is
	// overwritten with Height and never takes effect (issue #635).
	// Zero means unset.
	MinHeight float32
	// MaxHeight caps the arranged height, except on a Fixed-height
	// axis with a positive Height, where it is overwritten with
	// Height and never takes effect (issue #635). Zero means unset.
	MaxHeight float32

	// BlurRadius blurs what is behind the container's fill, in
	// pixels (a backdrop blur). 0 is none.
	BlurRadius float32

	// Behavior
	// Focusable opts the container into focus. Focus also needs a
	// non-empty ID; without one the container is inert to focus and
	// tab order. Unlike input controls, containers are opt-in.
	Focusable bool

	// Scrollable opts the container into the scroll system. Scroll
	// state is keyed by Cfg.ID — pass that same id to
	// Window.ScrollVerticalTo and friends. Requires a non-empty ID.
	Scrollable bool
	// DragScroll pans the container when the pointer drags its
	// content (issue #783). Requires Scrollable and a non-empty
	// ID. A drag past the threshold scrolls and suppresses the
	// press-point click; a tap clicks normally. Touch uses the
	// same path: the gesture pan fallback skips DragScroll
	// containers so one finger never scrolls twice.
	DragScroll   bool
	FloatOffsetX float32
	FloatOffsetY float32

	// Position
	// X and Y are the container's starting position. A free layout
	// (Canvas) honours them; normal flow overwrites them during
	// arrange, and a Float reads its place from its anchor instead.
	X float32
	Y float32

	A11YState AccessState

	// TitleBG is the color of the patch behind the group-box title
	// that hides the border line. It is painted as given, behind the
	// whole title, even when the box is disabled; ColorTransparent
	// turns the patch off.
	//
	// Unset, the patch covers the title from the border inward, not the
	// band outside it, and takes the color drawn there: the box's own fill
	// over its filled ancestors, translucent ones composited, or over
	// the window background. Where no one color is drawn there it is
	// left out and the border shows through the title: over a gradient
	// or shader fill, the box's own blurred fill, a ColorFilter, a
	// floating panel that is not opaque, or a see-through window. A
	// sibling drawn underneath, as in a Stack, is not seen: the patch
	// takes the container's color over it. Set TitleBG in these cases.
	TitleBG Color

	// TitleCorner is the group-box title's corner.
	TitleCorner TitleCorner

	Color       Color
	ColorBorder Color

	// Sizing
	Sizing Sizing

	// HAlign places the child boxes, not the text inside them. A child
	// that fills the axis has nowhere to move, so alignment does
	// nothing to it. To align the lines within a text box, set
	// TextStyle.Align.
	HAlign HorizontalAlign // ergonomics-audit:opt-plain — zero (HAlignStart) is the natural default; no distinct unset behavior
	VAlign VerticalAlign   // ergonomics-audit:opt-plain — zero (VAlignTop) is the natural default; no distinct unset behavior
	// TextDir sets the text direction for this subtree. Auto (zero)
	// takes the nearest ancestor's TextDir, else the locale's, as
	// the CSS dir attribute does.
	TextDir TextDirection
	// Wrap breaks Row children onto a new line when the row runs
	// out of width. A debugging note fires when Wrap and Overflow
	// are both set: Wrap wins and Overflow is ignored (#380).
	Wrap bool
	// Overflow hides children that do not fit in a left-to-right
	// container behind its last child, shown as the trigger (the
	// tab-strip pattern). It is skipped on a Scrollable container,
	// and ignored when Wrap is also set. The container takes a
	// generated ID when ID is empty, to key the hidden count.
	Overflow bool
	tab      *tabOverflowState

	// ScrollMode limits a Scrollable container to one axis. The
	// zero value scrolls both axes.
	ScrollMode ScrollMode
	// Clip clips the subtree to this container's rounded bounds
	// (its Radius, or its circle). Unlike ClipContents, the clip
	// follows the outer rounded rect; nested clipping containers
	// resolve to the tighter radius.
	Clip bool
	// ClipContents clips children to the container bounds. Default
	// false; containers clip via ScrollMode/Overflow when scrollable.
	// exportaudit:keep — caller-facing config (issue #372)
	ClipContents bool
	// FocusSkip keeps the container out of tab order. Programmatic
	// focus (SetFocus) still reaches it.
	FocusSkip bool
	Disabled  bool
	Invisible bool
	// OverDraw lets the shape paint past its own bounds, clipped by
	// its parent's clip instead of its own. Built-in scrollbars and
	// dropdowns ride over content edges this way. An OverDraw child
	// takes no space in its parent's spacing.
	OverDraw bool
	// Hero marks the element for a layout transition: matched by ID
	// between the old and new trees, it animates from its old rect
	// to its new one.
	Hero bool

	// AnimSnap holds layout-transition channels still for this
	// container and everything under it — AnimSnapSize to slide
	// without stretching, AnimSnapAll to exclude a scroll viewport or
	// grid body from a transition running elsewhere on screen. Zero
	// animates normally.
	AnimSnap AnimFlags

	// Floating
	Float bool
	// FloatAutoFlip mirrors the float to the opposite side when it
	// would cross the window edge.
	// exportaudit:keep — caller-facing config (issue #372)
	FloatAutoFlip bool
	FloatAnchor   FloatAttach
	FloatTieOff   FloatAttach

	// Accessibility
	A11YRole AccessRole

	// A11YValue is the value a screen reader reads for a range control
	// built on a container, such as a custom slider with
	// AccessRoleSlider. The zero value (Min equal to Max) reports no
	// value. The stock Slider sets its own (#664).
	// exportaudit:keep — caller-facing config for container-built range controls (#664)
	A11YValue AccessValue

	// Internal — set by factory functions.
	axis                 Axis
	shapeType            shapeType // zero = shapeRectangle
	scrollbarOrientation ScrollbarOrientation
	// touchDragAxis is the axis a drag control moves along (Slider,
	// Splitter handle). See Shape.touchDragAxis.
	touchDragAxis ScrollbarOrientation
}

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
			// BorderThin: WithBorders(false) zeroes the theme width,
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
		ts = DefaultTextStyle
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
