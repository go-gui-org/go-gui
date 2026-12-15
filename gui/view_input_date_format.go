package gui

import (
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui/internal/datefmt"
)

// inputDateFormat resolves the one format the field shows, masks and
// parses with. Every read goes through here so display, mask, parse
// and placeholder cannot drift apart; the padded form is what all four
// want, because a masked field always has both digits (issue #578).
func inputDateFormat(cfg *InputDateCfg) string {
	if cfg.DateFormat != "" {
		return datefmt.Pad(cfg.DateFormat)
	}
	return datefmt.Pad(activeLocaleShared().Date.ShortDate)
}

// requireDateFormat panics on a DateFormat the masked numeric field
// cannot honour. A month name renders but cannot be typed back, a
// 2-digit year and a time token display one thing and parse another
// (datefmt.Parse only reads YYYY, MM, M, DD, D), and a format with
// no date token at all masks to a row of literals, so each produces a
// field that looks right and refuses every keystroke. Fail at
// construction instead, the way RequireID does (issue #578).
func requireDateFormat(widget, format string) {
	if format == "" {
		return
	}
	if strings.Contains(format, "MMM") {
		panic("gui: " + widget + " DateFormat " + strconv.Quote(format) +
			" uses a month-name token; the field masks digits only")
	}
	if strings.Contains(format, "YY") &&
		!strings.Contains(format, "YYYY") {
		panic("gui: " + widget + " DateFormat " + strconv.Quote(format) +
			" uses a 2-digit year; spell YYYY")
	}
	if strings.Contains(format, "HH") ||
		strings.Contains(format, "mm") ||
		strings.Contains(format, "ss") {
		panic("gui: " + widget + " DateFormat " + strconv.Quote(format) +
			" uses a time token; the field is date-only")
	}
	padded := datefmt.Pad(format)
	if !strings.Contains(padded, "YYYY") &&
		!strings.Contains(padded, "MM") &&
		!strings.Contains(padded, "DD") {
		panic("gui: " + widget + " DateFormat " + strconv.Quote(format) +
			" has no YYYY, MM or DD token")
	}
}
