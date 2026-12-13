package gui

import (
	"strings"

	"github.com/go-gui-org/go-glyph"
)

// Shape is the only data structure used to draw to the screen. Each
// [Layout] node carries a *Shape pointer. The layout engine computes
// X, Y, Width, Height; the renderer reads those plus color, text,
// and effects to produce [RenderCmd] values.
//
// Widget factories populate Shape via Cfg structs. Users rarely
// construct Shapes directly — prefer the widget API.
type Shape struct {

	// Optional sub-structs (nil when unused)
	events  *eventHandlers     // event handlers
	TC      *ShapeTextConfig   // text/RTF fields
	fx      *shapeEffects      // visual effects
	a11Y    *accessInfo        // accessibility metadata
	bc      *shapeButtonColors // button hover/focus colors
	svgOpts *SvgParseOpts      // per-render SVG parse overrides
	xf      *shapeTransform    // visual transform (ContainerCfg.Transform)

	// ID is a user-assigned string identifier. Used for event routing,
	// form field lookup, and debugging. Optional but recommended for
	// interactive widgets.
	//
	// ID is the *leaf* name. The window-unique identity is effID, the
	// leaf joined to the IDs of its ID-bearing ancestors (see
	// id_resolve.go). Read idKey() — never ID — when using a shape as a
	// key into focus, scroll, hover or per-widget state.
	ID string

	// effID is the resolved, window-unique identity: the leaf joined to
	// the enclosing scope. Stamped during layout generation, where the
	// scope is known, by generateViewLayout and appendChildViews. It is
	// empty only on a shape that never went through generation — a
	// hand-built Layout in a test — where idKey() falls back to ID.
	// DebugStampDrift reports one that reached a real frame.
	effID string

	// focusOwner is the ID of the widget this shape renders for. A
	// composite widget sets it on an inner shape that must consult the
	// owner's focus and spell-check state — Input's text shape draws
	// the caret, selection, IME preedit and squiggles for the outer
	// container — without claiming the owner's identity. ID is an
	// identity and must be unique per window; focusOwner is a
	// reference and deliberately is not.
	//
	// The widget writes the owner's *leaf*; resolveFocusOwners rewrites
	// it in place to the owner's effID, because that is the key the
	// focus and input-state stores hold. That reference is the one
	// identity generation cannot stamp: it names an ancestor by leaf, so
	// resolving it needs the ancestor stack a walk has and a downward
	// scope string does not. In place rather than in a second
	// field: adding effID already moved Shape from the 288-byte size
	// class to the 320-byte one, and a second string would leave only 8
	// bytes of headroom before the next jump. It is safe on two counts —
	// the view phase rebuilds every shape each frame, and resolving an
	// already-effective value is a no-op (it contains IDSep, so it is
	// absolute).
	focusOwner string

	// Resource is an image file path, SVG source string, or data URI.
	// Interpreted by the rendering backend.
	Resource string

	Version     uint64 // for cache invalidation (DrawCanvas, etc.)
	FloatZIndex int    // stack order for floating elements; higher = on top

	// Structs
	shapeClip drawClip // calculated clipping rectangle
	Padding   Padding  // inner spacing

	// Numeric fields
	X float32 // final calculated X position (absolute)
	Y float32 // final calculated Y position (absolute)
	// Width is the stated size on the horizontal axis. On a Fixed
	// axis with a positive Width, MinWidth and MaxWidth are
	// overwritten with Width and never take effect (issue #635).
	Width float32
	// MinWidth floors the arranged width, except on a Fixed axis
	// with a positive Width, where it is overwritten with Width.
	// Zero or negative means unset.
	MinWidth float32
	// MaxWidth caps the arranged width, except on a Fixed axis
	// with a positive Width, where it is overwritten with Width.
	// Zero or negative means unset.
	MaxWidth float32
	// Height is the stated size on the vertical axis. On a Fixed
	// axis with a positive Height, MinHeight and MaxHeight are
	// overwritten with Height and never take effect (issue #635).
	Height float32
	// MinHeight floors the arranged height, except on a Fixed axis
	// with a positive Height, where it is overwritten with Height.
	// Zero or negative means unset.
	MinHeight float32
	// MaxHeight caps the arranged height, except on a Fixed axis
	// with a positive Height, where it is overwritten with Height.
	// Zero or negative means unset.
	MaxHeight float32
	Radius    float32 // corner radius
	Spacing   float32 // spacing between children

	// FloatOffsetX shifts the floating element horizontally from its
	// anchor position after FloatAnchor/FloatTieOff alignment.
	FloatOffsetX float32

	// FloatOffsetY shifts the floating element vertically from its
	// anchor position after FloatAnchor/FloatTieOff alignment.
	FloatOffsetY float32

	// SizeBorder is the width of the border drawn inside the
	// layout bounds. Affects content area calculation.
	SizeBorder float32

	Opacity   float32
	A11YState AccessState

	Color       Color
	ColorBorder Color
	// colorDisabled is the explicit disabled fill from a widget's
	// ColorSet.Disabled (#741). layoutDisables paints it into Color
	// when the shape ends up disabled, whether the flag came from the
	// widget or from an ancestor, and the renderer then skips the
	// disabled dim for the fill. Unset keeps the dim.
	colorDisabled Color
	Sizing        Sizing // sizing logic

	// Accessibility
	A11YRole AccessRole

	// Enums/bools
	Axis                 Axis
	shapeType            shapeType
	HAlign               HorizontalAlign
	VAlign               VerticalAlign
	ScrollMode           ScrollMode
	scrollbarOrientation ScrollbarOrientation
	// touchDragAxis is the axis a drag control under a touch moves
	// along. A touch pan along it goes to the control, also inside a
	// scrollable that scrolls on that axis (touchPressOnPan, #1226).
	touchDragAxis ScrollbarOrientation
	TextDir       TextDirection
	// inheritedDir is the nearest ancestor's explicit TextDir, stamped by
	// layoutParents (Auto: none). A shape built after the walk copies it.
	inheritedDir TextDirection

	// FloatAnchor is the attachment point on the floating element.
	// Combined with FloatTieOff to position the element relative
	// to its parent. See FloatAttach constants.
	FloatAnchor FloatAttach

	// FloatTieOff is the attachment point on the parent that the
	// floating element anchors to. See FloatAttach constants.
	FloatTieOff FloatAttach

	// Clip scissor-clips children to this element's bounds.
	Clip bool

	// alwaysRedraw makes a DrawCanvas re-run OnDraw every render pass
	// instead of trusting Version. See DrawCanvasCfg.AlwaysRedraw.
	alwaysRedraw bool

	// ClipContents enables stencil-buffer clipping for nested
	// containers. More expensive than Clip but supports nested
	// clipping hierarchies.
	clipContents bool

	Disabled bool

	// Float removes the element from normal layout flow and
	// positions it relative to its parent via FloatAnchor,
	// FloatTieOff, and FloatOffset.
	Float bool

	// FloatAutoFlip flips the float position (e.g. left→right)
	// to keep the element within the window bounds.
	floatAutoFlip bool

	// floatMinAnchorWidth makes a float at least as wide as its anchor:
	// layoutPipeline raises MinWidth to the anchor's width before the
	// width pass, so a dropdown list matches its field (#1155).
	floatMinAnchorWidth bool

	// floatWindowFixed marks a float that covers the window and is moved
	// to the window origin by its own AmendLayout (the command palette
	// backdrop). A render-only frame must not re-place it against its
	// parent: layoutReattachFloats skips it (#1440).
	floatWindowFixed bool

	// Focusable opts the widget into the keyboard-focus system.
	// It receives focus via click or Tab, and its per-widget input
	// state (cursor, selection, undo/redo) is keyed by ID. Requires
	// a non-empty ID. Tab order follows layout-tree (DFS) order.
	Focusable bool

	// FocusSkip excludes a Focusable widget from Tab traversal while
	// keeping it click-focusable and able to hold selection state
	// (used by Text/RTF/Markdown selection).
	FocusSkip bool

	// Scrollable makes the widget respond to scroll events (mouse
	// wheel, trackpad) and injects scrollbars. Scroll offset is keyed
	// by ID, so a Scrollable shape requires a non-empty ID. Used with
	// ScrollMode to control which axes scroll.
	Scrollable bool

	// DragScroll pans a Scrollable container when the pointer drags
	// its content (issue #783). Set from ContainerCfg.DragScroll;
	// honored only with Scrollable. The press is claimed before
	// children dispatch, so a pan suppresses the child click past
	// the drag threshold, while a tap replays the press for the
	// child untouched.
	DragScroll bool

	// OverDraw draws this element on top of siblings in the same
	// container without affecting layout. Used for overlays,
	// tooltips, and drag indicators.
	OverDraw bool

	// outOfFlow takes the shape out of its parent's layout flow, like
	// Float and OverDraw, but keeps it in the parent's layer and clip.
	// The owner places it in AmendLayout. Set by a slider Look for its
	// Fill and Handle parts (#664).
	outOfFlow bool
	// fillOutOfFlow, with outOfFlow, gives a Fill shape its parent's
	// whole content box on the main axis too, so it covers the parent
	// (fillOutOfFlowMain). Set by FlipPanel on its back face (#1020).
	// A slider Look part does not set it: it keeps its fit size.
	fillOutOfFlow bool
	// overflowToAlign makes a child wider than this container follow
	// the container's resolved HAlign: a right-aligned one is pinned at
	// the right edge and sticks out past the left, a centered one sticks
	// out on both sides. Without it an over-wide child is pinned at the
	// start edge (childCrossAxisHAlign). Set by a PanelSideEnd SidePanel,
	// so its content stays at the outer edge while it slides (#1513).
	overflowToAlign bool

	// Hero marks this element for hero transition animations. A hero
	// present both when NewHeroTransition is registered and after the
	// view change morphs between the two geometries; one that is only
	// on the new side fades in. A hero that LEFT the tree cannot fade
	// out — it is no longer there to draw.
	//
	// Matching is by effective ID, so a hero needs a non-empty ID and
	// the same ID-bearing ancestors on both sides. Hero without an ID
	// is inert.
	Hero bool

	// Wrap enables row-wrapping in horizontal-axis containers.
	// Children that exceed the container width wrap to the next
	// row.
	Wrap bool

	// Overflow allows content to extend beyond this element's
	// bounds. When false (default), content is clipped. When
	// true, scrollbars may appear if Scrollable is set.
	Overflow bool
	// tab selects layoutTabOverflow for a TabBar strip; nil for all others.
	// A pointer, so that Shape stays in its size class.
	tab *tabOverflowState

	// snapAsRule is ContainerCfg.SnapAsRule.
	snapAsRule SnapRule

	// QuarterTurns rotates the element in 90° clockwise
	// increments (0–3). Rotation is applied around the element
	// center.
	QuarterTurns uint8

	// AnimSnap marks the layout-transition channels this shape snaps
	// instead of easing. It inherits: applyTransitionRecursive ORs the
	// mask down the walk, so a snapped shape snaps its whole subtree.
	// Zero animates everything the active transition covers, which is
	// why it is safe on every shape that never sets it.
	AnimSnap AnimFlags

	// imageFilter is ImageCfg.Filter for an image shape: renderImage
	// copies it to RenderCmd.ImageFilter. A byte here, not a field on
	// the fx side struct, so a nearest image costs no allocation. It
	// moves Shape from 304 to 312 bytes on 64-bit, still in the 320-byte
	// class (TestShapeFitsSizeClass).
	imageFilter ImageFilter

	// fillGen matches scratchPools.fillGen when contentW and
	// contentH are valid for the current frame. Set during the
	// fill-height pass; read during position and scroll-offset
	// passes.
	fillGen uint32

	// contentW and contentH cache total content dimensions
	// computed during the fill phase, avoiding redundant
	// child-tree summation in position and scroll passes.
	contentW, contentH float32

	// inkOverflowW is how far painted ink reaches past Shape.Width on
	// the X axis. Text that cannot wrap (an unbreakable run wider than
	// the wrap width) overflows its box instead of growing it, because
	// the wrap width and Shape.Width are the same number and widening
	// the shape would re-wrap the text. Recording the overflow here
	// instead lets computeContentWidth report the true extent, so a
	// scroll container above the text can scroll to reach it. Set in
	// layoutPlainText, propagated upward by propagateInkOverflow, and
	// zero for everything that does not overflow.
	inkOverflowW float32

	// siblingSumGen matches scratchPools.fillGen when
	// siblingSumW and siblingSumH are valid for the current
	// frame. Separate from fillGen because sibling sums are
	// set on-demand inside layoutFillCrossAxis (not at
	// end-of-pass on every shape), and the width pass stamps
	// fillGen on all shapes before the height pass runs.
	siblingSumGen uint32

	// siblingSumW and siblingSumH cache the sum of sibling sizes
	// on the cross axis, computed during layoutFillCrossAxis.
	// Avoids O(n²) sibling iteration when multiple children of
	// the same parent trigger cross-axis fill.
	siblingSumW, siblingSumH float32
}

// NewShape returns a Shape with default field values.
func newShape() *Shape {
	return &Shape{
		Opacity: 1.0,
	}
}

// shapeType defines the kind of Shape.
type shapeType uint8

// shapeType constants.
const (
	shapeNone shapeType = iota
	shapeRectangle
	shapeText
	shapeImage
	shapeCircle
	shapeRTF
	shapeSVG
	shapeDrawCanvas
)

// TextDirection controls text/layout direction.
// exportaudit:keep — documented public API (widget_locale.md).
type TextDirection uint8

// TextDirection constants.
//
// The zero value is the unset default: an unset TextDir inherits the
// nearest ancestor's explicit TextDir, else the global locale, as the
// CSS dir attribute does: a container's TextDir covers its subtree.
const (
	TextDirAuto TextDirection = iota // nearest ancestor's TextDir, else the locale
	TextDirLTR
	TextDirRTL
)

// ScrollMode allows scrolling in one or both directions.
type ScrollMode uint8

// ScrollMode constants.
//
// The zero value scrolls both axes, so a container that never names a
// mode scrolls in both directions when it becomes Scrollable.
const (
	ScrollBoth ScrollMode = iota
	ScrollVerticalOnly
	ScrollHorizontalOnly
)

// ScrollbarOrientation determines scrollbar orientation.
// exportaudit:keep — collides with the container's scrollbarOrientation state
type ScrollbarOrientation uint8

// ScrollbarOrientation constants.
//
// The zero value means no scrollbar. Values stay internal: the
// orientation is set by the container that builds its own scrollbars,
// never by the caller.
const (
	ScrollbarNone ScrollbarOrientation = iota
	ScrollbarVertical
	ScrollbarHorizontal
)

// FloatAttach defines anchor points for floating elements.
type FloatAttach uint8

// FloatAttach constants.
const (
	FloatTopLeft FloatAttach = iota
	FloatTopCenter
	FloatTopRight
	// exportaudit:keep — one member of a public set; the set ships whole
	FloatMiddleLeft
	FloatMiddleCenter
	// exportaudit:keep — one member of a public set; the set ships whole
	FloatMiddleRight
	FloatBottomLeft
	FloatBottomCenter
	FloatBottomRight
)

// AccessRole identifies a shape's semantic role.
type AccessRole uint8

// AccessRole constants.
const (
	AccessRoleNone AccessRole = iota
	AccessRoleButton
	AccessRoleCheckbox
	AccessRoleColorWell
	AccessRoleCombobox
	AccessRoleDateField
	AccessRoleDialog
	AccessRoleDisclosure
	AccessRoleGrid
	AccessRoleGridCell
	AccessRoleGroup
	AccessRoleHeading
	AccessRoleImage
	AccessRoleLink
	AccessRoleList
	AccessRoleListItem
	AccessRoleMenu
	AccessRoleMenuBar
	AccessRoleMenuItem
	AccessRoleProgressBar
	AccessRoleRadioButton
	AccessRoleRadioGroup
	AccessRoleScrollArea
	AccessRoleScrollBar
	AccessRoleSlider
	AccessRoleSplitter
	AccessRoleStaticText
	AccessRoleSwitchToggle
	AccessRoleTab
	AccessRoleTabItem
	AccessRoleTextField
	AccessRoleTextArea
	AccessRoleToolbar
	AccessRoleTree
	AccessRoleTreeItem
	// AccessRoleToggleButton is a button that stays pressed while on
	// (ToggleButton, #1483). AccessStateChecked is its pressed state.
	// Backends map it to their toggle-button form: aria-pressed on the
	// web, the Toggle pattern on Windows, the toggle subrole on macOS,
	// ROLE_TOGGLE_BUTTON on Linux. Appended, so the values before it do
	// not move.
	AccessRoleToggleButton
)

// AccessState is a bitmask of dynamic accessibility states.
type AccessState uint16

// AccessState constants.
const (
	AccessStateNone     AccessState = 0
	AccessStateExpanded AccessState = 1
	AccessStateSelected AccessState = 2
	AccessStateChecked  AccessState = 4
	AccessStateRequired AccessState = 8
	AccessStateInvalid  AccessState = 16
	AccessStateBusy     AccessState = 32
	AccessStateReadOnly AccessState = 64
	AccessStateModal    AccessState = 128
	AccessStateLive     AccessState = 256
	AccessStateDisabled AccessState = 512
)

// Has checks if the state bitmask contains the given flag.
// Has(AccessStateNone) reports whether no state is set.
func (s AccessState) Has(flag AccessState) bool {
	if flag == AccessStateNone {
		return s == AccessStateNone
	}
	return s&flag == flag
}

// AccessValue is the current value of a range control (a slider, a
// stepper, a meter) as a screen reader reads it. Now lies between Min
// and Max. A value with Min equal to Max is unset: that range holds no
// value to report, so the zero AccessValue means "no value".
// exportaudit:keep — type of ContainerCfg.A11YValue (#664)
type AccessValue struct {
	Now float32
	Min float32
	Max float32
}

// IsSet reports whether v holds a value, that is Min differs from Max.
func (v AccessValue) IsSet() bool {
	return v.Min != v.Max
}

// drawClip represents a clipping rectangle.
type drawClip struct {
	X      float32
	Y      float32
	Width  float32
	Height float32
}

// ShapeTextConfig holds text/RTF-specific fields for a Shape.
type ShapeTextConfig struct {
	// anim is the paint-only frame of a TextCfg.Anim: reveal, shimmer
	// and motion. Nil for a text with nothing to apply. See
	// textAnimRender.
	anim *textAnimRender
	// ctrans is the content transition slot of a TextCfg with a
	// Transition and an ID. Nil for any other text. renderText reads
	// the progress of its run live, so render-only frames move the
	// text. See contentTransitionSlot.
	ctrans *contentTransitionSlot
	// rtf holds the rich-text fields. Only an RTF shape sets it; a plain
	// text leaves it nil, so a plain textView does not carry ~176 bytes
	// it never uses. See shapeRichText.
	rtf *shapeRichText
	// block is the chunked layout of Text at the shape's width, resolved
	// by plainTextBlock for the frame; it points into the per-identity
	// cache (nsTextBlock) when the shape has one. See textBlock.
	block *textBlock

	TextStyle *TextStyle
	Text      string
	// shown is Text as a single-line text shows it, masked for a
	// password and each CR and LF a space (#1452), set at generation
	// when it differs: a render-only frame then draws it without
	// building it again. Cleared where Text is written after generation.
	shown             string
	textSelBeg        uint32
	textSelEnd        uint32
	TextTabSize       uint32
	wrapCacheWidth    float32
	wrapCacheHeight   float32
	TextMode          TextMode
	textIsPassword    bool
	textIsPlaceholder bool
	// TextReadOnly suppresses IME preedit rendering for read-only
	// fields, which stay Focusable (for selection/cursor) but can
	// never commit a composition. See render_text.go.
	textReadOnly   bool
	textKeyboard   KeyboardKind // soft-keyboard kind asked for while focused (#770)
	wrapCacheValid bool
	// overflowScrollX opts this shape into ink-overflow accounting:
	// layoutPlainText records how far an unbreakable run reaches past
	// the wrap width in Shape.inkOverflowW so an ancestor scroll
	// container can reach it. Only Input's text shape sets it, which
	// keeps the content-width change off every other wrapped text.
	overflowScrollX bool
	// wrapSizingDefault marks a wrap box whose Fill width came from the
	// Text factory rather than the caller, so layoutPlainText may shrink
	// it back to its longest line under an aligning parent (#577).
	wrapSizingDefault bool
	// ellipsis is TextCfg.ellipsis.
	ellipsis bool
	// whole is Text before ellipsizeText cut it, so a second sizing pass
	// cuts the full text again.
	whole string
}

// shapeRichText is the part of shapeTextConfig only an RTF shape uses.
// It lives behind shapeTextConfig.rtf so plain text does not pay for it.
type shapeRichText struct {
	rTFRuns            *RichText
	rTFLayout          *glyph.Layout
	rtfGlyphRT         *glyph.RichText // cached conversion
	rTFFlatText        string          // concatenation of all run texts; rune↔byte conversion for selection
	rtfMathHashes      []int64         // cache keys per inline math object
	rTFBaseStyle       glyph.TextStyle
	rTFLineSpacing     float32 // gui LineSpacing; glyph.TextStyle drops it, so carried separately for BlockStyle
	hangingIndent      float32
	markdownID         string // non-empty when this RTF block belongs to a markdown widget
	markdownBlockStart uint32 // rune offset of this block within the markdown flat text
	markdownRuneLen    uint32 // rune count of this block's flat text
}

// rtfShapeText allocates an RTF shape's shapeTextConfig and its
// shapeRichText together, so the split costs no extra allocation.
type rtfShapeText struct {
	tc  ShapeTextConfig
	rtf shapeRichText
}

// newRTFShapeText returns an RTF shape's text config with rich linked
// in, both from one allocation.
func newRTFShapeText(mode TextMode, rich shapeRichText) *ShapeTextConfig {
	both := &rtfShapeText{
		tc:  ShapeTextConfig{TextMode: mode},
		rtf: rich,
	}
	both.tc.rtf = &both.rtf
	return &both.tc
}

// hasRtfLayout returns true if the shape has an RTF layout.
func (s *Shape) hasRtfLayout() bool {
	return s.TC != nil && s.TC.rtf != nil && s.TC.rtf.rTFLayout != nil
}

// TextMode controls how a text view renders text.
type TextMode uint8

// TextMode constants.
const (
	// TextModeSingleLine shows the text on one line and does not wrap.
	// A line break (CR or LF) shows as a space (#1452).
	TextModeSingleLine TextMode = iota
	// TextModeMultiline starts a new line at each line break and does
	// not wrap.
	TextModeMultiline
	// TextModeWrap wraps at word boundaries. It defaults Sizing to
	// FillFit, because wrapping needs a width to wrap to; the box then
	// shrinks back to its longest line when its container aligns it.
	// The lines inside the box are placed by TextStyle.Align.
	TextModeWrap
	TextModeWrapKeepSpaces
)

// BoxShadow defines drop shadow properties.
type BoxShadow struct {
	Color      Color
	OffsetX    float32
	OffsetY    float32
	BlurRadius float32
	// Spread grows the shadow's own shape beyond the caster before
	// blurring; zero is today's behavior.
	Spread float32
}

// GradientType specifies the gradient algorithm.
type GradientType uint8

// GradientType constants.
const (
	GradientLinear GradientType = iota
	GradientRadial
)

// GradientDirection specifies the gradient direction for linear
// gradients.
type GradientDirection uint8

// GradientDirection constants.
const (
	GradientToTop GradientDirection = iota
	GradientToTopRight
	GradientToRight
	GradientToBottomRight
	GradientToBottom
	GradientToBottomLeft
	GradientToLeft
	GradientToTopLeft
)

// GradientStop defines a color at a position along the gradient.
type GradientStop struct {
	Color Color
	Pos   float32 // 0.0 to 1.0
}

// GradientDef defines a gradient with stops and direction.
type GradientDef struct {
	Stops     []GradientStop
	angle     float32 // explicit angle in degrees
	Type      GradientType
	Direction GradientDirection
	hasAngle  bool // true when Angle overrides Direction
}

// AccessInfo holds string accessibility data.
type accessInfo struct {
	Label       string
	Description string
	ValueNum    float32
	ValueMin    float32
	ValueMax    float32
}

// hasEvents returns true if eventHandlers is allocated.
func (s *Shape) hasEvents() bool {
	return s.events != nil
}

// idKey returns the identity this shape is keyed by in every ID-keyed
// store and match: the resolved effID, falling back to the leaf ID on a
// shape that generation never stamped (a hand-built Layout in a test).
// Under an empty scope the two are equal, so the fallback only ever
// matters outside the generation path.
func (s *Shape) idKey() string {
	if s.effID != "" {
		return s.effID
	}
	return s.ID
}

// focusKey returns the ID whose focus and per-widget state this shape
// renders from: focusOwner when the shape belongs to a composite
// widget, otherwise its own ID. Empty for a shape that participates in
// neither, which is the signal to render no caret or selection.
//
// Both arms return an *effective* ID, because that is what the focus,
// input-state and spell-check stores hold.
func (s *Shape) focusKey() string {
	if s.focusOwner != "" {
		return s.focusOwner
	}
	return s.idKey()
}

// canTakeFocus reports whether a shape is eligible to hold keyboard
// focus: focusable, addressed by a non-empty ID, and not disabled.
// The ID arm reads idKey, the effective ID the focus store holds,
// not the leaf: the two agree for every generated shape, and the
// fallback covers a hand-built Layout the generator never stamped.
// FocusSkip is deliberately absent: a skipped widget is out of tab
// order but still takes click-focus. There is no Invisible arm:
// invisibility never reaches a shape, because every widget maps an
// invisible Cfg to the disabled invisibleContainerView singleton, so
// an invisible widget is already disabled here. The single predicate
// keeps dispatch (isFocusedTarget), tab order
// (collectFocusCandidates), mouse focus (mouseDownHandler) and the
// debug gate's focusable set from drifting apart again.
func (s *Shape) canTakeFocus() bool {
	return s.Focusable && s.idKey() != "" && !s.Disabled
}

// rendersFocusState reports whether this shape draws caret, selection
// or spell-check state for some widget: for itself when Focusable, or
// for the owner named by focusOwner. False for ordinary text, which
// must render none of it even when it carries an ID.
func (s *Shape) rendersFocusState() bool {
	return s.Focusable || s.focusOwner != ""
}

// PointInShape determines if the given point is within shapeClip.
func (s *Shape) PointInShape(x, y float32) bool {
	sc := s.shapeClip
	if sc.Width <= 0 || sc.Height <= 0 {
		return false
	}
	return x >= sc.X && y >= sc.Y &&
		x < (sc.X+sc.Width) && y < (sc.Y+sc.Height)
}

// PaddingLeft returns effective left padding (padding + border).
func (s *Shape) PaddingLeft() float32 {
	return s.Padding.Left + s.SizeBorder
}

// PaddingTop returns effective top padding (padding + border).
func (s *Shape) PaddingTop() float32 {
	return s.Padding.Top + s.SizeBorder
}

// paddingWidth returns total horizontal padding.
func (s *Shape) paddingWidth() float32 {
	return s.Padding.Width() + (s.SizeBorder * 2)
}

// paddingHeight returns total vertical padding.
func (s *Shape) paddingHeight() float32 {
	return s.Padding.Height() + (s.SizeBorder * 2)
}

// a11yLabel returns label if set, otherwise falls back to text.
//
// The fallback is a widget's ID, and an ID may be a scoped path
// ("settings:name") once its widget resolves its identity. A screen
// reader must announce a name, not a path, so only the last segment
// survives the fallback. An explicit A11YLabel is returned untouched —
// a colon an author wrote is part of the label.
func a11yLabel(label, text string) string {
	if label != "" {
		return label
	}
	// A trailing separator leaves nothing to announce, so the whole
	// string is better than silence.
	if i := strings.LastIndex(text, IDSep); i >= 0 &&
		i+len(IDSep) < len(text) {
		return text[i+len(IDSep):]
	}
	return text
}

// a11yProseLabel returns label if set, otherwise falls back to text
// unchanged. The fallback is display prose (a Label, Placeholder, or
// other text the user reads), not an ID path, so a colon in it
// ("Price: USD") is part of the name and must survive.
func a11yProseLabel(label, text string) string {
	if label != "" {
		return label
	}
	return text
}
