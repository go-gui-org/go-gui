package gui

import "time"

// ButtonVariant picks a button's hierarchy position (visual-refresh
// §6). The zero value is today's button, so existing call sites are
// unaffected in structure.
//
// exportaudit:keep — phase-6 variant surface; consumers land with the
// next release (docs/specs/visual-refresh.md).
type ButtonVariant uint8

const (
	// ButtonSecondary is the zero value: the theme's plain button.
	// exportaudit:keep — phase-6 variant surface (see above).
	ButtonSecondary ButtonVariant = iota
	// ButtonPrimary fills with the accent and pairs the label with
	// ColorTextOnAccent. One accent-filled primary per surface is the
	// convention (docs/style-guide.md).
	// exportaudit:keep — phase-6 variant surface (see above).
	ButtonPrimary
	// ButtonGhost has no fill and no border; hover fills only.
	// exportaudit:keep — phase-6 variant surface (see above).
	ButtonGhost
	// ButtonDanger fills with the error color and pairs the label
	// with ColorTextOnAccent.
	// exportaudit:keep — phase-6 variant surface (see above).
	ButtonDanger
)

// ButtonCfg configures a clickable button. Without an OnClick handler,
// it renders as a styled label with no mouse interaction.
//
// Buttons are focusable by default — pressing Space or Enter while
// focused triggers OnClick. Set FocusDisabled to opt out.
type ButtonCfg struct {
	// Shadow draws a drop shadow behind the button. Nil is no
	// shadow. Button passes the pointer to its container as is.
	Shadow *BoxShadow
	// Gradient fills the button with a gradient in place of
	// Color. Nil fills with Color.
	Gradient *GradientDef

	// Label, when set, builds the button's text here: Button wraps it
	// in a Text carrying the variant's label color (ColorTextOnAccent
	// on the filled variants). This is the path a variant button
	// should use — see TextButton. When empty, Content is used as-is.
	Label string

	// Icon, when set, draws an icon before the label (#1483). Content,
	// when also set, comes after the icon and the label. With no Label
	// and no Content it is an icon-only button: set A11YLabel then,
	// because a glyph from an icon font gives a screen reader no name.
	// The icon is hidden from assistive technology.
	//
	// By default the icon takes the label's size, and a glyph icon the
	// label's color too, so it follows a filled variant's on-accent
	// label color. IconCfg.Size and IconCfg.Color override those
	// defaults. An SVG icon keeps its own colors unless IconCfg.Color
	// is set (see IconCfg).
	Icon IconCfg

	// Variant picks the button's hierarchy position. Zero value
	// ButtonSecondary is today's button. Colors set on this cfg keep
	// precedence over the variant's fills, state by state.
	Variant ButtonVariant

	// OnClick fires when the button is clicked or activated via
	// keyboard (Space/Enter). Required for interactive buttons;
	// omit for bubble-text labels.
	OnClick func(EventCtx)

	// OnHover runs in each layout pass while the pointer is over
	// the button, after the button recolors itself for hover. A
	// pointer move inside the button causes a new pass, so it runs
	// again. It runs only on an enabled button with OnClick set (or
	// Loading): a bubble-text button never calls it. There is no
	// leave callback on ButtonCfg. MouseX/MouseY on its event are
	// shape-local.
	OnHover func(EventCtx)

	// Sound overrides the theme's click cue for this button.
	// SoundNone (the zero value) takes Theme.Sounds.Click, which is
	// itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #446)
	Sound SoundCue

	// SoundDisabled suppresses this button's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #446)
	SoundDisabled bool

	// AmendLayout runs after sizing. Use to reposition child
	// overlays or adjust layout post-arrange.
	AmendLayout func(EventCtx)

	ID string `gui:"auto"`
	A11YCfg
	Content    []View
	Padding    Padding
	SizeBorder Border
	Radius     Radius

	// BlurRadius blurs what is behind the button's fill, in
	// pixels (a backdrop blur, as on ContainerCfg). 0 is none. It
	// does not change Shadow.
	BlurRadius float32

	// FloatOffsetX and FloatOffsetY, with Float, FloatAnchor and
	// FloatTieOff below, have the same meaning as on ContainerCfg:
	// they take the button out of flow and tie it to an anchor
	// point.
	FloatOffsetX float32
	FloatOffsetY float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Width         float32
	Height        float32
	MinWidth      float32
	MaxWidth      float32
	MinHeight     float32
	MaxHeight     float32

	// A11YState is a bitmask of AccessState flags (Checked,
	// Expanded, Required, …) reported to assistive tech. Loading
	// adds AccessStateBusy without the app setting it.
	A11YState AccessState
	Color     Color

	// Colors sets the per-state colors. Flat(c) covers the common
	// "keep one appearance" case in a single line.
	//
	// Color above sets only the resting fill. Unlike Colors.Base, it
	// does not back Hover, Click or Focus: those use Colors.Base when
	// set, else the theme. When both are set, Color wins for the
	// resting fill.
	Colors ColorSet

	// HAlign and VAlign place the button's content inside it.
	// Unset centers on both axes; that is why they are Opt. The
	// zero of HorizontalAlign itself is HAlignStart, so a plain
	// zero would left-align every button.
	HAlign Opt[HorizontalAlign]
	VAlign Opt[VerticalAlign]

	Sizing      Sizing
	Float       bool
	FloatAnchor FloatAttach
	FloatTieOff FloatAttach
	Disabled    bool
	// Invisible drops the button: it takes no space and draws
	// nothing. It is not a hidden placeholder.
	Invisible bool
	// Loading shows that the work the button started is still running
	// (#1264). The button draws a spinner, in the label's color, in place
	// of its content. The content is still laid out, so the button keeps
	// its size; only content narrower than the spinner (one em, as in a
	// "+" label) lets the button grow to the spinner's width. OnClick does
	// not fire and the click sound does not play. Unlike Disabled, the
	// button keeps its normal colors and stays focusable, so focus does
	// not jump while the work runs. The a11y state gets AccessStateBusy.
	// The spinner animates only while Loading is true.
	Loading bool
	// HoldDuration turns the button into a hold-to-action button. The
	// user presses and holds: the button's fill sweeps from left to
	// right, and OnClick fires once, when the fill reaches the right
	// edge, HoldDuration after the press. Releasing early, moving the
	// pointer off the button, or losing focus (a Space hold) cancels:
	// OnClick does not fire and the fill drains back over about 150 ms.
	// Use it to guard a destructive action that a plain click would make
	// too easy and a confirm dialog would make too heavy.
	//
	// Zero is a plain button. A positive duration also needs OnClick; a
	// Disabled or Loading button never starts a hold. OnClick does not
	// fire on the press. Space held on a focused button drives the fill
	// the same way; Enter does nothing. An assistive technology's press
	// action fires OnClick at once: that press is deliberate and the AT
	// cannot hold. The click cue plays on completion, not on the press.
	// The fill color is the pressed color moved one lightness step, so
	// caller colors work too. Only one hold runs per window.
	HoldDuration time.Duration
	// opticalDigitLabel centres this button's label on the face's
	// figure band rather than its cap band. Digits measure shorter than
	// caps, so a digit-only label centred on the cap band lands as far
	// low as an uncorrected one sits high — the overshoot measured on
	// NumericInput (issue #346).
	//
	// Unexported and opt-in, like InputCfg.opticalDigitCenter: the
	// alphabet is a guarantee only the widget building the label can
	// make. A date picker's day cell can; an app's button holding a
	// count it also relabels cannot.
	opticalDigitLabel bool
	// selected paints the button from Colors.Selected, with hover and
	// press derived from it (#741). Unexported: selection is the model
	// of the widget that owns the button (a tab control's current tab),
	// not something an app's own button states.
	selected bool
	// noFocusRing drops the theme's focus glow and focus ring from the
	// button. Set only by InputGroup, which draws focus on its own frame (#820).
	noFocusRing bool

	// Accessibility
	A11YRole AccessRole
	// focusSkip keeps the button focusable by press and by SetFocus but
	// out of the tab order. For a composite whose other part already
	// does the button's job from the keyboard (InputDate, #1470).
	focusSkip bool
	// onKeyDown sees each key before the button's own Space and Enter
	// click. A hold button replaces it. Unexported: only MenuButton opens
	// from Down.
	onKeyDown func(EventCtx)
}

func buttonAmendLayout(ctx EventCtx) {
	// Unconditional: the correction is a property of the label, not of
	// the button's state, and the early return below covers only the
	// hover/focus colouring and the caller's own hook.
	//
	// The label band (cap height blended with x-height), not the run:
	// a button is a control whose text is a
	// label, and a strip of tabs or a toolbar row is a list at a
	// regular pitch, where measuring each run would drop a
	// descender-free label and leave its descending neighbour behind.
	// A label holding digits by construction says so and takes the
	// figure band; an icon child opts itself back onto its own ink
	// through the style's glyph role (issue #346).
	band := opticalBandLabel
	if ctx.Layout.Shape.bc != nil && ctx.Layout.Shape.bc.opticalDigits {
		band = opticalBandDigit
	}
	opticalCenterChildren(ctx, band)
	loading := ctx.Layout.Shape.bc != nil && ctx.Layout.Shape.bc.loading
	if loading {
		buttonHideLoadingContent(ctx, band)
	}

	// Filled variants recolor the labels that took the default color
	// (visual-refresh §6). The color is captured at generation — this
	// amend is a plain func with no closure — and the style's
	// defaulted-color marker says which shapes may be recolored, so an
	// explicitly colored label stays the caller's choice. Mutates the
	// per-frame shape text config, never the caller's TextCfg.
	if bc := ctx.Layout.Shape.bc; bc != nil && bc.labelColor.IsSet() {
		stampButtonLabelColor(ctx.Layout, bc.labelColor)
	}

	// A loading button has no OnClick (Button drops it) but is still an
	// interactive button: it keeps its focus and hover colors (#1264).
	if ctx.Layout.Shape.Disabled ||
		!ctx.Layout.Shape.hasEvents() ||
		(ctx.Layout.Shape.events.OnClick == nil && !loading) {
		return
	}
	// hovered stays false here: AmendLayout runs with a nil Event and
	// cannot see the pointer. buttonOnHover runs later in the same
	// frame, knows strictly more, and re-picks both channels — so the
	// appearance this pass writes is the correct one for a button the
	// pointer is not over. A held Space is the press this pass can see
	// (#658); the mouse button is the one the hover pass can.
	focused := ctx.Window.focusCue(ctx.Layout.Shape.idKey())
	// A button mid-hold reads as pressed, in the fill phase and the drain.
	holding := ctx.Window.holdsButton(ctx.Layout.Shape.idKey())
	ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
		ctx.Layout.Shape.bc.colors.pick(stateFlags{
			disabled: ctx.Layout.Shape.Disabled,
			selected: ctx.Layout.Shape.bc.selected,
			pressed: holding ||
				ctx.Window.isKeyPressed(ctx.Layout.Shape.idKey()),
			focused: focused,
		})
	if holding {
		holdPaint(ctx)
	}
	if focused {
		applyFocusRingShadow(ctx.Layout.Shape, ctx.Window,
			ctx.Layout.Shape.bc.focusRing)
	}
	if ctx.Layout.Shape.bc.OnAmend != nil {
		ctx.Layout.Shape.bc.OnAmend(EventCtx{ctx.Layout, nil, ctx.Window})
	}
	// After the caller's hook, which may recolor the label.
	if focused {
		applyButtonOutline(ctx.Layout, ctx.Window)
	}
}

// applyButtonOutline hangs a focused button's ring on its shape, in the
// color of the label as it is now.
func applyButtonOutline(l *Layout, w *Window) {
	outline := l.Shape.bc.outline
	if c, ok := buttonDrawnLabelColor(l); ok {
		outline.color = c
	}
	applyFocusOutline(l.Shape, w, outline)
}

// stampButtonLabelColor recolors a button subtree's label shapes to c.
// Only shapes whose style took the defaultTextStyle fallback — the
// defaulted-color marker — are touched; a label the caller colored
// itself is a deliberate choice and is left alone. Runs after arrange,
// when every text shape carries its resolved per-frame style.
func stampButtonLabelColor(l *Layout, c Color) {
	for i := range l.Children {
		child := &l.Children[i]
		if child.Shape == nil {
			continue
		}
		if ts := child.Shape.TC; ts != nil &&
			child.Shape.shapeType == shapeText &&
			ts.TextStyle != nil &&
			ts.TextStyle.defaultedColor {
			ts.TextStyle.Color = c
		}
		stampButtonLabelColor(child, c)
	}
}

// buttonDrawnLabelColor is the color of the first text in a button's
// subtree that shows: its label or icon. Empty text and hidden text, such
// as a loading button's content, do not count.
func buttonDrawnLabelColor(l *Layout) (Color, bool) {
	for i := range l.Children {
		child := &l.Children[i]
		if s := child.Shape; s != nil && s.shapeType == shapeText &&
			s.Opacity > 0 && s.TC != nil && s.TC.TextStyle != nil &&
			s.TC.TextStyle.Color.A > 0 && s.TC.Text != "" {
			return s.TC.TextStyle.Color, true
		}
		if c, ok := buttonDrawnLabelColor(child); ok {
			return c, true
		}
	}
	return Color{}, false
}

func buttonOnHover(ctx EventCtx) {
	// See buttonAmendLayout: a loading button has no OnClick but keeps
	// its hover color. It does not show the hand cursor, because a click
	// does nothing (#1264).
	loading := ctx.Layout.Shape.bc != nil && ctx.Layout.Shape.bc.loading
	if ctx.Layout.Shape.Disabled ||
		!ctx.Layout.Shape.hasEvents() ||
		(ctx.Layout.Shape.events.OnClick == nil && !loading) {
		return
	}
	if !loading {
		ctx.Window.setMouseCursor(CursorPointingHand)
	}
	// This pass sees everything the amend pass saw plus the pointer, so
	// it re-picks both channels outright rather than patching the fill
	// the amend pass left. Either press counts: a mouse press that began
	// on this button here, a held Space from the amend pass's half of the state.
	ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
		ctx.Layout.Shape.bc.colors.pick(stateFlags{
			disabled: ctx.Layout.Shape.Disabled,
			selected: ctx.Layout.Shape.bc.selected,
			pressed: ctx.Window.IsPressed(ctx.Layout.Shape.idKey()) ||
				ctx.Window.holdsButton(ctx.Layout.Shape.idKey()),
			focused: ctx.Window.focusCue(ctx.Layout.Shape.idKey()),
			hovered: true,
		})
	if ctx.Layout.Shape.bc.OnHover != nil {
		ctx.Layout.Shape.bc.OnHover(EventCtx{ctx.Layout, ctx.Event, ctx.Window})
		// The hook may recolor the label, after the amend pass chose
		// the ring's color.
		if ctx.Window.focusCue(ctx.Layout.Shape.idKey()) {
			applyButtonOutline(ctx.Layout, ctx.Window)
		}
	}
}

// TextButton is the thin form of Button for the common case: one
// label on a clickable button. It sets no padding, so the button takes
// the theme's button inset (Theme.PaddingButton) and shares a row
// height with an Input (issue #850). A caller that wants a custom
// inset uses Button directly. The button takes a generated ID; a caller
// that names the button (SetFocus, FindByID, tests) uses Button with an
// explicit ID.
func TextButton(label string, onClick func(EventCtx)) View {
	return Button(ButtonCfg{
		OnClick: onClick,
		Content: []View{
			Text(TextCfg{Text: label}),
		},
	})
}

// TextButtonVariant is TextButton with a variant (visual-refresh §6).
// It takes the Label path, so the button builds the text and applies
// the variant's label color itself — the one way a filled variant's
// label can be recolored (see ButtonCfg.Label). The button takes a
// generated ID; a caller that names the button uses Button with an
// explicit ID.
func TextButtonVariant(label string, v ButtonVariant, onClick func(EventCtx)) View {
	return Button(ButtonCfg{
		Variant: v,
		Label:   label,
		OnClick: onClick,
	})
}

// Button creates a clickable button. Delegates to Row with
// package-level amend_layout for focus coloring and on_hover
// for cursor/color state changes. Colors are stored in a pooled
// shapeButtonColors to avoid per-frame closure allocations.
func Button(cfg ButtonCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	// A hold button needs an ID even when it is not focusable: the hold
	// state is keyed by it, and an empty ID reads as "no hold". The test
	// is the config alone, never Loading or Disabled: those flip while a
	// hold runs, and a flip must not move this button's generated ID to
	// the next anonymous button in the scope.
	holdNeedsID := cfg.HoldDuration > 0
	if cfg.ID == "" && (!cfg.FocusDisabled || holdNeedsID) {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("button")
			return Button(autoCfg)
		})
	}
	if cfg.Invisible {
		return invisibleContainerView()
	}

	// Variant fills (visual-refresh §6). Secondary is the zero value
	// and keeps the mirror; the rest read the installed theme at
	// generation time, like every other theme-derived style. The
	// ThemeMaker derives the variant geometry from the base button
	// style, so padding, border and radius still resolve from one
	// source.
	d := &defaultButtonStyle
	labelColor := Color{}
	switch cfg.Variant {
	case ButtonPrimary:
		d = &guiTheme.buttonStylePrimary
		labelColor = guiTheme.ColorTextOnAccent
	case ButtonGhost:
		d = &guiTheme.buttonStyleGhost
	case ButtonDanger:
		d = &guiTheme.buttonStyleDanger
		labelColor = guiTheme.ColorTextOnAccent
	}

	// A selected button paints Colors.Selected, not the variant's fill,
	// so the variant's on-accent label color would sit on the wrong
	// background. The label keeps the default color instead. Only a
	// selected ToggleButton can meet a filled variant; the in-package
	// owners of selected (tabs, menus) use the secondary variant.
	if cfg.selected {
		labelColor = Color{}
	}

	applyButtonDefaults(&cfg, d)

	sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)
	radius := cfg.Radius.Or(d.Radius)
	hAlign := cfg.HAlign.Get(HAlignCenter)
	vAlign := cfg.VAlign.Get(VAlignMiddle)

	onClick := cfg.OnClick

	// Resolved here, not at dispatch: the cue is a generation-time
	// decision, so it rides the shape as a value rather than a closure.
	soundCue := resolveSoundCue(
		guiTheme.Sounds.Click, cfg.Sound, cfg.SoundDisabled)

	// A loading button refuses the click by having no handler, not by a
	// guard in a wrapper closure: that would allocate per button per
	// frame. The amend and hover passes are told through bc.loading, so
	// they keep painting focus and hover although OnClick is nil (#1264).
	a11yState := cfg.A11YState
	if cfg.Loading {
		onClick = nil
		soundCue = SoundNone
		a11yState |= AccessStateBusy
	}

	// A hold button swaps the caller's OnClick for the press handler and
	// keeps the original on the shape's button state, where the hold
	// calls it on completion. Space is claimed by OnKeyDown so the
	// default Space-to-click path (which would fire on key up) is off.
	// Enter is off too: a hold guard that Enter bypasses guards nothing.
	// The cue moves to completion (holdSound), so the press is silent.
	hold := cfg.HoldDuration > 0 && cfg.OnClick != nil &&
		!cfg.Loading && !cfg.Disabled
	onKeyDown := cfg.onKeyDown
	var onKeyUp func(EventCtx)
	holdSound := SoundNone
	if hold {
		onClick = buttonHoldPress
		onKeyDown = buttonHoldKeyDown
		onKeyUp = buttonHoldKeyUp
		holdSound = soundCue
		soundCue = SoundNone
	}

	a11yRole := cfg.A11YRole
	if a11yRole == AccessRoleNone {
		a11yRole = AccessRoleButton
	}

	// The Label path builds the button's text here, so the variant's
	// label color can be applied directly (the caller's own Text
	// children cannot be recolored — see TextStyle.defaultedColor).
	content := buttonLabelContent(cfg, labelColor)
	if cfg.Loading {
		content = buttonLoadingContent(content, labelColor, hAlign, vAlign)
	}

	restFill, _ := cfg.Colors.pick(stateFlags{
		disabled: cfg.Disabled,
		selected: cfg.selected,
	})
	cv := Row(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		FocusSkip: cfg.focusSkip,
		A11YRole:  a11yRole,
		A11YState: a11yState,
		A11YCfg:   cfg.A11YCfg,
		// The resting fill. Disabled is picked here too, but the
		// disabled fill that sticks is layoutDisables' job, because a
		// disabled ancestor is only known there (colorDisabled below).
		Color:         restFill,
		colorDisabled: cfg.Colors.Disabled,
		ColorBorder:   cfg.Colors.Border,
		SizeBorder:    BorderPx(sizeBorder),
		BlurRadius:    cfg.BlurRadius,
		Shadow:        cfg.Shadow,
		Gradient:      cfg.Gradient,
		Padding:       cfg.Padding,
		Radius:        RadiusPx(radius),
		Width:         cfg.Width,
		Height:        cfg.Height,
		MinWidth:      cfg.MinWidth,
		MaxWidth:      cfg.MaxWidth,
		MinHeight:     cfg.MinHeight,
		MaxHeight:     cfg.MaxHeight,
		Sizing:        cfg.Sizing,
		Disabled:      cfg.Disabled,
		HAlign:        hAlign,
		VAlign:        vAlign,
		Float:         cfg.Float,
		FloatAnchor:   cfg.FloatAnchor,
		FloatTieOff:   cfg.FloatTieOff,
		FloatOffsetX:  cfg.FloatOffsetX,
		FloatOffsetY:  cfg.FloatOffsetY,
		OnClick:       onClick,
		OnKeyDown:     onKeyDown,
		OnKeyUp:       onKeyUp,
		Sound:         soundCue,
		ClickOnSpace:  !hold,
		ClickOnEnter:  !hold,
		// A button's label takes the optical correction (issue #346);
		// tabs, command buttons and every other widget built on Button
		// inherit it. The hook here is not the one that runs —
		// buttonAmendLayout replaces it and picks the band — it is what
		// guarantees the shape gets an events record at all, which a
		// bubble-text Button otherwise has no reason to allocate.
		//
		// Not routed through cv.userAmendLayout, because
		// that slot is reached from buttonAmendLayout, which returns
		// early for a disabled or click-less button — a disabled label
		// would then sit a pixel above the enabled one beside it. This
		// also guarantees the shape gets an events record, which a
		// bubble-text Button otherwise has no reason to allocate.
		AmendLayout: OpticalCenterText,
		Content:     content,
	}).(*containerView)

	cv.isButton = true
	cv.colors = cfg.Colors
	cv.selected = cfg.selected
	cv.noFocusRing = cfg.noFocusRing
	cv.labelColor = labelColor
	cv.userOnHover = cfg.OnHover
	cv.userAmendLayout = cfg.AmendLayout
	cv.opticalDigits = cfg.opticalDigitLabel
	cv.loading = cfg.Loading
	if hold {
		cv.holdDuration = cfg.HoldDuration
		cv.holdAction = cfg.OnClick
		cv.holdSound = holdSound
	}

	return cv
}

// buttonLabelContent builds a button's children: the icon, then the
// label, then the caller's Content. With no Icon and no Label it returns
// Content as is, so a plain Content button allocates nothing here.
//
// The Label path builds the text here, so the variant's label color can
// be applied directly (the caller's own Text children cannot be
// recolored — see TextStyle.defaultedColor). The icon gets the same
// color the same way: its style is explicit, so stampButtonLabelColor
// would not reach it.
func buttonLabelContent(cfg ButtonCfg, labelColor Color) []View {
	hasIcon := !cfg.Icon.isZero()
	if !hasIcon && cfg.Label == "" {
		return cfg.Content
	}
	n := len(cfg.Content)
	if hasIcon {
		n++
	}
	if cfg.Label != "" {
		n++
	}
	content := make([]View, 0, n)
	if hasIcon {
		// The label's size and color are the slot. The icon role gives
		// the family and the glyph mark (iconStyle).
		base := guiTheme.TextStyleIconMedium
		base.Size = defaultTextStyle.Size
		base.Color = defaultTextStyle.Color
		if labelColor.IsSet() {
			base.Color = labelColor
		}
		content = append(content, decorativeIcon(cfg.Icon, base))
	}
	if cfg.Label != "" {
		labelStyle := defaultTextStyle
		if labelColor.IsSet() {
			labelStyle.Color = labelColor
		}
		content = append(content,
			Text(TextCfg{Text: cfg.Label, TextStyle: labelStyle}))
	}
	return append(content, cfg.Content...)
}

// buttonLoadingContent puts a loading button's content and its spinner
// in one Stack, one layer over the other (#1264). A Stack is as large as
// its largest layer, so the button keeps the size its content gives it.
// A Row would put the spinner beside the content and widen the button,
// which is the jump Loading exists to remove. A Float would also
// overlay, but a Float is for content that must leave its container.
//
// Layer 0 holds the content in a Row with the button's own alignment,
// so the content is arranged as it is without Loading.
// buttonAmendLayout hides that layer (buttonHideLoadingContent). Layer
// 1 is the spinner: one em square, in the label's color.
func buttonLoadingContent(content []View, labelColor Color,
	hAlign HorizontalAlign, vAlign VerticalAlign) []View {
	color := labelColor
	if !color.IsSet() {
		color = guiTheme.TextStyleDef.Color
	}
	size := guiTheme.TextStyleDef.Size
	return []View{Stack(ContainerCfg{
		Padding: NoPadding,
		// Scaffolding, not a box: a theme border would add an inset
		// and grow the button.
		SizeBorder: NoBorder,
		HAlign:     HAlignCenter,
		VAlign:     VAlignMiddle,
		Content: []View{
			Row(ContainerCfg{
				Padding:    NoPadding,
				SizeBorder: NoBorder,
				HAlign:     hAlign,
				VAlign:     vAlign,
				Content:    content,
			}),
			SvgSpinner(SvgSpinnerCfg{
				Kind:   SvgSpinner90Ring,
				Width:  size,
				Height: size,
				Color:  color,
			}),
		},
	})}
}

// buttonHideLoadingContent hides layer 0 of a loading button's Stack
// (see buttonLoadingContent): every shape in it is drawn at opacity 0.
// The shapes stay in the tree, so they keep their size, and the label
// text still names the button for assistive tech. The label is one
// level below the button here, out of reach of the button's own
// optical correction, so the correction runs on the layer too: without
// it the label would move by the correction when Loading ends.
//
// The spinner (layer 1) loses its a11y role. Svg gives every shape
// AccessRoleImage, and an unnamed image inside the button is read out
// as "image"; AccessStateBusy on the button already says what the
// spinner shows.
func buttonHideLoadingContent(ctx EventCtx, band opticalBand) {
	l := ctx.Layout
	// Children[0] is the Stack and it always has both layers; the guard
	// covers a caller AmendLayout or a later change that reshapes it.
	if len(l.Children) == 0 || len(l.Children[0].Children) < 2 {
		return
	}
	layer := &l.Children[0].Children[0]
	opticalCenterChildren(EventCtx{layer, nil, ctx.Window}, band)
	hideLayoutSubtree(layer)
	if spinner := l.Children[0].Children[1].Shape; spinner != nil {
		spinner.A11YRole = AccessRoleNone
	}
}

// hideLayoutSubtree sets opacity 0 on l and every shape below it.
// Each shape is set to 0, which stays 0 under the cascade
// (layoutCascadeOpacity). Shapes are rebuilt each frame, so nothing needs to
// restore the opacity.
func hideLayoutSubtree(l *Layout) {
	if l.Shape != nil {
		l.Shape.Opacity = 0
	}
	for i := range l.Children {
		hideLayoutSubtree(&l.Children[i])
	}
}

// commandButtonIDScope namespaces auto-filled CommandButton IDs.
// Menu items are keyed by raw command ID (see MenuItemCfg.CommandID),
// and menu item shapes carry that ID; without the scope a menubar and
// a CommandButton for the same command would produce two shapes with
// the same ID in one window, making focus ambiguous.
const commandButtonIDScope = "cmdbtn"

// CommandButton creates a button wired to a registered
// command. Construction is deferred to layout time via ViewFunc
// so the caller does not need to pass *Window. Auto-fills label
// from Command.Label when Content is nil. Auto-fills ID from
// cmdID. Auto-disables via CanExecute. Wires OnClick to
// Command.Execute.
//
// The auto-filled ID is commandButtonIDScope scoped to cmdID. Set cfg.ID
// explicitly when placing two buttons for the same command in one
// window, otherwise both get the same focus ID.
func CommandButton(cmdID string, cfg ButtonCfg) View {
	return ViewFunc(func(w *Window) View {
		cmd, ok := w.CommandByID(cmdID)
		if !ok {
			return Text(TextCfg{
				Text:      "unknown command: " + cmdID, // ergonomics-audit:not-an-id
				TextStyle: TextStyle{Color: Red},
			})
		}

		// Focus traversal is keyed by ID (see isFocusedTarget), so
		// Focusable: true is a silent no-op without one.
		if cfg.ID == "" {
			cfg.ID = ScopeID(commandButtonIDScope, cmdID)
		}

		// Auto-fill content from command label.
		if cfg.Content == nil && cmd.Label != "" {
			label := cmd.Label
			hint := cmd.Shortcut.String()
			if hint != "" {
				label += "  " + hint
			}
			cfg.Content = []View{
				Text(TextCfg{Text: label}),
			}
		}

		// Wire OnClick to command execute.
		if cfg.OnClick == nil {
			cmdExec := cmd.Execute
			cID := cmdID
			cfg.OnClick = func(ctx EventCtx) {
				if ctx.Window.commandCanExecute(cID) && cmdExec != nil {
					cmdExec(ctx.Event, ctx.Window)
					ctx.Consume()
				}
			}
		}

		// Auto-disable via CanExecute.
		if cmd.CanExecute != nil && !cmd.CanExecute(w) {
			cfg.Disabled = true
		}

		return Button(cfg)
	})
}

// applyButtonDefaults resolves the cfg's colors against the variant
// style: the caller's own Colors keep precedence per state, and every
// state the caller left unset takes the variant's value (visual-refresh
// §6). d is the style the variant resolved to — the mirror for the
// zero-value secondary, a Theme style otherwise.
func applyButtonDefaults(cfg *ButtonCfg, d *buttonStyle) {
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
}
