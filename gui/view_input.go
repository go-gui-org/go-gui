package gui

import (
	"strconv"
)

const animIDDragScroll = "input-drag-scroll"

// InputCfg configures a text input field. Supports single-line,
// multiline, password, and masked input modes.
//
// # Text change pipeline
//
// On each keystroke: PreTextChange (optional pre-filter) → text
// updated → OnTextChanged → re-render. On commit (single-line Enter
// or blur): PostCommitNormalize → OnTextCommit.
type InputCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string

	// TextStyle sets the font, size and color of the text. The zero
	// value takes the theme's default text style. A set Label also
	// uses it.
	TextStyle TextStyle

	// PlaceholderStyle styles Placeholder. Zero takes TextStyle's font, size
	// and spacing. Your own text color keeps its hue at the placeholder
	// alpha; the theme's color, or none, takes the placeholder color.
	PlaceholderStyle TextStyle

	// OnTextChanged fires after every text change. Use for
	// live validation or state sync.
	OnTextChanged func(string, EventCtx)

	// OnTextCommit fires when the user finalizes input: pressing
	// Enter in a single-line field, or the field losing focus (blur).
	// The InputCommitReason indicates the trigger. The end of an IME
	// composition is an edit, not a commit: it fires OnTextChanged.
	OnTextCommit func(string, InputCommitReason, EventCtx)

	// OnEnter fires when the user presses Enter in a single-line
	// field. It fires after PostCommitNormalize and OnTextCommit. If
	// OnEnter does not consume the event, the field then submits the
	// Form around it. In InputMultiline mode, Enter puts in a newline
	// and OnEnter does not fire.
	OnEnter func(EventCtx)

	// OnKeyDown gets the keys the field does not handle itself (for
	// example Up/Down in a single-line field, or F-keys). Keys the
	// field uses for editing and navigation do not reach it. Escape
	// is the exception: the field clears its selection and then
	// passes Escape on to OnKeyDown.
	OnKeyDown func(EventCtx)

	// OnKeyUp fires on a key release while the field has focus.
	OnKeyUp func(EventCtx)

	// OnBlur fires when the field loses focus, after the blur
	// commit (OnTextCommit with InputCommitBlur). Both calls are
	// deferred out of the frame lock, so ctx.Layout is nil.
	OnBlur func(EventCtx)

	// PreTextChange is called before text changes. Return
	// (adjusted, true) to accept (adjusted may differ from
	// proposed), or ("", false) to reject. Undo/redo bypass this
	// callback by design — if security invariants (max length,
	// forbidden chars) must be enforced unconditionally, use
	// OnTextChanged instead. Adjusted text is capped at MaxLength
	// runes. Returning proposed unchanged commits that already
	// materialized string without constructing it a second time.
	// exportaudit:keep — caller-facing config (issue #372)
	PreTextChange func(current, proposed string) (string, bool)

	// PostCommitNormalize transforms the final text before
	// OnTextCommit fires. Use for trimming whitespace,
	// normalizing case, or formatting. Returned text is capped at
	// MaxLength runes.
	// exportaudit:keep — caller-facing config (issue #372)
	PostCommitNormalize func(text string, reason InputCommitReason) string

	// OnPasteRejected is called when a paste (Ctrl+V, the context
	// menu, or the macOS Ctrl+Y yank) leaves the field unchanged: the
	// result would exceed MaxLength runes, the Mask has no room for
	// it, or PreTextChange refused it. The rune budget is checked
	// first, so PreTextChange never sees an oversize paste.
	// text is the whole paste, before any cap, so the app can report
	// its size or keep it. The field's reject cue sounds either way.
	// ctx.Event is nil.
	// exportaudit:keep — caller-facing config (issue #1187)
	OnPasteRejected func(text string, ctx EventCtx)

	ID string `gui:"auto"`

	// Text is the value the field shows. The app owns it: store the
	// new text in OnTextChanged and pass it back here on the next
	// frame, or the edit does not stay.
	Text string

	// Placeholder shows in PlaceholderStyle while Text is empty. It
	// also becomes the accessible label when A11YLabel and Label are
	// unset.
	Placeholder string

	// MaxLength caps the field's text in runes; 0 takes the default,
	// 1,048,576 runes. An edit that would take the text past it is
	// refused whole: a typed character or an IME commit sounds the
	// reject cue, and a paste also calls OnPasteRejected. Text the app
	// sets is never cut: past the budget it shows in full, and the
	// field takes only edits that do not grow it. The budget is what
	// one edit costs, a copy of the text, not a display limit.
	// exportaudit:keep — caller-facing config (issue #1187)
	MaxLength int

	// Mask restricts input to a pattern (e.g. date, phone, SSN).
	// Use with MaskPreset for built-in masks or MaskTokens for
	// custom patterns. See MaskTokenDef for the mask token syntax.
	Mask string

	// Accessibility
	A11YCfg

	// MaskTokens defines custom mask token types for the Mask
	// field. See MaskTokenDef for the format.
	// exportaudit:keep — caller-facing mask API
	MaskTokens []MaskTokenDef

	// Appearance
	// Padding, Radius and SizeBorder take the theme when unset.
	Padding    Padding
	Radius     Radius
	SizeBorder Border
	// Width fixes the width. A set Width skips the theme MinWidth default.
	Width float32
	// Height fixes the field height. It is mostly useful with
	// InputMultiline. A single-line field sizes to its text.
	Height float32
	// MinWidth is a hard minimum. With Width also 0, SizeFieldMinWidth applies.
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32

	// FocusDisabled opts the field out of the focus system. Inputs
	// are focusable by default; set this to exclude the field from
	// Tab order and focus. An input without an ID takes a generated
	// one (#881), so it is a tab stop unless this is set.
	FocusDisabled bool

	// ReadOnly blocks text edits while the field stays focusable and
	// selectable: navigation, selection, and copy keep working, and the
	// field is announced to assistive tech as read-only. Typing, paste,
	// cut, undo/redo, delete, and PostCommitNormalize are all skipped.
	// Mirrors HTML's readonly.
	//
	// Distinct from Disabled, which also removes the field from
	// interaction entirely and announces AccessStateDisabled.
	ReadOnly bool

	// ContextMenuDisabled turns off the built-in Cut/Copy/Paste/Select
	// All menu a right press opens. A ContextMenu wrapped around the
	// field then gets the press. FocusDisabled also turns it off.
	// exportaudit:keep — caller-facing config (issue #1151)
	ContextMenuDisabled bool

	// Sound overrides the theme's click cue for an Enter commit.
	// SoundNone (the zero value) takes Theme.Sounds.Click.
	//
	// Rejection is separate and always takes Theme.Sounds.Error: a
	// keystroke a mask or a PreTextChange validator refuses, whether
	// typed, pasted, or a delete over a mask literal. Both are
	// suppressed by SoundDisabled below (issue #468).
	// exportaudit:keep — caller-facing config (issue #468)
	Sound SoundCue

	// SoundDisabled suppresses this field's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #468)
	SoundDisabled bool

	// Scrollable opts a multiline input into the scroll system.
	// Scroll state is keyed by Cfg.ID - pass that same id to
	// Window.ScrollVerticalTo. Requires Mode == InputMultiline.
	Scrollable bool

	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet

	// Sizing sets how the field sizes on each axis (FitFit, FillFit,
	// and so on). With a Label, the wrapper around label and field
	// takes only the width mode, and its height always fits them. An
	// unset Sizing makes the wrapper FitFit.
	Sizing Sizing

	// MaskPreset selects a built-in input mask: phone, card number,
	// card expiry or CVC. See the InputMaskPreset constants. For a
	// date, use InputDate.
	MaskPreset InputMaskPreset

	// Mode selects single-line (the zero value) or multiline
	// behavior. See the InputMode constants.
	Mode InputMode

	// IsPassword masks displayed characters with dots/bullets.
	IsPassword bool

	// Keyboard picks the OS soft-keyboard layout shown while the field
	// is focused (touch platforms). The zero value is KeyboardText. It
	// is a hint only and does not limit what can be typed; see
	// KeyboardKind. KeyboardNone keeps the OS keyboard down for an app
	// keypad. A password field is marked secure from IsPassword.
	Keyboard KeyboardKind

	// opticalDigitCenter opts the field's text into optical centring on
	// the face's figure band (issue #346). Unexported and opt-in because
	// it is only sound where the *caller* guarantees the alphabet is
	// digits and separators — InputDate and NumericInput, by their masks.
	// A general Input keeps metric centring: its text is arbitrary, and a
	// run with a descender is already below the middle.
	//
	// Content-free, so it cannot jitter as the user types; see
	// opticalCenterFieldText.
	opticalDigitCenter bool

	// NoMinWidthFloor opts a composed inner Input out of the theme
	// min-width floor. NumericInput, InputDate and the data grid's cell
	// editors set it: their outer control carries the sizing, and a
	// second floor would push it wider than its cell. Leave it false on
	// a standalone field.
	NoMinWidthFloor bool

	// onMouseScroll attaches a wheel handler to the field's own shape.
	// Set only by widgets that wrap an Input and give the wheel a
	// meaning of their own -- NumericInput's wheel stepping. Private
	// because the general case is wrong: an Input that eats the wheel
	// stops the page under it from scrolling, so this is opt-in per
	// wrapping widget rather than a caller-facing field.
	onMouseScroll func(EventCtx)

	// noFocusRing drops the theme's focus glow from the field. Set only
	// by InputGroup: the group draws focus on its own frame, and a
	// child's glow would spill onto the segments beside it (#820).
	noFocusRing bool

	// SpellCheck enables platform spell checking. Mac only.
	SpellCheck bool

	// Disabled greys the field out and removes it from focus and
	// input. Compare ReadOnly, which keeps focus and selection.
	Disabled bool

	// Invisible hides the field: it draws nothing and cannot take
	// focus. A set Label is hidden too.
	Invisible bool
}

// a11yReadOnlyState maps a ReadOnly flag to the announced accessibility
// state. Used by the NumericInput/InputDate wrappers.
func a11yReadOnlyState(readOnly bool) AccessState {
	if readOnly {
		return AccessStateReadOnly
	}
	return AccessStateNone
}

// Input creates a text input field view.
func Input(cfg InputCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("input")
			return Input(autoCfg)
		})
	}
	// Hidden: skip the label wrap (#1549). After the auto-ID branch so the count holds.
	if cfg.Invisible {
		return invisibleContainerView()
	}
	applyInputDefaults(&cfg)

	d := &defaultInputStyle
	sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)
	radius := cfg.Radius.Or(d.Radius)

	placeholderActive := len(cfg.Text) == 0
	txt := cfg.Text
	if placeholderActive {
		txt = cfg.Placeholder
	}
	txtStyle := cfg.TextStyle
	if placeholderActive {
		txtStyle = cfg.PlaceholderStyle
	}
	mode := TextModeSingleLine
	if cfg.Mode == InputMultiline {
		mode = TextModeWrapKeepSpaces
	}

	colors := cfg.Colors
	spellChk := cfg.SpellCheck && !cfg.IsPassword
	onBlur := cfg.OnBlur

	// One heap copy shared by the four handlers below. Passed by value,
	// each handler's closure would move its own copy to the heap.
	hcfg := &inputHandlerCfg{
		FocusID:             cfg.ID,
		scrollID:            inputScrollIDFor(&cfg),
		IsPassword:          cfg.IsPassword,
		ReadOnly:            cfg.ReadOnly,
		Mode:                cfg.Mode,
		Mask:                cfg.Mask,
		MaskPreset:          cfg.MaskPreset,
		maskTokens:          cfg.MaskTokens,
		OnTextChanged:       cfg.OnTextChanged,
		OnTextCommit:        cfg.OnTextCommit,
		OnEnter:             cfg.OnEnter,
		OnKeyDown:           cfg.OnKeyDown,
		OnKeyUp:             cfg.OnKeyUp,
		preTextChange:       cfg.PreTextChange,
		postCommitNormalize: cfg.PostCommitNormalize,
		onPasteRejected:     cfg.OnPasteRejected,
		maxRunes:            cfg.MaxLength,
		cues: resolveSoundCues(
			guiTheme.Sounds.Click, cfg.Sound, cfg.SoundDisabled),
	}
	hcfg.CompiledMask = hcfg.compiledMask()

	txtSizing := Sizing(FillFill)
	innerSizing := Sizing(FillFill)
	if cfg.Mode == InputMultiline && cfg.Scrollable {
		txtSizing = FillFit
		innerSizing = FillFit
	} else if cfg.Mode != InputMultiline {
		// Single-line: the text shape must hug its font height so the
		// inner row's VAlignMiddle can center it. Text renders from
		// the top of its shape, so a Fill-height text pins the glyphs
		// to the top of any input taller than the text (visible in
		// data grid cells, which strip padding and fill the row).
		txtSizing = FillFit
	}

	txtContent := []View{
		Text(TextCfg{
			// No ID: the outer container below is the sole claimant of
			// cfg.ID and the sole focus target. This shape only needs
			// to read that widget's focus and spell-check state, which
			// is what focusOwner expresses — claiming the ID too would
			// put the same identity on two shapes.
			focusOwner:        cfg.ID,
			Sizing:            txtSizing,
			Text:              txt,
			TextStyle:         txtStyle,
			Mode:              mode,
			IsPassword:        cfg.IsPassword,
			placeholderActive: placeholderActive,
			readOnly:          cfg.ReadOnly,
			keyboard:          cfg.Keyboard,
			// Multiline wraps, so a run with no break opportunity is
			// the only thing that can reach past the field. Record it
			// so the field's horizontal scroll can follow the cursor
			// into it. Single-line never wraps, so its text shape is
			// already full width and needs no overflow accounting.
			scrollOverflowX: cfg.Mode == InputMultiline,
		}),
	}

	a11yRole := AccessRoleTextField
	if cfg.Mode == InputMultiline {
		a11yRole = AccessRoleTextArea
	}
	// ReadOnly is the only signal for the read-only announcement.
	// Inputs are focusable by default, so non-focusable is now an
	// explicit FocusDisabled opt-out — no longer a proxy for
	// read-only.
	a11yState := AccessStateNone
	if cfg.ReadOnly {
		a11yState = AccessStateReadOnly
	}

	vAlign := VAlignMiddle
	if cfg.Mode == InputMultiline {
		vAlign = VAlignTop
	}

	scrollID := inputScrollIDFor(&cfg)
	innerCfg := ContainerCfg{
		Padding: NoPadding,
		// An unset SizeBorder falls back to the theme's container
		// border (1.5), and a container reserves space for its border
		// whether or not the border is painted. This row's is
		// transparent, so it was silently adding 3px to every Input's
		// height -- which is what still made an Input taller than the
		// Select beside it after both took the shared field inset
		// (issue #335, audit section 7).
		SizeBorder: NoBorder,
		Sizing:     innerSizing,
		VAlign:     vAlign,
		Content:    txtContent,
	}
	// Multiline is excluded on top of the caller's opt-in: it aligns to
	// the top, so there is no centring to correct, and its lines after
	// the first are positioned by the text layout rather than by this
	// row.
	if cfg.opticalDigitCenter && cfg.Mode != InputMultiline {
		innerCfg.AmendLayout = opticalCenterFieldText
	}
	var inner View
	if cfg.Mode == InputMultiline {
		inner = Column(innerCfg)
	} else {
		inner = Row(innerCfg)
	}

	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	fieldCfg := ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		A11YRole:  a11yRole,
		A11YState: a11yState,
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
		Disabled:    cfg.Disabled,
		Clip:        true,
		Color:       colors.Base,
		ColorBorder: colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Invisible:   cfg.Invisible,
		Padding:     cfg.Padding,
		Radius:      RadiusPx(radius),
		Sizing:      cfg.Sizing,
		Scrollable:  cfg.Scrollable,
		inkScrollX:  true, // sideways overflow is ink on the right (scrollMirrorsX)
		Spacing:     NoSpacing,
		OnChar:      makeInputOnChar(hcfg),
		OnKeyDown:   makeInputOnKeyDown(hcfg),
		OnKeyUp:     makeInputOnKeyUp(hcfg),
		OnHover: func(ctx EventCtx) {
			ctx.Window.setMouseCursor(CursorIBeam)
			// The fill follows the pointer even while focused, which is
			// the rule ColorSet.pick states (#690). The focus border is
			// what keeps saying "focused", and this pass re-picks it
			// rather than leaving the amend pass's alone, so the two
			// passes cannot disagree. A mouse press begun on it is the press
			// this pass can see; a held Space is not — Space types here
			// rather than activating, so it must not tint the fill.
			ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
				colors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed:  ctx.Window.isMousePressed(ctx.Layout.Shape.idKey()),
					// idKey, not cfg.ID: the focus store holds
					// effective IDs, so a scoped input would read
					// back "not focused" and drop the focus border
					// exactly while the pointer is over it. The
					// amend pass keys the same way.
					// The amend pass also counts the open Input menu,
					// which holds the focus while it is up.
					focused: ctx.Window.IsFocus(ctx.Layout.Shape.idKey()) ||
						inputMenuHolds(ctx.Window, ctx.Layout.Shape.idKey()),
					hovered: true,
				})
		},
		AmendLayout: inputAmendLayout(hcfg, colors, spellChk,
			onBlur, cfg.onMouseScroll, cfg.noFocusRing),
		Content: []View{inner},
	}
	// The press handlers go on the field, not on the inner row. The field
	// is the viewport: it never moves with a scroll and always covers the
	// area the I-beam cursor above promises. The inner row is content:
	// in a Scrollable multiline field it is only as tall as the text and
	// slides with the horizontal offset, so a press below the last line
	// or on a sideways-scrolled field met no handler (issue #1186).
	// Scrollbars are later children of the field, so they still take
	// their own presses first.
	//
	// OnClick takes the left button only, so a right press travels on to
	// an app's own ContextMenu. The menu needs focus for its selection.
	onClick := inputOnClick(cfg.ID, scrollID, !cfg.FocusDisabled, hcfg)
	if cfg.ContextMenuDisabled || cfg.FocusDisabled {
		fieldCfg.OnClick = onClick
	} else {
		fieldCfg.OnAnyClick = onClick
	}
	field := Column(fieldCfg)
	return labelledField(cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing, field)
}

func applyInputDefaults(cfg *InputCfg) {
	d := &defaultInputStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.Padding.IsSet() {
		// Was a hardcoded inset, which made InputStyle.Padding dead:
		// a theme author editing it saw Container and Listbox move
		// while Input stayed put (issue #335, audit section 7).
		cfg.Padding = d.Padding
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = DefaultTextStyle
	}
	if cfg.PlaceholderStyle == (TextStyle{}) {
		cfg.PlaceholderStyle = fieldPlaceholderStyle(cfg.TextStyle, d.PlaceholderStyle)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(d.Radius)
	}
	if !cfg.NoMinWidthFloor {
		cfg.MinWidth = fieldMinWidth(cfg.MinWidth, cfg.Width)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(d.SizeBorder)
	}
}

// inputHandlerCfg captures the fields shared by OnChar and
// OnKeyDown handler factories.
type inputHandlerCfg struct {
	CompiledMask        *compiledInputMask
	OnTextChanged       func(string, EventCtx)
	OnTextCommit        func(string, InputCommitReason, EventCtx)
	OnEnter             func(EventCtx)
	OnKeyDown           func(EventCtx)
	OnKeyUp             func(EventCtx)
	preTextChange       func(current, proposed string) (string, bool)
	postCommitNormalize func(text string, reason InputCommitReason) string
	onPasteRejected     func(text string, ctx EventCtx)
	// maxRunes is InputCfg.MaxLength as given; budget resolves it.
	maxRunes int
	// cues are resolved at generation time and travel by value:
	// act sounds an Enter commit, reject sounds a refused keystroke.
	// Neither path reaches event dispatch, so neither can read a cue
	// off the shape (issue #468).
	cues       soundCues
	Mask       string
	maskTokens []MaskTokenDef
	FocusID    string
	scrollID   string
	IsPassword bool
	ReadOnly   bool
	Mode       InputMode
	MaskPreset InputMaskPreset
}

// budget returns the field's rune budget: MaxLength, or the default.
func (h *inputHandlerCfg) budget() int {
	return inputBudget(h.maxRunes)
}

// fireTextChanged notifies the caller that the text changed. Every
// mutation path in this file ends here, which makes it the one place
// ReadOnly has to be enforced: a read-only field by definition never
// changes text, so the notification is dropped rather than relying on
// each entry point to remember to check. Gating only the entry points
// missed the commit paths, where PostCommitNormalize reaches this
// without going through any text mutator.
func (h *inputHandlerCfg) fireTextChanged(
	layout *Layout, text string, w *Window,
) {
	// Echo the mutation into the layout tree before notifying the
	// app. Events are drained in batches against the same tree, so
	// a later event in the batch must see this text, not the text
	// the last frame rendered (see inputSetTextInLayout).
	inputSetTextInLayout(layout, text)
	if h.ReadOnly || h.OnTextChanged == nil {
		return
	}
	h.OnTextChanged(text, EventCtx{layout, nil, w})
}

// rejectPaste sounds the reject cue and reports a paste that left the
// field unchanged. text is the paste as offered, before any cap;
// layout is the input's own layout.
func (h *inputHandlerCfg) rejectPaste(text string, layout *Layout, w *Window) {
	playSoundCue(h.cues.reject, w)
	if h.onPasteRejected != nil {
		h.onPasteRejected(text, EventCtx{layout, nil, w})
	}
}

// fireTextChangedDeferred is fireTextChanged for the one caller that
// runs under the frame lock: the blur block in inputAmendLayout.
//
// The layout echo happens now — it must, the arrange pass is still
// reading this tree — but the app callback is deferred, because
// OnTextChanged is app code and calling SetFocus from it under w.mu
// hangs the main thread (issue #394). The deferred ctx carries no
// *Layout: this tree is rebuilt from pooled arenas before the callback
// runs, so the pointer would dangle.
func (h *inputHandlerCfg) fireTextChangedDeferred(
	layout *Layout, text string, w *Window,
) {
	inputSetTextInLayout(layout, text)
	if h.ReadOnly || h.OnTextChanged == nil {
		return
	}
	changed := h.OnTextChanged
	w.deferCallback(func(w *Window) {
		changed(text, EventCtx{nil, nil, w})
	})
}

// normalizeOnCommit applies PostCommitNormalize, which transforms the
// text and is therefore an edit: read-only fields skip it and commit
// the text unchanged.
func (h *inputHandlerCfg) normalizeOnCommit(
	text string, reason InputCommitReason,
) string {
	if h.ReadOnly || h.postCommitNormalize == nil {
		return text
	}
	return capCallbackText(text, h.postCommitNormalize(text, reason), h.budget())
}

// inputWarnOverBudget reports, once per field, app-set text past the
// field's budget. It shows in full, but the field refuses every edit
// that would grow it, which to a user reads as a keyboard that stopped
// working.
func inputWarnOverBudget(h *inputHandlerCfg, layout *Layout, w *Window) {
	text := inputTextFromLayout(layout)
	maxRunes := h.budget()
	if len(text) <= maxRunes {
		return // byte length bounds rune count from above
	}
	n := utf8RuneCount(text)
	if n <= maxRunes {
		return
	}
	w.debugWarn(debugCheckTextOverBudget, layout.Shape.idKey(),
		"input %q holds %d runes, past its MaxLength of %d; "+
			"edits that would grow it are refused",
		layout.Shape.idKey(), n, maxRunes)
}

// compiledMask returns a non-nil *CompiledInputMask if the
// handler config specifies a mask pattern.
func (h *inputHandlerCfg) compiledMask() *compiledInputMask {
	pattern := h.Mask
	if pattern == "" && h.MaskPreset != MaskNone {
		pattern = inputMaskFromPreset(h.MaskPreset)
	}
	if pattern == "" {
		return nil
	}
	// No custom tokens: share one compiled instance per pattern
	// across every field and frame, because a mask is read-only
	// after compile and recompiling per generation is pure garbage.
	if len(h.maskTokens) == 0 {
		if c := cachedCompiledMask(pattern); c != nil {
			return c
		}
	}
	c, err := compileInputMask(pattern, h.maskTokens)
	if err != nil {
		// Fail at construction like the sibling config checks
		// (requireNumericBounds, requireDateFormat): a mask that
		// cannot compile is a programmer error, and falling back
		// to an unmasked field would silently drop validation.
		panic("gui: Input mask " + strconv.Quote(pattern) +
			": " + err.Error())
	}
	if len(h.maskTokens) == 0 {
		storeCompiledMaskCache(pattern, &c)
		return &c
	}
	return &c
}

// inputScrollIDFor returns the key an input's scroll offsets are stored
// under, or "" for an input with no identity to key them by.
//
// Every input follows the caret horizontally, which is what a
// conventional text field does, so every input needs a key. What
// cfg.Scrollable decides is only how the offset is applied: a
// Scrollable multiline field is a real scroll container, with
// scrollbars and the pipeline folding the offset into its children;
// anything else has the offset applied to its text shape alone, in
// inputApplyScrollX.
func inputScrollIDFor(cfg *InputCfg) string {
	return cfg.ID
}

func inputAmendLayout(
	hcfg *inputHandlerCfg, colors ColorSet, spellChk bool,
	onBlur func(EventCtx), onMouseScroll func(EventCtx), noFocusRing bool,
) func(EventCtx) {
	// Captured at generation; see focusRingAmend.
	ring := guiTheme.focusRing
	if noFocusRing {
		ring = nil
	}
	return func(ctx EventCtx) {
		// Attached ahead of the focus gate below: the wheel does not
		// need focus, and a FocusDisabled numeric field should still
		// step under the pointer if its wrapper asked for it.
		if onMouseScroll != nil {
			if ctx.Layout.Shape.events == nil {
				ctx.Layout.Shape.events = &eventHandlers{}
			}
			ctx.Layout.Shape.events.OnMouseScroll = onMouseScroll
		}
		inputApplyScrollX(*hcfg, ctx.Layout, ctx.Window)
		// Gated here, not only inside debugWarn: the check counts the
		// text's runes, and the field is amended every frame.
		if DebugCategory(debugMask.Load())&DebugGlyphLayoutFallback != 0 {
			inputWarnOverBudget(hcfg, ctx.Layout, ctx.Window)
		}
		if !ctx.Layout.Shape.Focusable || ctx.Layout.Shape.ID == "" {
			return
		}
		// This callback runs on the container that claims cfg.ID, so its
		// own resolved identity is the key for focus, blur tracking,
		// selection and spell-check state.
		key := ctx.Layout.Shape.idKey()
		focused := !ctx.Layout.Shape.Disabled &&
			(ctx.Window.IsFocus(key) || inputMenuHolds(ctx.Window, key))
		// An open menu on this field runs its items with this frame's
		// handlers, not the ones from the frame it opened in.
		if st := &ctx.Window.viewState.inputMenu; st.owner == key {
			st.hcfg = hcfg
		}
		// Amend sees focus but no pointer, so hovered stays false and a
		// held Space is not a press here — Space types rather than
		// activating. The hover pass re-picks with the pointer state.
		ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
			colors.pick(stateFlags{
				disabled: ctx.Layout.Shape.Disabled,
				focused:  focused,
			})
		if focused {
			applyFocusRingShadow(ctx.Layout.Shape, ctx.Window, ring)
		}

		// Blur detection: fire commit on focus loss.
		focusMap := StateMap[string, bool](
			ctx.Window, nsInputFocus, capMany)
		// Default false: absent entry means not previously focused.
		wasFocused := focusMap.GetOr(key, false)
		focusMap.Set(key, focused)
		if wasFocused && !focused {
			text := inputTextFromLayout(ctx.Layout)
			if normalized := hcfg.normalizeOnCommit(
				text, InputCommitBlur,
			); normalized != text {
				text = normalized
				hcfg.fireTextChangedDeferred(ctx.Layout, text, ctx.Window)
			}
			// This hook runs from layoutArrange, which holds w.mu, so
			// app callbacks are raised rather than called: OnTextCommit
			// on a blur reasonably calls SetFocus, and doing that under
			// the frame lock froze the app (issue #394). gui-internal
			// work below stays inline — it touches only window state.
			// The deferred ctx has no *Layout; see deferCallback.
			commit, blur := hcfg.OnTextCommit, onBlur
			if commit != nil || blur != nil {
				committed := text
				ctx.Window.deferCallback(func(w *Window) {
					c := EventCtx{nil, nil, w}
					if commit != nil {
						commit(committed, InputCommitBlur, c)
					}
					if blur != nil {
						blur(c)
					}
				})
			}
			if spellChk {
				spellCheckClear(key, ctx.Window)
			}
		}

		// Propagate selection to inner text shape.
		if txt := inputTextShapeFromLayout(ctx.Layout); txt != nil {
			is := StateReadOr(ctx.Window, nsInput,
				key, inputState{})
			txt.TC.textSelBeg = is.selectBeg
			txt.TC.textSelEnd = is.selectEnd
		}

		// Spell check: trigger when enabled, clear when
		// disabled.
		if spellChk && focused {
			text := inputTextFromLayout(ctx.Layout)
			spellCheckTrigger(key, text, ctx.Window)
		} else if !spellChk {
			spellCheckClear(key, ctx.Window)
		}
	}
}
