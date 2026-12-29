package gui

import "github.com/go-gui-org/go-glyph"

// TextCfg configures a text view. Use for labels, headings, or
// multiline text blocks. Set Focusable to enable text selection
// and clipboard copy.
type TextCfg struct {
	// TextStyle is the font, size, color and decoration. The zero style
	// is the theme's default text style. A zero Size takes the medium
	// size.
	TextStyle TextStyle
	// ID names the text. Focusable and the animations need it non-empty.
	ID   string
	Text string

	// A11YCfg: the label is Text when A11YLabel is empty.
	A11YCfg
	// Opacity scales the alpha of the text, from 0 to 1. Unset is 1.
	Opacity Opt[float32]
	// Focusable lets the text take focus, so the user can select it and
	// copy it. It needs a non-empty ID.
	Focusable bool
	// Ellipsis lets a single-line text get narrower than its content,
	// which then ends in an ellipsis (ellipsizeText). It sets Sizing to
	// FillFit and drops the box's MinWidth, so a parent may narrow the
	// box; an app MinWidth does not apply. Ignored in a wrap or multiline
	// Mode and for IsPassword, whose mask has nothing to cut. While a
	// typewriter reveal runs, the cut waits for it to complete. A copy
	// from a cut text reads the full text: a selection that includes the
	// ellipsis takes the hidden tail. A Fade or Replace Transition is clipped
	// to the old and current boxes, except when the style rotates or
	// transforms the text. A Numeric roll is always clipped to its box. The
	// field sits here to use the padding before TabSize (TestTextViewSize).
	Ellipsis bool

	// TabSize sets the tab stop width in spaces (default 4).
	TabSize uint32

	// MinWidth is the least width of the text box.
	MinWidth float32
	// Sizing is the size mode. Unset is FitFit, or FillFit for a wrap
	// mode.
	Sizing Sizing

	// Mode controls text wrapping and overflow behavior. See
	// TextMode constants.
	//
	// A wrap mode also defaults Sizing to FillFit, because wrapping
	// needs a width to wrap to. Sizing places the box; the alignment
	// of the lines inside it is TextStyle.Align.
	Mode TextMode

	// Invisible takes no space and draws nothing.
	Invisible bool
	// Clip cuts the text at the edge of its box.
	Clip bool
	// FocusSkip keeps a Focusable text out of the Tab order. A click
	// still focuses it.
	FocusSkip bool
	// Disabled draws the text in the theme's disabled text color.
	Disabled bool
	// IsPassword draws a bullet for each character, in place of the
	// text.
	IsPassword bool

	// PlaceholderActive enables placeholder styling (dimmed).
	// Set by input widgets; not typically set directly.
	placeholderActive bool

	// wrapSizingDefault records that Text, not the caller, chose the
	// Fill width for a wrap mode. Only such a box shrinks back to its
	// longest line under an aligning parent (#577): an explicit
	// Sizing from the caller is an instruction, not a default.
	wrapSizingDefault bool

	// Hero marks this text element for hero transition
	// animations between views.
	Hero bool

	// Anim animates the text. The zero value animates nothing. An
	// animated text needs a non-empty ID, because the animation is
	// keyed by identity; without one it is a silent no-op that
	// gui.Debug reports.
	Anim TextAnimCfg

	// Transition animates a change of Text: a roll of the digits that
	// change, a fade, or a shrink and grow for an icon. The zero value
	// replaces the text at once. It needs a non-empty ID, as Anim does.
	Transition ContentTransition

	// readOnly is set by input widgets (view_input.go) to suppress
	// IME preedit on a read-only field that stays Focusable.
	// Unexported: not a meaningful knob for standalone Text callers.
	readOnly bool

	// keyboard is the soft-keyboard kind of the owning Input, carried
	// to the shape so the edit-context gate can ask for it. Set by
	// input widgets only.
	keyboard KeyboardKind

	// focusOwner is set by input widgets (view_input.go) to the ID of
	// the container that owns the focus and per-widget state this text
	// renders from. See Shape.focusOwner. Unexported: a standalone
	// Text owns its identity through ID.
	focusOwner string

	// scrollOverflowX opts this text into ink-overflow accounting, so a
	// run too wide to wrap can be reached by an ancestor scroll
	// container. See Shape.inkOverflowW. Set by Input; unexported
	// because a standalone Text has no scroll container to reach it.
	scrollOverflowX bool
}

// textView implements View for text rendering.
//
// The factory builds it before any window exists, so it is a heap
// object paid once per Text per frame: keep it small. The shape's text
// config and accessible name are rebuilt every frame and come from the
// view-phase arena with the shape, not from fields here.
// TestTextViewSize pins the size class.
type textView struct {
	cfg TextCfg

	// anim is the render-time frame of TextCfg.Anim. It lives on the
	// view so the shape can point at it for the frame: the view
	// outlives generation and render, which a local would not.
	anim textAnimRender
}

// textEventHandlers is a shared handler set for focused text
// widgets, avoiding per-frame heap allocations. hoverStatic: OnHover
// only sets the cursor, so a move within the text asks for no rebuild
// (idleMoveShape).
var textEventHandlers = &eventHandlers{
	OnClick:     textOnClick,
	OnKeyDown:   textOnKeyDown,
	OnHover:     textOnHover,
	AmendLayout: textAmendLayout,
	hoverStatic: true,
}

func (tv *textView) GenerateLayout(w *Window) Layout {
	c := &tv.cfg
	ts := &c.TextStyle

	// Ellipsis is a single-line behavior: the cut collapses a wrapped or
	// multiline text to one line, so those modes ignore the flag here, at
	// the one place the Cfg crosses into the shape. A password ignores it
	// too: its box is measured on the masked bullets while the cut would
	// measure and cut the raw text, and the mask replaces the ellipsis
	// rune with a bullet, so the cut has nothing to show (applyTextAnim
	// skips a reveal for the same reason). Every reader of the shape flag
	// (layoutWrapTextNode, layoutWidthsDepth) then agrees without its own
	// mode check.
	withEllipsis := c.Ellipsis && c.Mode == TextModeSingleLine &&
		!c.IsPassword

	// From the arena, not the view: the same View placed twice in one
	// frame gets one config per shape.
	tc := w.allocTextConfig(ShapeTextConfig{
		Text:              c.Text,
		TextStyle:         ts,
		textIsPassword:    c.IsPassword,
		textIsPlaceholder: c.placeholderActive,
		TextMode:          c.Mode,
		TextTabSize:       c.TabSize,
		textReadOnly:      c.readOnly,
		textKeyboard:      c.keyboard,
		overflowScrollX:   c.scrollOverflowX,
		wrapSizingDefault: c.wrapSizingDefault,
		ellipsis:          withEllipsis,
	})

	// The accessible name comes from the display prose, so a colon in
	// it is part of the name, not an ID scope. Nil when there is no
	// name or description, which means no a11y node.
	var a11y *accessInfo
	label := a11yProseLabel(c.A11YLabel, c.Text)
	if c.IsPassword && !c.placeholderActive {
		// What is on screen: the platform gives the name to every
		// program that asks for it.
		label = a11yProseLabel(c.A11YLabel, maskPassword(c.Text))
	}
	if c.focusOwner != "" {
		// An input's text names its text shape; past a bound the
		// platform gets a prefix, not megabytes per tree sync.
		label = truncateRunes(label, inputA11YLabelRunes)
	}
	if label != "" || c.A11YDescription != "" {
		a11y = w.allocAccessInfo(accessInfo{Label: label, Description: c.A11YDescription})
	}

	layout := Layout{
		Shape: w.allocShape(Shape{
			shapeType:  shapeText,
			ID:         c.ID,
			focusOwner: c.focusOwner,
			Focusable:  c.Focusable,
			A11YRole:   AccessRoleStaticText,
			a11Y:       a11y,
			Clip:       c.Clip,
			FocusSkip:  c.FocusSkip,
			Disabled:   c.Disabled,
			MinWidth:   c.MinWidth,
			Sizing:     c.Sizing,
			Hero:       c.Hero,
			Opacity:    c.Opacity.Get(1.0),
			TC:         tc,
		}),
	}

	// The animation changes only what is painted. tc.Text stays the
	// full string, so measuring below, and the layout passes after it,
	// size and wrap the whole text while a typewriter reveals it.
	animFrame := applyTextAnim(tv, w, layout.Shape)
	applyContentTransition(tv, w, tc)

	// Measure what is painted, not what is stored: a password renders
	// as bullets, whose advance differs from the raw text's. Measuring
	// the raw text would size the box wrong and, for an Input, park the
	// horizontal scroll at the wrong maximum offset. maskPassword is
	// the same helper renderText masks with, so the measured string and
	// the painted one agree, newlines included.
	measured := c.Text
	if c.IsPassword {
		measured = maskPassword(measured)
	}
	// The shaper refuses to measure past its budget. An Input past one
	// chunk estimates too: its text changes on every key, and a measure
	// would shape all of it to learn a width the sizing pass replaces
	// from the chunks
	// (layoutPlainText). It keys on the stored text, the test that sends
	// a text to that pass, not on a password's longer bullets. A plain
	// Text keeps its exact width, which a fit-sized wrap depends on.
	estimate := len(measured) > glyph.MaxTextLength ||
		(c.focusOwner != "" && len(c.Text) > textChunkBytes)
	switch {
	case estimate:
		// The estimate depends only on length, so a single-line text
		// skips its CR/LF-to-space display string, which plainTextBlock
		// creates and caches once.
		if c.Mode != TextModeSingleLine {
			measured = longestLine(measured)
		}
		layout.Shape.Width = textWidthEstimate(measured, *ts, w)
	case c.Mode == TextModeSingleLine:
		shown := singleLineDisplayText(measured)
		if shown != measured {
			tc.shown = shown
		}
		layout.Shape.Width = w.TextWidth(shown, *ts)
	default:
		layout.Shape.Width = w.TextWidth(measured, *ts)
	}
	if w.textMeasurer != nil {
		layout.Shape.Height = w.textMeasurer.FontHeight(*ts)
	} else {
		layout.Shape.Height = fallbackLineHeight(*ts)
	}
	// The ellipsis cap below pins the measured content width, taken
	// before the caller's MinWidth merges into Width: a cap inflated by
	// that floor cut a text that already fit its box (#1737 review).
	measuredW := layout.Shape.Width
	if c.Mode == TextModeSingleLine ||
		layout.Shape.Sizing.Width == SizingFixed {
		layout.Shape.MinWidth = f32Max(
			layout.Shape.Width, layout.Shape.MinWidth,
		)
		layout.Shape.Width = layout.Shape.MinWidth
	}
	if c.Mode == TextModeSingleLine ||
		layout.Shape.Sizing.Height == SizingFixed {
		layout.Shape.MinHeight = f32Max(
			layout.Shape.Height, layout.Shape.MinHeight,
		)
		layout.Shape.Height = layout.Shape.MinHeight
	}
	// No warnFixedSizingConflict here: the caller's MinWidth was
	// already merged as a floor above, so the pin below is a no-op
	// and nothing is discarded.
	applyFixedSizingConstraints(layout.Shape)

	// A Fill text with the measured width as its maximum never grows, and
	// the fill pass can take width from it.
	if withEllipsis {
		layout.Shape.Sizing = FillFit
		layout.Shape.MaxWidth = measuredW
		layout.Shape.MinWidth = 0
	}

	// The motion is recorded here and turned into a transform at
	// render time, about the arranged box's center.
	applyTextAnimTransform(tv, layout.Shape, animFrame)

	// Named and focusable only. Every handler in the set is a no-op on an
	// unnamed text (they gate on the ID), and the set's OnHover would
	// otherwise claim the hover walk for the text: layoutHoverDepth stops
	// at the first handler-bearing shape, so a parent's own Hover fill and
	// cursor would never apply over this area.
	if c.Focusable && c.ID != "" {
		layout.Shape.events = textEventHandlers
	}

	return layout
}

// Label is the thin form of Text for the common case: a text string
// and a style. Pass the zero TextStyle to get the default theme
// style. Callers needing Focusable, Sizing, Mode, or the rest of
// TextCfg use Text directly.
func Label(text string, style TextStyle) View {
	return Text(TextCfg{Text: text, TextStyle: style})
}

// Text creates a text view for displaying text content.
func Text(cfg TextCfg) View {
	if cfg.Invisible {
		return invisibleContainerView()
	}
	sizing := cfg.Sizing
	if !sizing.IsSet() {
		if cfg.Mode == TextModeWrap ||
			cfg.Mode == TextModeWrapKeepSpaces {
			// Wrapping needs a width to wrap to, so the box fills the
			// axis. layoutPlainText pulls it back to the longest line
			// afterwards when an aligning parent has somewhere to put
			// it — see wrapSizingDefault (#577).
			sizing = FillFit
			cfg.wrapSizingDefault = true
		} else {
			sizing = FitFit
		}
	}
	if cfg.TabSize == 0 {
		cfg.TabSize = 4
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = defaultTextStyle
		// Marks the style as taking the default color, so a filled
		// button variant can recolor it (see TextStyle.defaultedColor).
		cfg.TextStyle.defaultedColor = true
	}
	if cfg.TextStyle.Size == 0 {
		cfg.TextStyle.Size = sizeTextMedium
	}
	if cfg.Transition.Kind == ContentTransitionNumeric &&
		cfg.TextStyle.Features == nil {
		// Tabular figures keep every digit one width, so a rolling
		// number does not change width as its digits change. A caller's
		// own features win.
		cfg.TextStyle.Features = contentTransitionTnum
	}
	cfg.Sizing = sizing
	return &textView{cfg: cfg}
}
