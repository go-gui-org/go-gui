package gui

import "fmt"

const splitterDefaultRatio = float32(0.5)

// SplitterOrientation controls how panes are arranged.
type SplitterOrientation uint8

// SplitterOrientation values.
const (
	SplitterHorizontal SplitterOrientation = iota
	SplitterVertical
)

var splitterOrientationText = [2][]byte{
	SplitterHorizontal: []byte("horizontal"),
	SplitterVertical:   []byte("vertical"),
}

// MarshalText implements encoding.TextMarshaler. // exportaudit:keep — stdlib interface method
func (o SplitterOrientation) MarshalText() ([]byte, error) {
	if int(o) < len(splitterOrientationText) {
		return splitterOrientationText[o], nil
	}
	return nil, fmt.Errorf("unknown SplitterOrientation %d", o)
}

// UnmarshalText implements encoding.TextUnmarshaler. // exportaudit:keep — stdlib interface method
func (o *SplitterOrientation) UnmarshalText(text []byte) error {
	switch string(text) {
	case "horizontal":
		*o = SplitterHorizontal
	case "vertical":
		*o = SplitterVertical
	default:
		return fmt.Errorf("unknown SplitterOrientation %q", text)
	}
	return nil
}

// SplitterCollapsed tracks which pane is collapsed, if any.
type SplitterCollapsed uint8

// SplitterCollapsed values.
const (
	SplitterCollapseNone SplitterCollapsed = iota
	SplitterCollapseFirst
	SplitterCollapseSecond
)

var splitterCollapsedText = [3][]byte{
	SplitterCollapseNone:   []byte("none"),
	SplitterCollapseFirst:  []byte("first"),
	SplitterCollapseSecond: []byte("second"),
}

// MarshalText implements encoding.TextMarshaler. // exportaudit:keep — stdlib interface method
func (c SplitterCollapsed) MarshalText() ([]byte, error) {
	if int(c) < len(splitterCollapsedText) {
		return splitterCollapsedText[c], nil
	}
	return nil, fmt.Errorf("unknown SplitterCollapsed %d", c)
}

// UnmarshalText implements encoding.TextUnmarshaler. // exportaudit:keep — stdlib interface method
func (c *SplitterCollapsed) UnmarshalText(text []byte) error {
	switch string(text) {
	case "none":
		*c = SplitterCollapseNone
	case "first":
		*c = SplitterCollapseFirst
	case "second":
		*c = SplitterCollapseSecond
	default:
		return fmt.Errorf("unknown SplitterCollapsed %q", text)
	}
	return nil
}

// SplitterState is an app-owned persistence model.
type SplitterState struct {
	Ratio     float32           `json:"ratio"`
	Collapsed SplitterCollapsed `json:"collapsed"`
}

// SplitterStateNormalize normalizes state before persisting.
// Replaces NaN/Inf with the default ratio, clamps to [0,1],
// and resets invalid Collapsed values.
func SplitterStateNormalize(state SplitterState) SplitterState {
	r := state.Ratio
	if !f32IsFinite(r) {
		r = splitterDefaultRatio
	}
	c := state.Collapsed
	if c > SplitterCollapseSecond {
		c = SplitterCollapseNone
	}
	return SplitterState{
		Ratio:     splitterNormalizeRatio(r),
		Collapsed: c,
	}
}

// SplitterPaneCfg configures one pane of a splitter.
type SplitterPaneCfg struct {
	Content []View
	// MinSize and MaxSize limit this pane along the split axis, in
	// pixels: width for SplitterHorizontal, height for SplitterVertical.
	// The ratio, a drag and the arrow keys all stay inside the limits of
	// both panes. MaxSize 0 is no limit. Do not set limits that cannot
	// all hold at the current size: the splitter then picks one of them.
	MinSize float32
	MaxSize float32
	// CollapsedSize is the pane's width/height when collapsed. Zero
	// collapses the pane fully. The other pane's MinSize and MaxSize
	// still apply, so a pane can stay larger than CollapsedSize.
	// exportaudit:keep — caller-facing config (issue #372)
	CollapsedSize float32
	// Collapsible enables the collapse button and collapse behavior
	// for this pane. A pane that is not Collapsible ignores
	// SplitterCfg.Collapsed, the collapse button and the Home/End keys.
	// exportaudit:keep — caller-facing config (issue #372)
	Collapsible bool
}

// splitterPaneCore holds pane fields needed by callbacks
// (excludes Content to avoid GC false retention).
type splitterPaneCore struct {
	minSize       float32
	maxSize       float32
	collapsible   bool
	collapsedSize float32
}

// SplitterCfg configures a splitter component.
type SplitterCfg struct {
	// OnChange runs when the user moves the handle (once for each
	// pointer move of a drag), presses a splitter key or clicks a
	// collapse button. It gets the new ratio, clamped to the pane limits
	// and to [0,1], and the new collapse state. The splitter does not
	// store either value: keep them in app state and pass them back as
	// Ratio and Collapsed, or the handle snaps back to the old place.
	// A drag or an arrow key reports SplitterCollapseNone. The
	// EventCtx has no Layout.
	OnChange func(float32, SplitterCollapsed, EventCtx)
	ID       string

	A11YCfg
	First  SplitterPaneCfg
	Second SplitterPaneCfg
	// Ratio is the first pane's share of the space that is not the
	// handle, from 0 to 1. Unset is 0.5. The pane limits clamp it.
	Ratio Opt[float32]
	// HandleSize is the handle's thickness in pixels. Unset takes the
	// theme (9). Values below 1 are raised to 1.
	HandleSize Opt[float32]
	// DragStep/DragStepLarge are the keyboard drag increments, as a
	// fraction of the ratio: the arrow key moves by DragStep, Shift and
	// the arrow key by DragStepLarge. Unset takes the theme (0.02 and
	// 0.10). Other modifiers do nothing.
	// exportaudit:keep — caller-facing config (issue #372)
	DragStep Opt[float32]
	// exportaudit:keep — caller-facing config (issue #372)
	DragStepLarge Opt[float32]
	// SizeBorder is the border width of the handle. Unset takes the
	// theme's splitter value.
	SizeBorder Border
	// Radius rounds the corners of the handle.
	Radius Radius
	// RadiusBorder rounds the grip and the collapse buttons. Unset takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	// Focusable lets the splitter take focus, with an ID, so the
	// keyboard keys work. It is off unless set.
	Focusable bool
	// ColorsHandle sets the handle's per-state colors. ColorHandle
	// below sets only the resting fill. Unlike ColorsHandle.Base, it
	// does not back Hover, Click or Focus: those use ColorsHandle.Base
	// when set, else the theme. When both are set, ColorHandle wins
	// for the resting fill. ColorsButton and ColorButton do the same
	// for the collapse buttons. ColorGrip and ColorButtonIcon are
	// single colors and stay flat. Unset takes the theme defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsHandle ColorSet
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHandle Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsButton ColorSet
	// exportaudit:keep — caller-facing config (issue #372)
	ColorButton Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorGrip Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorButtonIcon Color
	// Sizing is the size of the whole splitter. Unset is FillFill.
	Sizing Sizing
	// Orientation SplitterHorizontal puts the panes side by side (first
	// on the left) with a vertical handle: Ratio splits the width.
	// SplitterVertical stacks them (first on top): Ratio splits the
	// height.
	Orientation SplitterOrientation
	// Collapsed is the collapsed pane. It takes effect only for a pane
	// with Collapsible set; otherwise the splitter shows both panes.
	Collapsed SplitterCollapsed
	// ShowCollapseButtons adds a button on the handle for each
	// Collapsible pane. A click collapses that pane, or expands it again.
	// Without it the panes can still collapse with the keyboard.
	ShowCollapseButtons bool

	// Sound overrides the theme's toggle cues for the collapse
	// toggle — Theme.Sounds.ToggleOn when a pane collapses,
	// ToggleOff when it expands again. Dragging the handle is never
	// a cue: it is continuous, not an activation (issue #468).
	// exportaudit:keep — caller-facing config (issue #468)
	Sound SoundCue

	// SoundDisabled suppresses the splitter's sound regardless of
	// the theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #468)
	SoundDisabled bool

	// Disabled stops drag, keys and the collapse buttons.
	Disabled bool
	// Invisible drops the splitter: it takes no space and draws nothing.
	Invisible bool
}

// splitterCore holds callback-relevant fields.
type splitterCore struct {
	onChange      func(float32, SplitterCollapsed, EventCtx)
	id            string
	first         splitterPaneCore
	second        splitterPaneCore
	focusID       string
	ratio         float32
	handleSize    float32
	dragStep      float32
	dragStepLarge float32
	orientation   SplitterOrientation
	collapsed     SplitterCollapsed
	disabled      bool
	// Handle colors resolved from the (defaulted) cfg. The drag state
	// itself lives in window state (nsSplitterDrag), not on this core —
	// the view function rebuilds the core every frame, so a field here
	// would not survive a drag.
	colorsHandle ColorSet
	// Collapse cues, resolved at generation time. The handle's key
	// path reaches onChange directly, so dispatch never sees the
	// toggle (issue #468).
	soundCollapse SoundCue
	soundExpand   SoundCue
}

type splitterComputed struct {
	firstMain  float32
	secondMain float32
	handleMain float32
	ratio      float32
	collapsed  SplitterCollapsed
}

func newSplitterCore(cfg *SplitterCfg) *splitterCore {
	s := &defaultSplitterStyle
	return &splitterCore{
		id:          cfg.ID,
		focusID:     cfg.ID,
		orientation: cfg.Orientation,
		ratio:       cfg.Ratio.Get(splitterDefaultRatio),
		collapsed:   cfg.Collapsed,
		onChange:    cfg.OnChange,
		first: splitterPaneCore{
			minSize:       cfg.First.MinSize,
			maxSize:       cfg.First.MaxSize,
			collapsible:   cfg.First.Collapsible,
			collapsedSize: cfg.First.CollapsedSize,
		},
		second: splitterPaneCore{
			minSize:       cfg.Second.MinSize,
			maxSize:       cfg.Second.MaxSize,
			collapsible:   cfg.Second.Collapsible,
			collapsedSize: cfg.Second.CollapsedSize,
		},
		handleSize:    cfg.HandleSize.Get(s.HandleSize),
		dragStep:      cfg.DragStep.Get(s.dragStep),
		dragStepLarge: cfg.DragStepLarge.Get(s.dragStepLarge),
		disabled:      cfg.Disabled,
		colorsHandle:  cfg.ColorsHandle,
		soundCollapse: resolveSoundCue(
			guiTheme.Sounds.ToggleOn, cfg.Sound, cfg.SoundDisabled),
		soundExpand: resolveSoundCue(
			guiTheme.Sounds.ToggleOff, cfg.Sound, cfg.SoundDisabled),
	}
}

func applySplitterDefaults(cfg *SplitterCfg) {
	s := &defaultSplitterStyle
	cfg.Sizing = cfg.Sizing.Or(FillFill)
	// SplitterStyle's SizeBorder/Radius/radiusBorder were built and
	// then never read: unset, the handle and buttons fell through to
	// the generic container and button defaults instead. Under the
	// stock theme that only cost the corner radius (radiusMedium 5.5
	// rather than the splitter's radiusSmall 3.5), since both border
	// widths happen to be sizeBorderDef — but for a custom theme the
	// splitter's own values were dead. Seed them here so the style is
	// what renders.
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(s.SizeBorder)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(s.Radius)
	}
	if !cfg.RadiusBorder.IsSet() {
		cfg.RadiusBorder = RadiusPx(s.radiusBorder)
	}
	cfg.ColorsHandle = cfg.ColorsHandle.resolved(cfg.ColorHandle, s.ColorsHandle)
	cfg.ColorsButton = cfg.ColorsButton.resolved(cfg.ColorButton, s.ColorsButton)
	if !cfg.ColorGrip.IsSet() {
		cfg.ColorGrip = s.colorGrip
	}
	if !cfg.ColorButtonIcon.IsSet() {
		cfg.ColorButtonIcon = s.colorButtonIcon
	}
}

// splitterView implements View for the splitter. The splitter is a
// struct view rather than a plain factory because its inner IDs must be
// composed from the widget's *effective* ID, which only exists once a
// Window is in hand (see docs/specs/widget-id-per-scope-uniqueness.md).
// Composing them in the factory produced absolute strings that
// the resolve never joins, so every part stayed window-global under
// an ID-bearing ancestor (issue #264).
type splitterView struct {
	core *splitterCore
	cfg  SplitterCfg
}

// Splitter creates a two-pane splitter with drag/keyboard/collapse.
func Splitter(cfg SplitterCfg) View {
	applySplitterDefaults(&cfg)
	return &splitterView{cfg: cfg, core: newSplitterCore(&cfg)}
}

func (sv *splitterView) GenerateLayout(w *Window) Layout {
	cfg := &sv.cfg
	core := sv.core
	// Every part hangs off the splitter's effective ID, so two splitters
	// written with the same leaf under different ID-bearing panels do not
	// collide. With no ID-bearing ancestor, id == cfg.ID and the parts
	// keep their historical spellings ("sp:handle", "sp:pane:first").
	// The root shape carries the plain leaf; the framework joins it to
	// the same string.
	id := w.EffID(cfg.ID)

	layout := generateViewLayout(Canvas(ContainerCfg{
		ID:        cfg.ID,
		Focusable: cfg.Focusable,
		A11YRole:  AccessRoleSplitter,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Sizing:  cfg.Sizing,
		Padding: NoPadding,
		// Physical left, so positioning adds no alignment shift to the
		// panes that sizeChildren places (see splitterChildOrigin).
		HAlign:    HAlignLeft,
		Clip:      true,
		Disabled:  cfg.Disabled,
		Invisible: cfg.Invisible,
		OnKeyDown: func(ctx EventCtx) {
			splitterOnKeydown(core, ctx.Event, ctx.Window)
		},
		AmendLayout: func(ctx EventCtx) {
			splitterAmendLayout(core, ctx.Layout, ctx.Window)
		},
		Content: []View{
			splitterPane(ScopeID(id, "pane", "first"), cfg.First.Content),
			splitterHandleView(cfg, core, id),
			splitterPane(ScopeID(id, "pane", "second"), cfg.Second.Content),
		},
	}), w)
	setLayoutSizer(&layout, core, w)
	return layout
}

func splitterPane(id string, content []View) View {
	return Column(ContainerCfg{
		ID:         id,
		Sizing:     FixedFixed,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Clip:       true,
		Content:    content,
	})
}

func splitterOnDragMove(core *splitterCore, e *Event, w *Window) {
	if core.disabled {
		return
	}
	ly, ok := w.layout.FindByID(core.id)
	if !ok {
		return
	}
	mainSz := splitterMainSize(ly, core.orientation)
	handle := splitterHandleSizeFromLayout(ly, core.orientation,
		core.handleSize)
	available := f32Max(0, mainSz-handle)
	if available <= 0 {
		return
	}

	var cursorMain float32
	if core.orientation == SplitterHorizontal {
		cursorMain = e.MouseX - ly.Shape.X - (handle / 2)
	} else {
		cursorMain = e.MouseY - ly.Shape.Y - (handle / 2)
	}
	ratio := splitterClampRatio(core, available, cursorMain/available)
	splitterSetCursor(core.orientation, w)
	splitterEmitChange(core, ratio, SplitterCollapseNone, e, w)
}

// --- AmendLayout ---

func splitterAmendLayout(core *splitterCore, layout *Layout, w *Window) {
	if len(layout.Children) < 3 {
		return
	}
	// The core is built in the factory and holds the leaf cfg.ID; only
	// the stamped shape (via its idKey) knows the effective path,
	// so Amend — which runs on the splitter's own shape, every frame,
	// before any handler that looks the splitter up (FindByID) or moves
	// focus to it — is where the leaf becomes the identity.
	core.id = layout.Shape.idKey()
	if core.focusID != "" {
		core.focusID = core.id
	}

	// The handle's active (button-held) color is painted here, in the
	// last pass that can write the shape's color before the render:
	// layoutHover bails while the mouse is locked (a splitter drag runs
	// under MouseLock) and the lock's MouseMove handler paints nothing,
	// so a click-time paint alone would be overwritten by the next
	// frame's regeneration of the handle (which reseeds the base
	// color). The pressed flag is keyed by the splitter's effective ID
	// — the same key splitterOnHandleClick writes — and cleared on
	// MouseUp and by the lock's Cancel hook (capture revoked without a
	// release, issue #237). Guarding on the window's actual lock state
	// makes a stale flag unable to pin the handle active even if some
	// future path clears the lock without either.
	ps := StateMapRead[string, bool](w, nsSplitterDrag)
	if ps != nil && w.mouseIsLocked() {
		if pressed, ok := ps.Get(layout.Shape.idKey()); ok && pressed {
			// The press this pass can see; the pointer is under
			// lock, so hovered stays false. pick keeps the one
			// precedence rule (issue #720).
			hs := layout.Children[1].Shape
			hs.Color, hs.ColorBorder = core.colorsHandle.pick(stateFlags{
				disabled: hs.Disabled,
				pressed:  true,
			})
		}
	}
}

// sizeChildren gives the two panes and the handle the sizes
// splitterCompute decides and sizes what is inside each. It runs as the
// splitter's layoutSizer, once the splitter's own size is final.
func (core *splitterCore) sizeChildren(layout *Layout, w *Window) {
	if len(layout.Children) < 3 {
		return
	}
	computed := splitterCompute(core,
		splitterMainSize(layout, core.orientation))
	ox, oy := splitterChildOrigin(layout)
	if core.orientation == SplitterHorizontal {
		h := layout.Shape.Height
		splitterSizeChild(&layout.Children[0], ox, oy,
			computed.firstMain, h, w)
		splitterSizeChild(&layout.Children[1],
			ox+computed.firstMain, oy, computed.handleMain, h, w)
		splitterSizeChild(&layout.Children[2],
			ox+computed.firstMain+computed.handleMain, oy,
			computed.secondMain, h, w)
	} else {
		wid := layout.Shape.Width
		splitterSizeChild(&layout.Children[0], ox, oy,
			wid, computed.firstMain, w)
		splitterSizeChild(&layout.Children[1], ox,
			oy+computed.firstMain, wid, computed.handleMain, w)
		splitterSizeChild(&layout.Children[2], ox,
			oy+computed.firstMain+computed.handleMain,
			wid, computed.secondMain, w)
	}
}

// splitterChildOrigin is the X/Y, relative to a sizer's Canvas, that
// lands a child on the Canvas's own top-left corner. layoutPositions
// starts a Canvas's children at its content box, so the inset is
// taken back out: the panes cover the whole box, border included.
// Both Canvases set NoPadding, which makes the RTL start the same,
// and HAlignLeft, which adds no alignment shift.
func splitterChildOrigin(layout *Layout) (x, y float32) {
	return -layout.Shape.PaddingLeft(), -layout.Shape.PaddingTop()
}

// splitterSizeChild pins child at x, y (relative to its Canvas) and to
// width x height, and sizes its subtree.
func splitterSizeChild(
	child *Layout,
	x, y, width, height float32,
	w *Window,
) {
	child.Shape.Sizing = FixedFixed
	splitterPinShapeSize(child.Shape, width, height)
	child.Shape.X = x
	child.Shape.Y = y

	layoutSizes(child, w)

	// Re-apply the pin after the fit passes. The fit passes recompute
	// the pane's size from its content's minimums, which grows a
	// pinned-0 (collapsed) pane back into a sliver that draws underneath
	// the handle (issue #263). The re-assert is what the downstream
	// scroll, position, amend and render passes see, so a collapsed pane
	// reaches exactly its computed size. For panes pinned >0 it is a
	// no-op — those sizes already survived the fit passes — and it makes
	// the sizing contract structural: pane sizes come from splitterCompute
	// (ratio/min/max), never from content, which is clipped (Clip: true)
	// when larger.
	splitterPinShapeSize(child.Shape, width, height)
}

// splitterPinShapeSize pins a shape to the exact size splitterCompute
// decided. Applied once before the fit passes (so the fixed sizing is
// seeded) and re-applied after them; see splitterSizeChild for why.
func splitterPinShapeSize(shape *Shape, width, height float32) {
	shape.Width = f32Max(0, width)
	shape.Height = f32Max(0, height)
	shape.MinWidth = shape.Width
	shape.MaxWidth = shape.Width
	shape.MinHeight = shape.Height
	shape.MaxHeight = shape.Height
}

// --- Pure computation helpers ---

func splitterCompute(core *splitterCore, mainSize float32) splitterComputed {
	handle := splitterHandleSize(core.handleSize, mainSize)
	available := f32Max(0, mainSize-handle)
	ratio := splitterClampRatio(core, available, core.ratio)
	collapsed := splitterEffectiveCollapsed(core, core.collapsed)

	var first, second float32
	switch collapsed {
	case SplitterCollapseFirst:
		first, second = splitterCollapsedFirst(core, available)
	case SplitterCollapseSecond:
		first, second = splitterCollapsedSecond(core, available)
	default:
		first = splitterClampFirstSize(core, available, ratio*available)
		second = f32Max(0, available-first)
		if available > 0 {
			ratio = first / available
		} else {
			ratio = splitterDefaultRatio
		}
	}
	return splitterComputed{
		firstMain:  first,
		secondMain: second,
		handleMain: handle,
		ratio:      ratio,
		collapsed:  collapsed,
	}
}

func splitterCollapsedFirst(core *splitterCore, available float32) (float32, float32) {
	firstTarget := f32Clamp(core.first.collapsedSize, 0, available)
	secondMin := f32Max(0, core.second.minSize)
	secondMax := splitterLimitMax(core.second.maxSize, available)
	secondMin = min(secondMin, secondMax)
	second := f32Clamp(available-firstTarget, secondMin, secondMax)
	first := f32Max(0, available-second)
	first = f32Min(first, splitterLimitMax(core.first.maxSize, available))
	second = f32Max(0, available-first)
	return first, second
}

func splitterCollapsedSecond(core *splitterCore, available float32) (float32, float32) {
	secondTarget := f32Clamp(core.second.collapsedSize, 0, available)
	firstMin := f32Max(0, core.first.minSize)
	firstMax := splitterLimitMax(core.first.maxSize, available)
	firstMin = min(firstMin, firstMax)
	first := f32Clamp(available-secondTarget, firstMin, firstMax)
	second := f32Max(0, available-first)
	second = f32Min(second, splitterLimitMax(core.second.maxSize, available))
	return f32Max(0, available-second), f32Max(0, second)
}

func splitterMainSize(layout *Layout, orientation SplitterOrientation) float32 {
	if orientation == SplitterHorizontal {
		return layout.Shape.Width
	}
	return layout.Shape.Height
}

func splitterHandleSizeFromLayout(
	layout *Layout,
	orientation SplitterOrientation,
	fallback float32,
) float32 {
	if len(layout.Children) > 1 {
		handle := layout.Children[1]
		if orientation == SplitterHorizontal {
			return handle.Shape.Width
		}
		return handle.Shape.Height
	}
	return fallback
}

func splitterHandleSize(handleSize, mainSize float32) float32 {
	size := f32Max(1, handleSize)
	if mainSize <= 0 {
		return size
	}
	return f32Min(size, mainSize)
}

func splitterClampRatio(core *splitterCore, available, ratio float32) float32 {
	if available <= 0 {
		return splitterDefaultRatio
	}
	target := splitterNormalizeRatio(ratio) * available
	first := splitterClampFirstSize(core, available, target)
	return first / available
}

func splitterClampFirstSize(core *splitterCore, available, target float32) float32 {
	lower, upper := splitterBounds(core, available)
	lower = f32Clamp(lower, 0, available)
	upper = f32Clamp(upper, 0, available)
	if lower <= upper {
		return f32Clamp(target, lower, upper)
	}
	return f32Clamp(target, upper, lower)
}

func splitterBounds(core *splitterCore, available float32) (float32, float32) {
	firstMin := f32Max(0, core.first.minSize)
	firstMax := splitterLimitMax(core.first.maxSize, available)
	firstMin = min(firstMin, firstMax)
	secondMin := f32Max(0, core.second.minSize)
	secondMax := splitterLimitMax(core.second.maxSize, available)
	secondMin = min(secondMin, secondMax)
	lower := f32Max(firstMin, available-secondMax)
	upper := f32Min(firstMax, available-secondMin)
	return lower, upper
}

func splitterLimitMax(value, available float32) float32 {
	if value > 0 {
		return f32Clamp(value, 0, available)
	}
	return available
}

func splitterNormalizeRatio(ratio float32) float32 {
	return f32Clamp(ratio, 0, 1)
}

func splitterCurrentRatio(core *splitterCore, w *Window) float32 {
	ly, ok := w.layout.FindByID(core.id)
	if !ok {
		return splitterNormalizeRatio(core.ratio)
	}
	mainSz := splitterMainSize(ly, core.orientation)
	handle := splitterHandleSizeFromLayout(ly, core.orientation,
		core.handleSize)
	return splitterClampRatio(core, f32Max(0, mainSz-handle), core.ratio)
}

func splitterToggleTarget(core *splitterCore, current SplitterCollapsed) SplitterCollapsed {
	active := splitterEffectiveCollapsed(core, current)
	if active != SplitterCollapseNone {
		return active
	}
	if core.first.collapsible {
		return SplitterCollapseFirst
	}
	if core.second.collapsible {
		return SplitterCollapseSecond
	}
	return SplitterCollapseNone
}

func splitterArrowStep(core *splitterCore, orient SplitterOrientation,
	sign float32, mod Modifier, available, ratio float32,
) (float32, bool) {
	if core.orientation != orient {
		return ratio, false
	}
	if mod != ModNone && mod != ModShift {
		return ratio, false
	}
	step := core.dragStep
	if mod == ModShift {
		step = core.dragStepLarge
	}
	return splitterClampRatio(core, available,
		ratio+sign*splitterStep(step)), true
}

func splitterToggleCollapse(core *splitterCore,
	current SplitterCollapsed,
) (SplitterCollapsed, bool) {
	target := splitterToggleTarget(core, current)
	if target == SplitterCollapseNone {
		return current, false
	}
	if current == target {
		return SplitterCollapseNone, true
	}
	return target, true
}

// splitterStep returns step, falling back to 0.02 as a safety net.
// applySplitterDefaults normally guarantees a non-zero value from the
// theme, but this guards against direct splitterCore construction in
// tests or internal callers.
func splitterStep(step float32) float32 {
	if step > 0 {
		return step
	}
	return 0.02
}

func splitterEffectiveCollapsed(core *splitterCore, collapsed SplitterCollapsed) SplitterCollapsed {
	switch collapsed {
	case SplitterCollapseFirst:
		if core.first.collapsible {
			return SplitterCollapseFirst
		}
		return SplitterCollapseNone
	case SplitterCollapseSecond:
		if core.second.collapsible {
			return SplitterCollapseSecond
		}
		return SplitterCollapseNone
	default:
		return SplitterCollapseNone
	}
}

func splitterEmitChange(
	core *splitterCore,
	ratio float32, collapsed SplitterCollapsed,
	e *Event, w *Window,
) {
	state := SplitterStateNormalize(SplitterState{
		Ratio:     ratio,
		Collapsed: collapsed,
	})
	if core.onChange != nil {
		core.onChange(state.Ratio, state.Collapsed, EventCtx{nil, e, w})
	}
	splitterFocus(core, w)
	e.IsHandled = true
}

func splitterFocus(core *splitterCore, w *Window) {
	if core.focusID != "" {
		w.SetFocus(core.focusID)
	}
}

func splitterSetCursor(orientation SplitterOrientation, w *Window) {
	if orientation == SplitterHorizontal {
		w.SetMouseCursorEW()
	} else {
		w.SetMouseCursorNS()
	}
}
