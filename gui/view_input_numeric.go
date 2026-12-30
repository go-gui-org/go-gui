package gui

import (
	"math"
	"strconv"
)

// NumericInputCfg configures a locale-aware numeric input with
// optional step controls.
type NumericInputCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// TextStyle styles the value text. Zero takes defaultTextStyle.
	TextStyle TextStyle
	// PlaceholderStyle styles Placeholder. Zero
	// takes the font, size and spacing of TextStyle. Your own text color
	// keeps its hue at the theme's placeholder alpha; the theme's text
	// color, or none, takes the theme's placeholder color.
	PlaceholderStyle TextStyle

	// Callbacks

	// OnTextChanged runs on each accepted edit with the raw text, as
	// typed. A keystroke that cannot be part of a number (a letter, a
	// decimal separator when Decimals is 0) is refused before it, so
	// the text is a number or a number in progress ("-", "1.").
	OnTextChanged func(string, EventCtx)
	// OnValueCommit runs when the value is committed: on Enter or
	// focus loss, and on every step (button, arrow key, wheel). It
	// gets the value and the text formatted for it. The value is
	// clamped to Min and Max and rounded to Decimals. Empty text
	// commits an unset value and "". Text that does not parse
	// commits Value instead, or unset when Value is unset. Store
	// both, and pass the text back in Text. Never runs on a ReadOnly
	// field.
	OnValueCommit func(Opt[float64], string, EventCtx)

	ID string `gui:"auto"`
	// Text is the text the field shows. The field is controlled: it
	// shows Text, not Value, so the app stores the text from
	// OnTextChanged and OnValueCommit and passes it back.
	Text string
	// Placeholder shows when Text is empty. With StepCfg.ShowButtons
	// it also names the control for assistive tech when A11YLabel
	// and Label are empty.
	Placeholder string

	// Accessibility
	A11YCfg
	// CurrencyCfg sets the symbol and its side for NumericCurrency.
	// The zero value is "$" as a prefix. It does not follow the
	// locale.
	CurrencyCfg NumericCurrencyModeCfg
	// PercentCfg sets the symbol and its side for NumericPercent. The
	// zero value is "%" as a suffix.
	PercentCfg NumericPercentModeCfg
	// Number sets the field's separators, digit grouping and signs. Unset
	// takes the app's locale (CurrentLocale().Number). A symbol left out
	// of a Number that is partly set is the en-US one.
	//
	// Text is written in this format. An app that puts a number into the
	// field writes it with Locale.FormatNumber. When the format changes
	// while the field is in the window, such as by SetLocale, the field
	// shows Text converted until the app gives it a new one.
	Number NumberFormat
	// StepCfg sets stepping: the step size (zero is 1), Shift and Alt
	// multipliers, wheel and arrow-key stepping, and the step
	// buttons (ShowButtons). Arrow keys step by default.
	StepCfg NumericStepCfg
	// Value is the app's last committed value. It is not what the
	// field shows (see Text). A step starts from Value when it is
	// set, else from Text, else from Min, else from 0. A commit uses
	// Value when Text does not parse. NaN and ±Inf count as unset.
	Value Opt[float64]
	// Min and Max bound the value on commit and on a step. Unset,
	// NaN or ±Inf is unbounded. Min greater than Max panics when
	// the field is built. A step that cannot move because the value
	// sits at a bound plays Theme.Sounds.Error.
	Min Opt[float64]
	Max Opt[float64]

	// Decimals is the number of digits after the decimal separator.
	// A commit rounds the value to it and writes exactly that many.
	// Zero (or less) makes a whole-number field: the decimal
	// separator is refused while typing, and touch platforms show a
	// digit pad without one.
	Decimals int

	// Appearance
	Padding    Padding
	Radius     Radius
	SizeBorder Border
	// Shadow draws a box shadow around the field. Nil draws none. The
	// pointer is passed as is, and the focus glow is drawn over it.
	// exportaudit:keep — caller-facing config (issue #1748)
	Shadow *BoxShadow
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Width         float32
	Height        float32
	MinWidth      float32
	MaxWidth      float32
	MinHeight     float32
	MaxHeight     float32

	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet

	// Sizing
	Sizing Sizing
	// Mode picks plain numbers (NumericNumber, the zero value),
	// currency or percent. In NumericPercent the value is a
	// fraction and the text is a percent: Value 0.25 shows as "25%",
	// and typing "25" commits 0.25.
	Mode NumericInputMode

	// ReadOnly blocks value edits while the field stays focusable and
	// selectable, mirroring InputCfg.ReadOnly. Typing is blocked on the
	// inner Input and the step buttons are gated so they cannot mutate
	// the value. Distinct from Disabled, which removes interaction
	// entirely.
	ReadOnly bool

	// SoundDisabled suppresses the field's sound regardless of the
	// theme. There is no Sound field to pair with it: the step
	// buttons already sound through the ordinary click path, so the
	// only cue this control raises on its own is Theme.Sounds.Error
	// for a step refused because the value already sits at Min or
	// Max (issue #468).
	// exportaudit:keep — caller-facing config (issue #468)
	SoundDisabled bool

	Disabled bool
	// Invisible drops the field and its Label: it takes no space
	// and draws nothing.
	Invisible bool
}

type numericInputView struct {
	cfg NumericInputCfg
}

// NumericInput creates a locale-aware numeric input.
func NumericInput(cfg NumericInputCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("numericinput")
			return NumericInput(autoCfg)
		})
	}
	// Invisible maps to the singleton before the label wraps:
	// labelledField does not read Invisible, so a hidden field would
	// still draw its label above an empty slot (#1549).
	// The check sits after the auto-ID branch on purpose: a hidden
	// field with no ID must still take its count, or hiding it would
	// renumber every later field of its kind and move their state.
	if cfg.Invisible {
		if cfg.ID == "" {
			// FocusDisabled with no ID: a shown field takes a
			// "numerictext" count in numericTextInFormat, at generation
			// time. Take it here too, or the next ID-less field would get
			// this field's text-format record and show its own text
			// unconverted after a locale switch.
			return numericHiddenNoID
		}
		return invisibleContainerView()
	}
	applyNumericInputDefaults(&cfg)
	requireNumericBounds("NumericInput", cfg.Min, cfg.Max)
	return &numericInputView{cfg: cfg}
}

// numericHiddenNoID is a hidden ID-less NumericInput. It is a package value, so
// the hidden path allocates no closure per frame.
var numericHiddenNoID View = ViewFunc(func(vw *Window) View {
	vw.autoLeaf("numerictext")
	return invisibleContainerView()
})

// requireNumericBounds panics when Min and Max are both set and
// inverted. numericClamp would silently swap them, hiding a config
// error behind a field that clamps the wrong way; fail at
// construction instead, the way RequireID does. A NaN bound counts
// as unset on either side.
func requireNumericBounds(
	widget string, minVal, maxVal Opt[float64],
) {
	lo, loOK := minVal.Value()
	hi, hiOK := maxVal.Value()
	if !loOK || !hiOK || math.IsNaN(lo) || math.IsNaN(hi) {
		return
	}
	if lo > hi {
		panic("gui: " + widget + " Min " +
			strconv.FormatFloat(lo, 'f', -1, 64) + " > Max " +
			strconv.FormatFloat(hi, 'f', -1, 64))
	}
}

func (v *numericInputView) GenerateLayout(w *Window) Layout {
	cfg := v.cfg

	// Resolve once, here: every inner ID below is composed from
	// cfgID, and only generation time knows the scope the control
	// sits in. Composing from the leaf would stamp an absolute
	// identity ("age:field") that collides across scopes; the
	// datagrid spells child IDs from its resolved ID for the same
	// reason (#519). Handlers close over the resolved key, which
	// stays valid while the ancestors above it do (see EffID).
	cfgID := w.EffID(cfg.ID)

	// A numeric input is an Input with steppers, so it takes its border
	// and radius from the theme's input style rather than a private copy
	// that no theme could reach (issue #300).
	dn := &defaultInputStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)
	locale := numericFormatOf(&cfg)
	numericTextInFormat(w, cfgID, &cfg, locale)
	stepCfg := numericStepCfgNormalize(cfg.StepCfg)

	if !stepCfg.ShowButtons {
		cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
		field := numericInputField(cfg, cfgID, locale, stepCfg, false)
		return generateViewLayout(
			labelledField(cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing, field),
			w)
	}
	field := numericInputField(cfg, cfgID, locale, stepCfg, stepCfg.ShowButtons)

	colors := cfg.Colors
	// The wrapper is structural, not a tab stop: the inner field
	// owns typing and arrow stepping, so a click parks the caret
	// there instead of on the frame.
	fieldID := ""
	if cfgID != "" {
		fieldID = ScopeID(cfgID, "field")
	}
	// The click handler reads this local, not cfg: capturing cfg would
	// move the whole NumericInputCfg to the heap each frame.
	focusDisabled := cfg.FocusDisabled

	content := []View{
		field,
		numericInputStepButtons(cfg, cfgID, locale, stepCfg),
	}

	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	control := Row(ContainerCfg{
		ID:        cfg.ID,
		Focusable: false,
		A11YRole:  AccessRoleTextField,
		A11YState: a11yReadOnlyState(cfg.ReadOnly),
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Placeholder),
			A11YDescription: cfg.A11YDescription,
		},
		Width:       cfg.Width,
		Height:      cfg.Height,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		MinHeight:   cfg.MinHeight,
		MaxHeight:   cfg.MaxHeight,
		Sizing:      cfg.Sizing,
		Clip:        true,
		Color:       colors.Base,
		ColorBorder: colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Shadow:      cfg.Shadow,
		Padding:     NoPadding,
		Invisible:   cfg.Invisible,
		Disabled:    cfg.Disabled,
		VAlign:      VAlignMiddle,
		Spacing:     NoSpacing,
		OnClick: func(ctx EventCtx) {
			if !focusDisabled && fieldID != "" {
				ctx.Window.SetFocus(fieldID)
			}
		},
		OnHover: func(ctx EventCtx) {
			if ctx.Window.IsFocus(fieldID) {
				ctx.Window.setMouseCursor(CursorIBeam)
			}
			// Focus keeps the cursor but the fill still follows the
			// pointer (#690): a focused wrapper under the pointer shows
			// hover, and the inner field's focus border says "focused".
			ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
				colors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed:  ctx.Window.isMousePressed(ctx.Layout.Shape.idKey()),
					focused:  ctx.Window.IsFocus(fieldID) || inputMenuHolds(ctx.Window, fieldID),
					hovered:  true,
				})
		},
		AmendLayout: numericControlAmend(colors, fieldID),
		Content:     content,
	})
	return generateViewLayout(
		labelledField(cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing, control),
		w)
}

// numericControlAmend lights the outer frame while the inner field
// holds focus. The wrapper is not itself focusable, so the border
// follows the field's focus rather than its own. Only the border:
// the focused inner field already hangs the theme's ring glow on
// itself, and a second glow on the frame would double it.
func numericControlAmend(
	colors ColorSet, fieldID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		if ctx.Layout == nil || ctx.Window == nil {
			return
		}
		shape := ctx.Layout.Shape
		if shape == nil || shape.Disabled {
			return
		}
		// The frame follows the field's focus rather than its own; the
		// wrapper is not focusable. Amend sees no pointer, so hovered
		// stays false and the hover pass re-picks with pointer state.
		shape.Color, shape.ColorBorder = colors.pick(stateFlags{
			focused: fieldID != "" && (ctx.Window.IsFocus(fieldID) ||
				inputMenuHolds(ctx.Window, fieldID)),
		})
	}
}

func numericInputField(
	cfg NumericInputCfg, ownerID string, locale NumberFormat,
	stepCfg NumericStepCfg, fillParent bool,
) View {
	sizing := cfg.Sizing
	var width, height, minWidth, maxWidth, minHeight, maxHeight float32
	if fillParent {
		sizing = FillFill
	} else {
		width = cfg.Width
		height = cfg.Height
		minWidth = cfg.MinWidth
		maxWidth = cfg.MaxWidth
		minHeight = cfg.MinHeight
		maxHeight = cfg.MaxHeight
	}
	inputID := cfg.ID
	if fillParent && len(ownerID) > 0 {
		// Composed from the resolved owner, not the leaf: a leaf
		// composite is absolute and would collide across scopes.
		// Empty stays empty — an ID-less control is inert, and a
		// global "field" would collide louder, not safer.
		inputID = ScopeID(ownerID, "field")
	}
	// Colors carries the whole appearance; cfg.Color is already folded
	// into Colors.Base by applyNumericInputDefaults, so there is no
	// second spelling to pass along.
	// Under fillParent the border and radius stay unset (the zero
	// values), so the inner Input takes its theme defaults.
	colors := Flat(ColorTransparent)
	var sizeBorder Border
	var radius Radius
	// Under fillParent the outer frame draws the shadow.
	var shadow *BoxShadow
	if !fillParent {
		colors = cfg.Colors
		sizeBorder = cfg.SizeBorder
		radius = cfg.Radius
		shadow = cfg.Shadow
	}

	modeCfg := numericModeCfgFromInput(cfg)

	return Input(InputCfg{
		ID: inputID,
		// NumericInput focus is default-on; propagate FocusDisabled
		// intent to the inner Input.
		FocusDisabled:   cfg.FocusDisabled,
		ReadOnly:        cfg.ReadOnly,
		Text:            cfg.Text,
		Placeholder:     cfg.Placeholder,
		A11YCfg:         cfg.A11YCfg,
		Sizing:          sizing,
		Width:           width,
		Height:          height,
		MinWidth:        minWidth,
		MaxWidth:        maxWidth,
		NoMinWidthFloor: true,
		MinHeight:       minHeight,
		MaxHeight:       maxHeight,
		Padding:         cfg.Padding,
		Radius:          radius,
		SizeBorder:      sizeBorder,
		Shadow:          shadow,
		// The pre-commit transform admits digits, the locale's group and
		// decimal separators and a sign, so the reserved descent is
		// provably empty and the value can be centred on its ink rather
		// than on its line box (issue #346).
		opticalDigitCenter: true,
		Keyboard:           numericKeyboard(cfg.Decimals), // digit pad, + separator with decimals
		Colors:             colors,
		TextStyle:          cfg.TextStyle,
		PlaceholderStyle:   cfg.PlaceholderStyle,
		Disabled:           cfg.Disabled,
		Invisible:          cfg.Invisible,
		OnTextChanged:      cfg.OnTextChanged,
		// &cfg: the closures in this function already hold cfg on the
		// heap, so the two handlers share that copy instead of each
		// moving one of their own there.
		OnKeyDown:     numericInputOnKeyDown(&cfg, locale, stepCfg),
		onMouseScroll: numericInputOnWheel(&cfg, locale, stepCfg),
		PreTextChange: func(current, proposed string) (string, bool) {
			return numericInputPreCommitTransformMode(
				current, proposed, cfg.Decimals, locale, modeCfg)
		},
		PostCommitNormalize: func(text string, _ InputCommitReason) string {
			_, committed := numericInputCommitResultMode(
				text, cfg.Value, cfg.Min, cfg.Max,
				cfg.Decimals, locale, modeCfg)
			return committed
		},
		OnTextCommit: func(text string, _ InputCommitReason, ctx EventCtx) {
			// A read-only inner Input still fires OnTextCommit on Enter
			// (with text unchanged); do not surface it as a value commit.
			if cfg.ReadOnly {
				return
			}
			value, committed := numericInputCommitResultMode(
				text, cfg.Value, cfg.Min, cfg.Max,
				cfg.Decimals, locale, modeCfg)
			if cfg.OnValueCommit != nil {
				cfg.OnValueCommit(value, committed, ctx)
			}
		},
	})
}

func numericInputStepButtons(
	cfg NumericInputCfg, ownerID string,
	locale NumberFormat, stepCfg NumericStepCfg,
) View {
	// The step triangle sits below the field text by a fixed 4pt, not by
	// a rung: the field text is caller-supplied and lands anywhere, so
	// there is no rung to step from. At the default 16 the drop spans
	// two rungs (16 -> 14 -> 12). This is the §2 step issue #335 left
	// open — a named handle would have to be a "one rung down from an
	// arbitrary size" operation the ladder does not offer, so the
	// arithmetic stays marked and visible to the gate rather than
	// disguised (issue #335 §2).
	//
	// Bounds are both named rungs of the installed theme: never below
	// N6 (tiny), the smallest a triangle stays legible at, and never
	// above the text it decorates — a theme with a large SizeTextTiny
	// can otherwise floor the triangle bigger than the field.
	triangleSize := f32Min(
		f32Max(cfg.TextStyle.Size-4, guiTheme.TextStyleCaptionSmall.Size), // ergonomics-audit:visual
		cfg.TextStyle.Size,
	)
	// A triangle is a glyph, not a label: it keeps its own ink
	// rather than taking the face's cap band (issue #346).
	triangleStyle := glyphStyle(TextStyle{
		Color:  cfg.TextStyle.Color,
		Size:   triangleSize,
		Family: cfg.TextStyle.Family,
	})
	baseColor := cfg.Colors.Base

	stepUpID := ""
	if len(ownerID) > 0 {
		stepUpID = ScopeID(ownerID, "step_up")
	}
	stepDownID := ""
	if len(ownerID) > 0 {
		stepDownID = ScopeID(ownerID, "step_down")
	}

	// Read-only fields disable the steppers so they cannot mutate the
	// value (numericInputApplyStep is the load-bearing gate; this is the
	// affordance).
	stepDisabled := cfg.Disabled || cfg.ReadOnly

	return Column(ContainerCfg{
		Spacing:   NoSpacing,
		Sizing:    FitFill,
		Disabled:  stepDisabled,
		Invisible: cfg.Invisible,
		Padding:   NewPadding(0, PadSmall, 0, 0),
		Content: []View{
			Button(ButtonCfg{
				ID:       stepUpID,
				A11YCfg:  A11YCfg{A11YLabel: CurrentLocale().StrIncrease},
				Disabled: stepDisabled,
				Sizing:   FillFill,
				Padding:  NoPadding,
				Color:    baseColor,
				// An ID-less control that reaches here is
				// FocusDisabled (the factory gives any other
				// one a generated leaf), so the buttons inherit
				// it rather than join focus with empty IDs.
				FocusDisabled: cfg.FocusDisabled,
				Colors:        ColorSet{Hover: cfg.Colors.Hover, Click: cfg.Colors.Click, Focus: cfg.Colors.Hover, Border: ColorTransparent},
				SizeBorder:    NoBorder,
				Radius:        NoRadius,
				OnClick: func(ctx EventCtx) {
					numericInputApplyStep(
						ctx.Layout, cfg, locale, stepCfg,
						1.0, ctx.Event, ctx.Window)
					ctx.Consume()
				},
				Content: []View{
					Text(TextCfg{
						Text:      "\u25B2",
						TextStyle: triangleStyle,
					}),
				},
			}),
			Button(ButtonCfg{
				ID:            stepDownID,
				A11YCfg:       A11YCfg{A11YLabel: CurrentLocale().StrDecrease},
				Disabled:      stepDisabled,
				Sizing:        FillFill,
				Padding:       NoPadding,
				Color:         baseColor,
				FocusDisabled: cfg.FocusDisabled,
				Colors:        ColorSet{Hover: cfg.Colors.Hover, Click: cfg.Colors.Click, Focus: cfg.Colors.Hover, Border: ColorTransparent},
				SizeBorder:    NoBorder,
				Radius:        NoRadius,
				OnClick: func(ctx EventCtx) {
					numericInputApplyStep(
						ctx.Layout, cfg, locale, stepCfg,
						-1.0, ctx.Event, ctx.Window)
					ctx.Consume()
				},
				Content: []View{
					Text(TextCfg{
						Text:      "\u25BC",
						TextStyle: triangleStyle,
					}),
				},
			}),
		},
	})
}

// numericInputOnKeyDown returns the Up/Down stepping handler, or nil
// when the caller opted out. Stepping is default-on because arrow keys
// are the spinbox convention (issue #503); before this the field
// carried a Keyboard flag that nothing read.
func numericInputOnKeyDown(
	cfg *NumericInputCfg, locale NumberFormat, stepCfg NumericStepCfg,
) func(EventCtx) {
	if stepCfg.KeyboardDisabled {
		return nil
	}
	return func(ctx EventCtx) {
		if ctx.Event == nil {
			return
		}
		var dir float64
		switch ctx.Event.KeyCode {
		case KeyUp:
			dir = 1
		case KeyDown:
			dir = -1
		default:
			return
		}
		// A read-only field declines the key rather than swallowing it,
		// so an enclosing list still moves its selection. Consume only
		// on the paths that actually step.
		if cfg.ReadOnly {
			return
		}
		numericInputApplyStep(ctx.Layout, *cfg, locale, stepCfg,
			dir, ctx.Event, ctx.Window)
		ctx.Consume()
	}
}

// numericInputOnWheel returns the wheel stepping handler, or nil unless
// the caller opted in. Opt-in by design: a field that eats the wheel
// stops the form under the pointer from scrolling.
func numericInputOnWheel(
	cfg *NumericInputCfg, locale NumberFormat, stepCfg NumericStepCfg,
) func(EventCtx) {
	if !stepCfg.MouseWheel || cfg.ReadOnly {
		return nil
	}
	return func(ctx EventCtx) {
		if ctx.Event == nil {
			return
		}
		// ScrollY carries lines for a wheel and points for a trackpad
		// (see the Event doc), so only the sign is portable here: one
		// step per event, with Shift/Alt applying their multipliers
		// through numericInputStepResultClamped.
		var dir float64
		switch {
		case ctx.Event.ScrollY > 0:
			dir = 1
		case ctx.Event.ScrollY < 0:
			dir = -1
		default:
			return
		}
		numericInputApplyStep(ctx.Layout, *cfg, locale, stepCfg,
			dir, ctx.Event, ctx.Window)
		ctx.Consume()
	}
}

func numericInputApplyStep(
	layout *Layout,
	cfg NumericInputCfg,
	locale NumberFormat,
	stepCfg NumericStepCfg,
	dir float64,
	e *Event,
	w *Window,
) {
	// Choke point for every step mutation. Read-only fields must not
	// change value, so gate here by construction — even if a disabled
	// step button's OnClick were somehow reached.
	if cfg.ReadOnly {
		return
	}
	modeCfg := numericModeCfgFromInput(cfg)
	modifiers := ModNone
	if e != nil {
		modifiers = e.Modifiers
	}
	value, committed, clamped := numericInputStepResultClamped(
		cfg.Text, cfg.Value, cfg.Min, cfg.Max,
		cfg.Decimals, stepCfg, locale, dir,
		modifiers, modeCfg)
	if clamped {
		// The step was understood but the value could not move: it
		// already sat at Min or Max. The button's own click cue, if
		// the theme sets one, still fires through dispatch; this
		// adds the refusal on top (issue #468).
		playSoundCue(
			resolveSoundCue(guiTheme.Sounds.Error, SoundNone,
				cfg.SoundDisabled), w)
	}
	if cfg.OnValueCommit != nil {
		cfg.OnValueCommit(value, committed, EventCtx{layout, nil, w})
	}
}

func numericModeCfgFromInput(cfg NumericInputCfg) numericModeCfg {
	switch cfg.Mode {
	case NumericCurrency:
		return numericModeCfg{
			mode:              NumericCurrency,
			affix:             cfg.CurrencyCfg.Symbol,
			affixPosition:     cfg.CurrencyCfg.Position,
			affixSpacing:      cfg.CurrencyCfg.symbolSpacing,
			displayMultiplier: 1.0,
		}
	case NumericPercent:
		return numericModeCfg{
			mode:              NumericPercent,
			affix:             cfg.PercentCfg.Symbol,
			affixPosition:     cfg.PercentCfg.Position,
			affixSpacing:      cfg.PercentCfg.symbolSpacing,
			displayMultiplier: 100.0,
		}
	default:
		return numericModeCfg{
			mode:              NumericNumber,
			displayMultiplier: 1.0,
		}
	}
}

func applyNumericInputDefaults(cfg *NumericInputCfg) {
	d := &defaultInputStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.PaddingField
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = defaultTextStyle
	}
	if cfg.PlaceholderStyle == (TextStyle{}) {
		cfg.PlaceholderStyle = fieldPlaceholderStyle(
			cfg.TextStyle, defaultInputStyle.PlaceholderStyle)
	}
	cfg.MinWidth = fieldMinWidth(cfg.MinWidth, cfg.Width)
	if cfg.CurrencyCfg == (NumericCurrencyModeCfg{}) {
		cfg.CurrencyCfg = NumericCurrencyModeCfg{
			Symbol:   "$",
			Position: AffixPrefix,
		}
	}
	if cfg.PercentCfg == (NumericPercentModeCfg{}) {
		cfg.PercentCfg = NumericPercentModeCfg{
			Symbol:   "%",
			Position: AffixSuffix,
		}
	}
}

// numericKeyboard picks the soft keyboard for a NumericInput: a digit
// pad for whole numbers, a pad with a decimal separator otherwise.
func numericKeyboard(decimals int) KeyboardKind {
	if decimals > 0 {
		return KeyboardDecimal
	}
	return KeyboardNumber
}
