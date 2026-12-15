package gui

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// FormatDate formats t by pattern, such as l.Date.ShortDate, with l's
// month names. The pattern tokens are YYYY, MMMM (full month name), MMM
// (short month name), MM and DD (two digits), M, D, HH, mm and ss; all
// other text is copied as it is. A month name that l does not set is
// the English one.
//
// The scan goes left to right once and takes the longest token, so
// MMMM is found before MMM, MM and M, and the letters of a month name
// are never read as tokens.
func (l Locale) FormatDate(t time.Time, pattern string) string {
	var sb strings.Builder
	sb.Grow(len(pattern) + 8)
	for i := 0; i < len(pattern); {
		rest := pattern[i:]
		switch {
		case strings.HasPrefix(rest, "YYYY"):
			appendPadN(&sb, t.Year(), 4)
			i += 4
		case strings.HasPrefix(rest, "MMMM"):
			sb.WriteString(cmp.Or(l.MonthsFull[t.Month()-1], t.Month().String()))
			i += 4
		case strings.HasPrefix(rest, "MMM"):
			sb.WriteString(cmp.Or(l.MonthsShort[t.Month()-1], t.Month().String()[:3]))
			i += 3
		case strings.HasPrefix(rest, "MM"):
			appendPad2(&sb, int(t.Month()))
			i += 2
		case rest[0] == 'M':
			sb.WriteString(strconv.Itoa(int(t.Month())))
			i++
		case strings.HasPrefix(rest, "DD"):
			appendPad2(&sb, t.Day())
			i += 2
		case rest[0] == 'D':
			sb.WriteString(strconv.Itoa(t.Day()))
			i++
		case strings.HasPrefix(rest, "HH"):
			appendPad2(&sb, t.Hour())
			i += 2
		case strings.HasPrefix(rest, "mm"):
			appendPad2(&sb, t.Minute())
			i += 2
		case strings.HasPrefix(rest, "ss"):
			appendPad2(&sb, t.Second())
			i += 2
		default:
			sb.WriteByte(rest[0])
			i++
		}
	}
	return sb.String()
}

// appendPad2 writes v zero-padded to two digits.
func appendPad2(sb *strings.Builder, v int) {
	appendPadN(sb, v, 2)
}

// appendPadN writes v zero-padded to width digits.
func appendPadN(sb *strings.Builder, v, width int) {
	s := strconv.Itoa(v)
	for i := len(s); i < width; i++ {
		sb.WriteByte('0')
	}
	sb.WriteString(s)
}

// FormatInt formats v with l's digit grouping and minus sign: 1234567
// is "1,234,567" in en-US and "1.234.567" in de-DE.
func (l Locale) FormatInt(v int) string {
	// An int has at most 19 digits and a sign, so the buffer always
	// suffices and stays on the stack.
	var buf [20]byte
	digits := strconv.AppendInt(buf[:0], int64(v), 10)
	neg := v < 0
	if neg {
		digits = digits[1:]
	}
	return formatDigits(neg, digits, nil, l.Number, CurrencyFormat{})
}

// groupBreaks appends to dst the offsets in an n-digit integer
// where a group separator goes, rightmost first. The first size is
// the rightmost group, the second every group left of it. An unset
// (or negative) first size is 3; an unset second one repeats the
// first. Callers count the breaks before they size a
// strings.Builder, so the builder grows once even for sizes
// smaller than 3.
func groupBreaks(dst []int, n int, sizes [2]int) []int {
	first, rest := sizes[0], sizes[1]
	if first <= 0 {
		first = 3
	}
	if rest <= 0 {
		rest = first
	}
	for pos := n - first; pos > 0; pos -= rest {
		dst = append(dst, pos)
	}
	return dst
}

// writeGroupedDigits writes the integer digits with sep at each
// offset in breaks (from groupBreaks). It writes left to right,
// which keeps a multi-byte separator's UTF-8 bytes in order;
// reversing a byte buffer would scramble them. A zero sep writes
// the digits with no grouping.
func writeGroupedDigits(sb *strings.Builder, digits []byte, sep rune, breaks []int) {
	if sep == 0 {
		sb.Write(digits)
		return
	}
	prev := 0
	for _, brk := range slices.Backward(breaks) {
		sb.Write(digits[prev:brk])
		sb.WriteRune(sep)
		prev = brk
	}
	sb.Write(digits[prev:])
}

// localeNumberDecimalsMax caps the fraction digits. It matches the
// 0-20 range LocaleParse accepts for currency decimals.
const localeNumberDecimalsMax = 20

// FormatNumber formats v with l's decimal separator, digit grouping and
// minus sign. It rounds to maxDecimals fraction digits and drops
// trailing zeros down to minDecimals of them: (v, 2, 2) always shows
// two, (v, 0, 4) shows up to four. Both are limited to 0-20. When
// minDecimals is the larger one, it counts for both.
//
// An exact tie such as 2.5 rounds to even, the same as NumericInput. A
// value that rounds to zero has no minus sign. NaN and ±Inf come back
// as "NaN", "+Inf" and "-Inf", with no grouping. A number symbol that l
// does not set is the en-US one.
func (l Locale) FormatNumber(v float64, minDecimals, maxDecimals int) string {
	// A zero CurrencyFormat has no symbol: the number alone.
	return formatFloat(v, minDecimals, maxDecimals, l.Number, CurrencyFormat{})
}

// FormatCurrency formats v as an amount in l's currency:
// Currency.Decimals fraction digits, the number rules of FormatNumber,
// and Currency.Symbol before or after the number by Currency.Position.
// Currency.Spacing puts a space between the symbol and the number. The
// minus sign goes first ("-$5.00", "-5,00 €"). An empty Symbol formats
// the number alone.
// exportaudit:keep — documented public API (widget_locale.md).
func (l Locale) FormatCurrency(v float64) string {
	d := l.Currency.Decimals
	return formatFloat(v, d, d, l.Number, l.Currency)
}

// formatFloat is the shared body of FormatNumber and FormatCurrency.
func formatFloat(v float64, minDecimals, maxDecimals int, nf NumberFormat, c CurrencyFormat) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	minDecimals = max(minDecimals, 0)
	maxDecimals = min(max(maxDecimals, minDecimals), localeNumberDecimalsMax)

	// Format the magnitude on the stack. 64 bytes hold any value
	// below about 1e40 with 20 decimals; a larger one spills to
	// the heap.
	var buf [64]byte
	digits := strconv.AppendFloat(buf[:0], math.Abs(v), 'f', maxDecimals, 64)
	// A value that rounds to zero (-0.001 at 2 decimals, or -0)
	// prints without a sign: "-0.00" reads as a real negative.
	neg := v < 0 && slices.ContainsFunc(digits, func(b byte) bool {
		return b >= '1' && b <= '9'
	})
	intDigits, fracDigits := digits, digits[:0]
	if dot := slices.Index(digits, '.'); dot >= 0 {
		intDigits, fracDigits = digits[:dot], digits[dot+1:]
	}
	for len(fracDigits) > minDecimals && fracDigits[len(fracDigits)-1] == '0' {
		fracDigits = fracDigits[:len(fracDigits)-1]
	}
	return formatDigits(neg, intDigits, fracDigits, nf, c)
}

// formatDigits writes a number whose digits are ready, with nf's
// symbols and grouping. Every number the locale formats goes through
// it, so a whole number and a decimal one never disagree. It reads only
// c's Symbol, Position and Spacing; an empty Symbol formats the number
// alone.
func formatDigits(neg bool, intDigits, fracDigits []byte, nf NumberFormat, c CurrencyFormat) string {
	// Zero runes come from a Locale that SetLocale did not fill. Fall
	// back to the en-US symbols, the same as NumericInput, so the
	// output never holds NUL bytes. A group separator equal to the
	// decimal separator would make the text ambiguous, so grouping is
	// off.
	decimalSep := cmp.Or(nf.DecimalSep, '.')
	groupSep := cmp.Or(nf.GroupSep, ',')
	if groupSep == decimalSep {
		groupSep = 0
	}

	// 32 break slots cover any int-sized integer part; a longer one
	// (above about 1e32) spills to the heap, which is rare.
	var breaksBuf [32]int
	var breaks []int
	if groupSep != 0 {
		breaks = groupBreaks(breaksBuf[:0], len(intDigits), nf.GroupSizes)
	}

	affix := c.Symbol
	space := c.Spacing && affix != ""
	var sb strings.Builder
	// Separators, the minus sign and the decimal separator are each
	// at most utf8.UTFMax bytes; +1 is the affix space.
	sb.Grow(len(intDigits) + len(fracDigits) + (len(breaks)+2)*utf8.UTFMax + len(affix) + 1)
	if neg {
		sb.WriteRune(cmp.Or(nf.MinusSign, '-'))
	}
	// Any position other than AffixSuffix is a prefix. A bad value
	// from a hand-built Locale then still shows the symbol, in the
	// zero-value place, instead of dropping it.
	suffix := c.Position == AffixSuffix
	if affix != "" && !suffix {
		sb.WriteString(affix)
		if space {
			sb.WriteByte(' ')
		}
	}
	writeGroupedDigits(&sb, intDigits, groupSep, breaks)
	if len(fracDigits) > 0 {
		sb.WriteRune(decimalSep)
		sb.Write(fracDigits)
	}
	if affix != "" && suffix {
		if space {
			sb.WriteByte(' ')
		}
		sb.WriteString(affix)
	}
	return sb.String()
}
