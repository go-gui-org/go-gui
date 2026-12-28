package gui

// Focus appearance for container-shaped widgets.
//
// A focus cue (glow, outline, focus border, focus fill) shows for keyboard
// use only (#1720, docs/specs/focus-visible.md). A paint site asks
// focusCue or shapeFocusCue, never IsFocus. IsFocus stays the question for
// logic: key dispatch, the caret, IME and blur.
//
// Button reaches its focus colors through shapeButtonColors and
// buttonAmendLayout. Everything else that is focusable but not a button
// — Select, Listbox, Table — has to restyle its own shape once focus
// lands on it, because focus is resolved after layout and the shape is
// already built by then.
//
// That was open-coded per widget, which is why Listbox and Table simply
// had no focus ring: nothing forced the question at the point a widget
// was written (issue #335, audit section 6). One helper makes the
// convention reachable, so a new focusable container gets a ring by
// asking for one rather than by remembering the mechanism.

// focusCue reports whether the widget with this effective ID shows its
// focus cue: it has focus and the last input was not a press.
func (w *Window) focusCue(effectiveID string) bool {
	return !w.viewState.pointerInput && w.IsFocus(effectiveID)
}

// shapeFocusCue is focusCue for a shape that may take text input. A text
// field shows its cue after a press too, because the cue says where typing
// goes.
func (w *Window) shapeFocusCue(s *Shape) bool {
	if s.events != nil && s.events.acceptsTextInput {
		return w.IsFocus(s.idKey())
	}
	return w.focusCue(s.idKey())
}

// keyShowsFocus reports whether this key down is keyboard use that brings
// the focus cue back. A modifier alone is not, and a Ctrl, Alt or Super
// chord is a command (Cmd+C after a click shows no ring). The navigation
// keys count with any modifier (Alt+Down opens the date calendar). Tab
// counts plain or with Shift, not as the OS's Alt+Tab.
func keyShowsFocus(e *Event) bool {
	switch e.KeyCode {
	case KeyLeftShift, KeyLeftControl, KeyLeftAlt, KeyLeftSuper,
		KeyRightShift, KeyRightControl, KeyRightAlt, KeyRightSuper:
		return false
	case KeyUp, KeyDown, KeyLeft, KeyRight,
		KeyHome, KeyEnd, KeyPageUp, KeyPageDown:
		return true
	}
	// Masked: two backends OR held mouse buttons into Modifiers.
	return e.Modifiers&(ModCtrl|ModAlt|ModSuper) == 0
}

// focusOutline is the extra focus ring of Radio and Button (#1430).
// Radio takes it outside its circle, so the gap shows the real
// background. A Button takes it inside its edge: it paints nothing past
// the button's bounds, so a parent or neighbour that only touches the
// button leaves it whole, and the gap shows the button's own fill.
type focusOutline struct {
	width, gap float32
	color      Color
	inset      bool
}

// radioFocusOutline is a Radio's ring, outside its circle, in its focus
// border color. Call it during generation only, so a surrounding Themed
// scope applies.
func radioFocusOutline(color Color) focusOutline {
	return focusOutline{
		width: guiTheme.focusOutlineWidth,
		gap:   guiTheme.focusOutlineGap,
		color: color,
	}
}

// buttonFocusOutline is a Button's ring, inside its edge. labelColor is a
// filled variant's ColorTextOnAccent, or unset for the theme's text color.
// buttonAmendLayout replaces it with the color of the text it finds, so
// it shows on a button with no text. Call it during generation only.
func buttonFocusOutline(labelColor Color) focusOutline {
	if !labelColor.IsSet() {
		labelColor = defaultTextStyle.Color
	}
	return focusOutline{
		width: guiTheme.focusOutlineWidthButton,
		gap:   guiTheme.focusOutlineGap,
		color: labelColor,
		inset: true,
	}
}

// focusOutlineSize maps a theme's ring width or gap to a usable one. A
// negative or non-finite value reads as zero, so it cannot reach the
// render rect.
func focusOutlineSize(v float32) float32 {
	if !f32IsFinite(v) || v < 0 {
		return 0
	}
	return v
}

// resolveFocusOutline fills the theme's ring geometry from cfg.
func (t *Theme) resolveFocusOutline(cfg ThemeCfg) {
	t.focusOutlineWidth = focusOutlineSize(
		cfg.SizeFocusRing.Get(sizeFocusRingDef))
	t.focusOutlineWidthButton = focusOutlineSize(
		cfg.SizeFocusRing.Get(sizeFocusRingButtonDef))
	t.focusOutlineGap = focusOutlineSize(
		cfg.SizeFocusRingGap.Get(sizeFocusRingGapDef))
}

// visible reports whether the ring would draw anything.
func (o focusOutline) visible() bool {
	return o.width > 0 && o.color.A > 0
}

// reach is how far past the control's bounds the ring paints.
func (o focusOutline) reach() float32 {
	if o.inset || !o.visible() {
		return 0
	}
	return o.gap + o.width
}

// applyFocusOutline hangs the ring on a shape that currently holds, or
// stands for, focus. Like applyFocusRingShadow it allocates the effects
// record only here, so only the focused control pays.
func applyFocusOutline(shape *Shape, w *Window, o focusOutline) {
	if !o.visible() {
		return
	}
	if shape.fx == nil {
		shape.fx = w.allocEffects(shapeEffects{focusOutline: o})
		return
	}
	shape.fx.focusOutline = o
}

// focusRingBorderWidth is the stroke width of the keyboard-focus ring
// a container paints on its border.
//
// It is a const, never a theme's SizeBorder: a borderless theme sets
// that to 0 (ThemeLight does, issue #390), and the keyboard cursor
// has to be visible in every theme.
const focusRingBorderWidth = 1

// focusRingBorderAmend returns the AmendLayout hook that strokes a
// focus ring — SizeBorder + ColorBorder — on the shape that currently
// holds key.
//
// Key is an effective ID, tested via focusCue. It may be a foreign ID:
// a list row has no identity of its own, so its ring tests the owning
// list's key; the color swatch's ring lives on its color layer, so it
// captures the control's effective ID at generation instead.
//
// The ring is applied from AmendLayout, never from the Cfg: a border in
// the config insets content and would shift what the ring is meant to
// outline (the plane's gradient would move 1px off its marker
// positions). AmendLayout runs after arrange, so a ring set there
// strokes the edge without moving anything inside it.
//
// Returns nil when there is nothing to paint — no key, no width, no
// color — so a caller that cannot hold focus pays no closure. A
// disabled shape never shows focus: it cannot hold it, and the dimmed
// fill already reads as inert.
func focusRingBorderAmend(
	key string, width float32, color Color,
) func(EventCtx) {
	if key == "" || width <= 0 || !color.IsSet() {
		return nil
	}
	return func(ctx EventCtx) {
		if ctx.Layout == nil || ctx.Window == nil {
			return
		}
		shape := ctx.Layout.Shape
		if shape == nil || shape.Disabled {
			return
		}
		if !ctx.Window.focusCue(key) {
			return
		}
		shape.SizeBorder = width
		shape.ColorBorder = color
	}
}

// colorControlFocusRing fills in the focus ring for a color-picker
// control — the plane, wheel, channel slider and swatch.
//
// All four are focusable and draggable and drew no focus indication of
// any kind, so a keyboard user had no way to tell which one they were
// on (issue #335, audit section 6). They are also the awkward case: a
// gradient surface cannot tint on hover or focus the way a button fill
// can, because the fill *is* the value being edited. The ring goes on
// the border instead, via focusRingBorderAmend.
//
// A theme that never decided a focus colour yields a nil hook, which
// amendAll drops — the control's own AmendLayout survives untouched.
func colorControlFocusRing(cfg *ContainerCfg, key string) {
	cfg.AmendLayout = amendAll(cfg.AmendLayout, focusRingBorderAmend(
		key, focusRingBorderWidth, defaultColorPickerStyle.Colors.BorderFocus))
}

// amendAll runs several AmendLayout hooks in order, skipping nil ones,
// and returns nil when nothing is left to run.
//
// A shape has one AmendLayout slot, so a widget that already uses it for
// something else — Listbox captures its arranged height there — cannot
// also take a focus ring without composing. Order is call order: the
// ring goes last so it wins any color a prior hook set.
func amendAll(fns ...func(EventCtx)) func(EventCtx) {
	live := fns[:0]
	for _, fn := range fns {
		if fn != nil {
			live = append(live, fn)
		}
	}
	switch len(live) {
	case 0:
		return nil
	case 1:
		return live[0]
	}
	hooks := make([]func(EventCtx), len(live))
	copy(hooks, live)
	return func(ctx EventCtx) {
		for _, fn := range hooks {
			fn(ctx)
		}
	}
}

// focusRingAmend returns an AmendLayout hook that applies a focus
// appearance to its own shape.
//
// Unset colors are skipped, so a widget can take a border ring without
// also restating a fill. A disabled shape never shows focus — it cannot
// hold it in the first place, and the dimmed fill reads as inert, so a
// ring there would contradict the rest of the control.
//
// Keying is via idKey(), the effective ID, so a widget dropped inside an
// ID-bearing container still matches the focus the window recorded.
func focusRingAmend(colorFill, colorBorder Color) func(EventCtx) {
	// Captured at generation, which is the only correct time to read a
	// theme: the bare guiTheme honours a surrounding Themed scope, while
	// w.Theme() at amend time would ignore it.
	return focusRingAmendRing(colorFill, colorBorder, guiTheme.focusRing)
}

// focusRingAmendRing is focusRingAmend with the ring passed in. A nil
// ring gives the fill and border change with no glow.
func focusRingAmendRing(
	colorFill, colorBorder Color, ring *BoxShadow,
) func(EventCtx) {
	return focusAmend(colorFill, colorBorder, ring, false)
}

// textFocusRingAmend is focusRingAmend for a wrapper that may stand for a
// text field (InputDate). With textField true its cue also shows after a
// press. InputDate passes false for more than one date: the field is then a
// plain Text and takes no typing.
func textFocusRingAmend(
	textField bool, colorFill, colorBorder Color,
) func(EventCtx) {
	return focusAmend(colorFill, colorBorder, guiTheme.focusRing, textField)
}

func focusAmend(
	colorFill, colorBorder Color, ring *BoxShadow, textField bool,
) func(EventCtx) {
	if !colorFill.IsSet() && !colorBorder.IsSet() && ring == nil {
		return nil
	}
	return func(ctx EventCtx) {
		if ctx.Layout == nil || ctx.Window == nil {
			return
		}
		shape := ctx.Layout.Shape
		if shape == nil || shape.Disabled {
			return
		}
		if textField {
			if !ctx.Window.IsFocus(shape.idKey()) {
				return
			}
		} else if !ctx.Window.shapeFocusCue(shape) {
			return
		}
		if colorFill.IsSet() {
			shape.Color = colorFill
		}
		if colorBorder.IsSet() {
			shape.ColorBorder = colorBorder
		}
		applyFocusRingShadow(shape, ctx.Window, ring)
	}
}

// dropdownBlurAmend wraps a dropdown field's focus-ring amend with the
// blur dismiss: an open dropdown closes once focus is no longer on the
// field or inside it (Combobox #1150, Select #1181, InputDate #1212).
// Inside counts because InputDate's focus normally sits on a child —
// its text field, calendar button or picker — whose IDs are scoped by
// the field's. Focus leaves when the user
// presses another focusable widget, tabs away, or presses empty space
// (the window's blur-on-unclaimed-press). A press on the dropdown's
// scrollbar is consumed there, so it keeps focus on the field. A press
// on a row is consumed too: a single pick closes the dropdown itself,
// a multi-select pick leaves it open on purpose.
//
// The check is skipped for a FocusDisabled field: it never holds
// focus, so the check would close the dropdown the frame after it
// opened.
//
// A closed field gets ring back unwrapped, so the wrapper costs one
// closure allocation only on frames where the dropdown is open.
//
// Runs under the frame lock. closeFn must only write StateMap entries
// and request a layout (InvalidateLayout sets an atomic flag), so it is
// safe here; the close shows on the next frame.
func dropdownBlurAmend(
	id string, isOpen bool, ring func(EventCtx),
	closeFn func(id string, w *Window),
) func(EventCtx) {
	if !isOpen {
		return ring
	}
	return func(ctx EventCtx) {
		if ring != nil {
			ring(ctx)
		}
		if ctx.Layout == nil || ctx.Window == nil {
			return
		}
		shape := ctx.Layout.Shape
		if shape == nil || !shape.Focusable {
			return
		}
		if !targetWithin(ctx.Window.FocusID(), id) {
			closeFn(id, ctx.Window)
		}
	}
}

// applyFocusRingShadow hangs the theme's focus ring on a shape that
// currently holds focus.
//
// The ring is a zero-offset tinted shadow rather than a border: macOS
// draws focus as a soft glow *outside* the control, and a border insets
// content, which would shift a control's interior the moment it took
// focus. renderContainer emits the shadow before the fill, so the glow
// sits behind the control rather than over it.
//
// Allocating here, rather than reserving a shapeEffects at generation
// for every focusable widget, means only the one focused shape in the
// window pays. The pool hands out individually allocated objects and
// grows a slice of pointers, so a pointer taken here stays valid even
// if the pool grows again later in the frame; it is invalidated only by
// the next view-phase reset, which is also when the shape itself dies.
//
// ring is theme-owned and shared by every shape in the window — assign
// it, never write through it.
func applyFocusRingShadow(shape *Shape, w *Window, ring *BoxShadow) {
	if ring == nil {
		return
	}
	// Shapes are rebuilt from their Cfg every frame, so an unfocused
	// shape never carries a stale ring and there is nothing to clear.
	if shape.fx == nil {
		shape.fx = w.allocEffects(shapeEffects{Shadow: ring})
		return
	}
	// A widget that already paints its own shadow keeps it: the ring is
	// focus indication, not elevation, and a popover that owns both
	// would otherwise lose the elevation it was given.
	if shape.fx.Shadow == nil {
		shape.fx.Shadow = ring
	}
}
