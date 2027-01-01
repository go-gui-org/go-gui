package gui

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

	// Event handlers. Mouse coordinates in these callbacks are
	// shape-local. Nothing is consumed for you: a callback that
	// acts on the event calls ctx.Consume().

	// OnClick runs on a left press. Read ctx.Event.MouseButton only
	// as a sanity check; non-left presses do not reach it.
	OnClick func(EventCtx)
	// OnAnyClick runs on a press of any mouse button and replaces
	// OnClick when both are set. Read ctx.Event.MouseButton to tell
	// the buttons apart.
	OnAnyClick func(EventCtx)
	// OnChar runs for each typed character while the container is
	// focused (Focusable and a non-empty ID). The character is
	// ctx.Event.CharCode.
	OnChar func(EventCtx)
	// OnKeyDown runs on a key press while the container is focused.
	OnKeyDown func(EventCtx)
	// OnKeyUp runs on a key release while the container is focused.
	OnKeyUp func(EventCtx)
	// OnMouseMove runs as the pointer moves over the container.
	OnMouseMove func(EventCtx)
	// OnMouseDown runs on a mouse button press over the container.
	// ctx.Event.MouseButton names the button.
	OnMouseDown func(EventCtx)
	// OnMouseUp runs on a mouse button release over the container.
	OnMouseUp func(EventCtx)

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

	// OnHover runs in each layout pass while the pointer is over
	// the container, not once on enter. A pointer move inside it
	// causes a new pass, so it runs again (window_idle_move.go).
	// Never on a Disabled container. MouseX/MouseY on its event are
	// shape-local, as in OnClick.
	OnHover func(EventCtx)
	// Hover is a hover fill and cursor that gui paints itself. Prefer
	// it to an OnHover that only sets those: a pointer move inside the
	// shape then needs no rebuild (#977). See [HoverStyle].
	Hover HoverStyle
	// OnGesture runs for a touch gesture recognized over the
	// container. Read GestureType and GesturePhase, the pan deltas
	// GestureDX and GestureDY, PinchScale, GestureRotation, and
	// the touch centroid CentroidX and CentroidY from ctx.Event.
	OnGesture func(EventCtx)
	// OnFileDrop runs when files are dropped onto the container.
	// The dropped path is ctx.Event.FilePath.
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
	// fitOverMin lets FitWidth count under the box's own minimum, for a
	// box whose content sets that minimum (a flex table row, #1744).
	fitOverMin bool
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
	// Opacity fades the container and everything in it, from 0 to 1. Unset
	// is 1. It multiplies with the opacity of the containers around it. To
	// fade only the fill or the border, use Color.WithOpacity. Children are
	// faded one by one, so two that overlap show through each other.
	Opacity Opt[float32]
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
	// state is keyed by the effective ID: Cfg.ID joined to its ID-bearing
	// ancestors. Pass that to Window.ScrollVerticalTo and friends; read it
	// with Window.ResolveID rather than spelling it. Requires a non-empty
	// ID.
	Scrollable bool
	// DragScroll pans the container when the pointer drags its
	// content (issue #783). Requires Scrollable and a non-empty
	// ID. A drag past the threshold scrolls and suppresses the
	// press-point click; a tap clicks normally. Touch uses the
	// same path: the gesture pan fallback skips DragScroll
	// containers so one finger never scrolls twice.
	DragScroll bool
	// FloatOffsetX and FloatOffsetY shift a Float container from
	// its tied position, in pixels. Under RTL the X offset mirrors.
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
	// Float takes the container out of flow: siblings lay out as if
	// it were absent, and it is positioned over the tree by its
	// anchor (FloatAnchor/FloatTieOff below), clamped to the window.
	Float bool
	// FloatAutoFlip mirrors the float to the opposite side when it
	// would cross the window edge.
	// exportaudit:keep — caller-facing config (issue #372)
	FloatAutoFlip bool
	// FloatAnchor is the point on the anchor the float ties to: the
	// nearest non-float ancestor's rect, or the window rect for a
	// top-level float. Zero is FloatTopLeft.
	FloatAnchor FloatAttach
	// FloatTieOff is which point of the float itself sits on the
	// anchor point. Zero is FloatTopLeft (the float's top-left goes
	// at the anchor point).
	FloatTieOff FloatAttach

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
