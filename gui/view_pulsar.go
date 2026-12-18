package gui

const pulsarAnimationID = "___pulsar_animation___"

// PulsarCfg configures a blinking text indicator.
type PulsarCfg struct {
	// TextStyle styles the text. Zero is the theme's default text style.
	// Color and Size below are applied on top of it.
	TextStyle TextStyle
	// ID names the wrapper column. It does not key the blink: all
	// pulsars in a window blink together, on the input cursor's clock.
	ID string
	// Text1 shows while the cursor clock is on. Empty is "...".
	Text1 string
	// Text2 shows while the cursor clock is off. Empty is "..". The text
	// swaps at once, with no fade.
	Text2 string
	// Size is the font size. Unset keeps the size of TextStyle.
	Size Opt[float32]
	// Width is the least width of the box. The box grows if the text is
	// wider, so give it room for both Text1 and Text2 to keep the layout
	// still when the text swaps. 0 or less measures Text1 only.
	Width float32
	// Color is the text color. Unset keeps the color of TextStyle.
	Color Color
}

// Pulsar creates a blinking text view that toggles between
// Text1 and Text2 based on the window's input cursor state.
func Pulsar(cfg PulsarCfg, w *Window) View {
	if cfg.Text1 == "" {
		cfg.Text1 = "..."
	}
	if cfg.Text2 == "" {
		cfg.Text2 = ".."
	}

	ts := cfg.TextStyle
	if ts == (TextStyle{}) {
		ts = guiTheme.TextStyleDef
	}
	if cfg.Color.IsSet() {
		ts.Color = cfg.Color
	}
	if cfg.Size.IsSet() {
		ts.Size = cfg.Size.Get(0)
	}

	// Pulsar toggles text in the view function, so it needs a
	// layout refresh — not the blink animation's in-place caret
	// patch. Use a dedicated Animate that piggybacks on the same
	// inputCursorOn state but requests AnimationRefreshLayout.
	if !w.HasAnimation(blinkCursorAnimationID) {
		w.AnimationAdd(newBlinkCursorAnimation())
	}
	// Note: animation delay is sampled once on first render via
	// touchViewBoundAnimation. Use a different widget ID to apply
	// new parameters.
	if !w.touchViewBoundAnimation(pulsarAnimationID) {
		w.animationAddViewBound(&Animate{
			AnimID:  pulsarAnimationID,
			Delay:   blinkCursorAnimationDelay,
			Repeat:  true,
			Refresh: AnimationRefreshLayout,
			Callback: func(a *Animate, _ *Window) {
				// No-op: the blink cursor animation already
				// toggles inputCursorOn. This animation exists
				// solely to promote the refresh to layout.
			},
		})
	}

	txt := cfg.Text2
	if w.inputCursorOn() {
		txt = cfg.Text1
	}

	width := cfg.Width
	if width <= 0 {
		width = w.TextWidth(singleLineDisplayText(cfg.Text1), ts)
	}

	return Column(ContainerCfg{
		ID:         cfg.ID,
		MinWidth:   width,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Sizing:     FitFit,
		Content: []View{
			Text(TextCfg{
				Text:      txt,
				TextStyle: ts,
			}),
		},
	})
}
