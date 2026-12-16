// Package textfold matches text without regard to upper and lower case,
// for a query the user types. The data grid's filters, the in-window file
// browser, Combobox, CommandPalette and Select's type-ahead all use it, so
// a letter outside A–Z is found the same way everywhere (#1542).
//
// Fold the query once, then test each text as it is. The tests allocate
// nothing, so they can run on every row for every key typed.
package textfold

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Rune returns the form of r that all its case variants share. It is small
// enough to be inlined, so ASCII, the common case, costs no call.
func Rune(r rune) rune {
	if r >= utf8.RuneSelf {
		return wide(r)
	}
	if 'A' <= r && r <= 'Z' {
		r |= 0x20
	}
	return r
}

// wide is Rune beyond ASCII. Going through the upper case joins variants
// that unicode.ToLower keeps apart: the two lower-case Greek sigmas, and
// the Turkish letters İ, I, ı and i.
func wide(r rune) rune {
	return unicode.ToLower(unicode.ToUpper(r))
}

// Fold returns the query s in the form that the tests below expect.
func Fold(s string) string {
	return strings.Map(Rune, s)
}

// Contains reports whether s contains the folded query q.
func Contains(s, q string) bool {
	if q == "" {
		return true
	}
	first, _ := utf8.DecodeRuneInString(q)
	for i := 0; i < len(s); {
		r, n := rune(s[i]), 1
		if r >= utf8.RuneSelf {
			r, n = utf8.DecodeRuneInString(s[i:])
		}
		if Rune(r) == first && HasPrefix(s[i:], q) {
			return true
		}
		i += n
	}
	return false
}

// Equal reports whether s is the folded query q.
func Equal(s, q string) bool {
	rest, ok := cutPrefix(s, q)
	return ok && rest == ""
}

// HasPrefix reports whether s starts with the folded query q.
func HasPrefix(s, q string) bool {
	_, ok := cutPrefix(s, q)
	return ok
}

// HasSuffix reports whether s ends with the folded query q.
func HasSuffix(s, q string) bool {
	for q != "" {
		if s == "" {
			return false
		}
		rs, n := utf8.DecodeLastRuneInString(s)
		rq, m := utf8.DecodeLastRuneInString(q)
		if Rune(rs) != rq {
			return false
		}
		s, q = s[:len(s)-n], q[:len(q)-m]
	}
	return true
}

// cutPrefix returns what follows q in s. Letters are compared one by one,
// not by position: a letter and its folded form can differ in length.
func cutPrefix(s, q string) (string, bool) {
	for q != "" {
		if s == "" {
			return "", false
		}
		rs, n := utf8.DecodeRuneInString(s)
		rq, m := utf8.DecodeRuneInString(q)
		if Rune(rs) != rq {
			return "", false
		}
		s, q = s[n:], q[m:]
	}
	return s, true
}
