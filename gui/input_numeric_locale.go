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

// numericTextInFormat returns cfg.Text as the field shows it in format.
//
// The app owns Text, so it still holds "1,500" after a switch from
// English to German. Read as German that is 1.5, and leaving the field
// would commit it without a key typed (#1552). So the window remembers
// the format that was in use when the app first gave a text. While the
// app keeps that text, the field shows it converted. A new text, also
// one from an edit, is in the format of that moment.
//
// A text the field has not shown before is taken to be in format.
func numericTextInFormat(w *Window, cfgID string, cfg *NumericInputCfg, format NumberFormat) string {
	if cfgID == "" {
		return cfg.Text
	}
	sm := StateMap[string, numericTextFormat](w, nsNumericText, capNumericText)
	written, ok := sm.Get(cfgID)
	if !ok || written.text != cfg.Text {
		sm.Set(cfgID, numericTextFormat{text: cfg.Text, format: format})
		return cfg.Text
	}
	if written.format == format || cfg.Text == "" {
		return cfg.Text
	}
	mc := numericModeCfgFromInput(*cfg)
	value, ok := numericModeParseValue(cfg.Text, cfg.Decimals, written.format, mc)
	if !ok {
		// Text that is not a number, such as a half-typed one, gives way
		// to the committed value, as it does on commit.
		value, ok = cfg.Value.Value()
		if !ok || !numericValueUsable(value) {
			return cfg.Text
		}
	}
	return numericModeFormatValue(value, cfg.Decimals, format, mc)
}
