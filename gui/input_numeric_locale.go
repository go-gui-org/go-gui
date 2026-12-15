package gui

import "cmp"

// numericFormatOf returns the number format of a NumericInput: its
// Number when one is set, else the locale's.
func numericFormatOf(cfg *NumericInputCfg) NumberFormat {
	return cmp.Or(cfg.Number, CurrentLocale().Number).withDefaults()
}

// numericTextFormat is a field's text and the format it is written in.
type numericTextFormat struct {
	text   string
	format NumberFormat
}

// numericTextInFormat sets cfg.Text to what the field shows in format.
//
// The app owns Text, so it still holds "1,500" after a switch from
// English to German. Read as German that is 1.5, and leaving the field
// would commit it without a key typed (#1552). So the window remembers
// the format that was in use when the app first gave a text. While the
// app keeps that text, the field shows it converted. A new text, also
// one from an edit, is in the format of that moment.
//
// A text the field has not shown before is taken to be in format.
func numericTextInFormat(w *Window, cfgID string, cfg *NumericInputCfg, format NumberFormat) {
	if cfgID == "" {
		// No ID and no focus, but the wheel and the step buttons still
		// read the text.
		cfgID = w.EffID(w.autoLeaf("numerictext"))
	}
	sm := StateMap[string, numericTextFormat](w, nsNumericText, capNumericText)
	written, ok := sm.Get(cfgID)
	if !ok || written.text != cfg.Text {
		sm.Set(cfgID, numericTextFormat{text: cfg.Text, format: format})
		return
	}
	if written.format == format || cfg.Text == "" {
		return
	}
	mc := numericModeCfgFromInput(*cfg)
	value, ok := numericModeParseValue(cfg.Text, cfg.Decimals, written.format, mc)
	if !ok {
		// Text that is not a number, such as a half-typed one, gives way
		// to the committed value, as it does on commit.
		value, ok = cfg.Value.Value()
		if !ok || !numericValueUsable(value) {
			return
		}
	}
	// An edit can give the very text the app still holds. That text is in
	// format now, and only the callbacks can tell.
	edited := numericTextFormat{text: cfg.Text, format: format}
	cfg.OnTextChanged = numericTextEdited(cfgID, edited, cfg.OnTextChanged)
	cfg.OnValueCommit = numericValueEdited(cfgID, edited, cfg.OnValueCommit)
	cfg.Text = numericModeFormatValue(value, cfg.Decimals, format, mc)
}

// numericTextEdited returns next, which first remembers the format of a
// text equal to edited.text.
func numericTextEdited(
	cfgID string, edited numericTextFormat, next func(string, EventCtx),
) func(string, EventCtx) {
	if next == nil {
		return nil
	}
	return func(text string, ctx EventCtx) {
		edited.remember(ctx.Window, cfgID, text)
		next(text, ctx)
	}
}

// numericValueEdited is numericTextEdited for a commit or a step.
func numericValueEdited(
	cfgID string, edited numericTextFormat, next func(Opt[float64], string, EventCtx),
) func(Opt[float64], string, EventCtx) {
	if next == nil {
		return nil
	}
	return func(value Opt[float64], text string, ctx EventCtx) {
		edited.remember(ctx.Window, cfgID, text)
		next(value, text, ctx)
	}
}

func (f numericTextFormat) remember(w *Window, cfgID, text string) {
	if text == f.text {
		StateMap[string, numericTextFormat](w, nsNumericText, capNumericText).Set(cfgID, f)
	}
}
