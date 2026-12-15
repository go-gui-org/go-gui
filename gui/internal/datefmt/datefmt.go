// Package datefmt reads and rewrites date formats in the locale token
// language: YYYY, YY, MMMM, MMM, MM, M, DD, D, HH, mm, ss and the
// literal text between them. gui formats dates with these tokens
// (Locale.FormatDate, InputDate); gui/datagrid shows, filters and reads
// date columns with them. Both use this package, so a format means
// the same thing everywhere. It is internal on purpose: it has no
// public API, and apps that hold their own rows format and parse
// dates their own way.
package datefmt

import (
	"errors"
	"strings"
	"time"
)

// Pad promotes M→MM, D→DD in a date format, so the date shows
// with leading zeros.
// Month-name tokens are sheltered first so MMMM never gains
// digits.
func Pad(format string) string {
	r := strings.ReplaceAll(format, "MMMM", "\x01")
	r = strings.ReplaceAll(r, "MMM", "\x02")
	if !strings.Contains(r, "MM") {
		r = strings.ReplaceAll(r, "M", "MM")
	}
	if !strings.Contains(r, "DD") {
		r = strings.ReplaceAll(r, "D", "DD")
	}
	r = strings.ReplaceAll(r, "\x01", "MMMM")
	r = strings.ReplaceAll(r, "\x02", "MMM")
	return r
}

// Unpad turns MM into M and DD into D in a date format, so the date
// shows without leading zeros. Month names (MMM, MMMM) stay as they
// are.
func Unpad(format string) string {
	r := strings.ReplaceAll(format, "MMMM", "\x01")
	r = strings.ReplaceAll(r, "MMM", "\x02")
	r = strings.ReplaceAll(r, "MM", "M")
	r = strings.ReplaceAll(r, "DD", "D")
	r = strings.ReplaceAll(r, "\x01", "MMMM")
	r = strings.ReplaceAll(r, "\x02", "MMM")
	return r
}

// MaskPattern converts a numeric date format to a mask
// pattern: YYYY→9999, MM→99, DD→99, separators pass through.
// Month-name formats have no fixed-width digit mask; the names
// pass through as literals. Masked fields take numeric formats
// only (gui's requireDateFormat enforces that); this stays total
// so previews and tests never corrupt the names.
func MaskPattern(format string) string {
	r := Pad(format)
	r = strings.ReplaceAll(r, "MMMM", "\x01")
	r = strings.ReplaceAll(r, "MMM", "\x02")
	r = strings.ReplaceAll(r, "YYYY", "9999")
	r = strings.ReplaceAll(r, "MM", "99")
	r = strings.ReplaceAll(r, "DD", "99")
	r = strings.ReplaceAll(r, "\x01", "MMMM")
	r = strings.ReplaceAll(r, "\x02", "MMM")
	return r
}

// Parse parses a date string using locale format tokens.
// Converts locale tokens (YYYY or YY, MM, M, DD, D, HH, mm, ss)
// to a Go reference-time layout and parses. Month names (MMM,
// MMMM) have no fixed parse: they return an explicit error
// instead of a wrong date.
func Parse(text, format string) (time.Time, error) {
	if strings.Contains(format, "MMM") {
		return time.Time{}, errors.New(
			"Parse: month-name formats do not parse")
	}
	layout := format
	layout = strings.ReplaceAll(layout, "YYYY", "2006")
	layout = strings.ReplaceAll(layout, "YY", "06")
	if strings.Contains(layout, "MM") {
		layout = strings.ReplaceAll(layout, "MM", "01")
	} else {
		layout = strings.ReplaceAll(layout, "M", "1")
	}
	if strings.Contains(layout, "DD") {
		layout = strings.ReplaceAll(layout, "DD", "02")
	} else {
		layout = strings.ReplaceAll(layout, "D", "2")
	}
	layout = strings.ReplaceAll(layout, "HH", "15")
	layout = strings.ReplaceAll(layout, "mm", "04")
	layout = strings.ReplaceAll(layout, "ss", "05")
	return time.Parse(layout, text)
}
