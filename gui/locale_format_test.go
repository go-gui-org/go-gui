package gui

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLocaleFormatDate(t *testing.T) {
	tests := []struct {
		name   string
		locale Locale
		date   time.Time
		format string
		want   string
	}{
		{"short", LocaleEnUS,
			time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			"M/D/YYYY", "3/15/2025"},
		{"long_month", LocaleEnUS,
			time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			"MMMM D, YYYY", "March 15, 2025"},
		{"short_month", LocaleEnUS,
			time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
			"MMM YYYY", "Dec 2025"},
		{"german", LocaleDeDE,
			time.Date(2025, 3, 5, 0, 0, 0, 0, time.UTC),
			"D. MMMM YYYY", "5. M\u00E4rz 2025"},
		{"datetime", LocaleEnUS,
			time.Date(2025, 1, 2, 14, 5, 9, 0, time.UTC),
			"YYYY-MM-DD HH:mm:ss", "2025-01-02 14:05:09"},
		{"year_padded", LocaleEnUS,
			time.Date(42, 1, 2, 0, 0, 0, 0, time.UTC),
			"YYYY-MM-DD", "0042-01-02"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.locale.FormatDate(tt.date, tt.format)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A Locale that SetLocale never filled must not print a blank month
// name. The fallback is the en-US name, for each name on its own.
func TestLocaleFormatDateUnsetMonthNames(t *testing.T) {
	partial := Locale{MonthsFull: [12]string{2: "maart"}}
	for m := time.January; m <= time.December; m++ {
		day := time.Date(2026, m, 14, 0, 0, 0, 0, time.UTC)
		want := LocaleEnUS.FormatDate(day, "MMMM MMM")
		if got := (Locale{}).FormatDate(day, "MMMM MMM"); got != want {
			t.Errorf("month %d = %q, want %q", m, got, want)
		}
		if m == time.March {
			want = "maart Mar"
		}
		if got := partial.FormatDate(day, "MMMM MMM"); got != want {
			t.Errorf("partial list, month %d = %q, want %q", m, got, want)
		}
	}
}

func TestLocaleFormatInt(t *testing.T) {
	en := LocaleEnUS
	if got := en.FormatInt(1234567); got != "1,234,567" {
		t.Fatalf("got %q", got)
	}
	if got := en.FormatInt(-1234567); got != "-1,234,567" {
		t.Fatalf("got %q", got)
	}
	if got := en.FormatInt(999); got != "999" {
		t.Fatalf("got %q", got)
	}
	in := LocaleEnUS
	in.Number.GroupSizes = [2]int{3, 2}
	if got := in.FormatInt(12345678); got != "1,23,45,678" {
		t.Fatalf("got %q", got)
	}
	// A multi-byte separator must survive intact: reversing the
	// output byte by byte would scramble its UTF-8 encoding.
	fr := LocaleEnUS
	fr.Number.GroupSep = ' '
	fr.Number.MinusSign = '−'
	if got := fr.FormatInt(-1234567); got != "−1 234 567" {
		t.Fatalf("got %q", got)
	}
	if got := strings.ReplaceAll(en.FormatInt(math.MinInt), ",", ""); got != strconv.Itoa(math.MinInt) {
		t.Fatalf("smallest int: got %q", got)
	}
	if got := (Locale{}).FormatInt(-1234567); got != "-1,234,567" {
		t.Fatalf("unset symbols: got %q, want the en-US ones", got)
	}
}

// A whole number and a decimal one take the same symbols. A JSON locale
// that sets only its decimal separator to "," has "," for both: neither
// is grouped, because "12,345" would read as a decimal number.
func TestLocaleFormatIntMatchesFormatNumber(t *testing.T) {
	l, err := LocaleParse(`{"id": "x", "number": {"decimal_sep": ","}}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := l.FormatInt(12345); got != "12345" {
		t.Errorf("FormatInt = %q, want 12345", got)
	}
	if got := l.FormatNumber(12345.5, 2, 2); got != "12345,50" {
		t.Errorf("FormatNumber = %q, want 12345,50", got)
	}
	for _, loc := range []Locale{l, LocaleEnUS, LocaleDeDE, LocaleFrFR, LocaleArSA, {}} {
		for _, v := range []int{0, 7, -999, 1000, -1234567} {
			if i, f := loc.FormatInt(v), loc.FormatNumber(float64(v), 0, 0); i != f {
				t.Errorf("%s: FormatInt(%d) = %q, FormatNumber = %q", loc.ID, v, i, f)
			}
		}
	}
}

func TestLocaleT(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })

	SetLocale(Locale{}.WithTranslations(map[string]string{
		"greeting": "hello",
	}))
	if got := CurrentLocale().T("greeting"); got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
	if got := CurrentLocale().T("missing"); got != "missing" {
		t.Fatalf("got %q, want missing", got)
	}
}

// Views look up a text per label per frame. Reading the app's locale must
// not copy its translations on each lookup.
func TestLocaleTDoesNotAllocate(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	SetLocale(Locale{}.WithTranslations(map[string]string{"k": "v"}))
	if got := testing.AllocsPerRun(100, func() {
		_ = CurrentLocale().T("k")
	}); got != 0 {
		t.Errorf("allocs = %v, want 0", got)
	}
}

func TestLocaleFormatNumber(t *testing.T) {
	indian := LocaleEnUS
	indian.Number.GroupSizes = [2]int{3, 2}
	// A multi-byte group separator and minus sign must survive intact.
	thin := LocaleEnUS
	thin.Number.GroupSep = '\u202f' // 3 bytes in UTF-8
	thin.Number.MinusSign = '−'
	// A hand-built Locale with zero runes falls back to en-US symbols,
	// the same as NumericInput, instead of writing NUL bytes.
	zero := Locale{}
	// A group separator equal to the decimal separator would make the
	// output ambiguous, so grouping is dropped.
	clash := LocaleEnUS
	clash.Number.GroupSep = '.'
	badSizes := LocaleEnUS
	badSizes.Number.GroupSizes = [2]int{0, -2}

	tests := []struct {
		name     string
		loc      Locale
		v        float64
		decimals int
		want     string
	}{
		{"en", LocaleEnUS, 1234567.891, 2, "1,234,567.89"},
		{"de", LocaleDeDE, 1234567.891, 2, "1.234.567,89"},
		{"fr nbsp", LocaleFrFR, 1234.5, 1, "1 234,5"},
		{"no decimals rounds", LocaleEnUS, 1234.6, 0, "1,235"},
		// An exact binary tie rounds to even, as strconv and
		// NumericInput do, so a label and an input agree.
		{"tie rounds to even", LocaleEnUS, 2.5, 0, "2"},
		{"tie rounds to even up", LocaleEnUS, 3.5, 0, "4"},
		{"short int", LocaleEnUS, 999, 2, "999.00"},
		{"zero", LocaleEnUS, 0, 2, "0.00"},
		{"negative", LocaleEnUS, -1234.5, 2, "-1,234.50"},
		{"negative rounds to zero", LocaleEnUS, -0.001, 2, "0.00"},
		{"negative zero", LocaleEnUS, math.Copysign(0, -1), 0, "0"},
		{"indian grouping", indian, 12345678, 0, "1,23,45,678"},
		{"multi-byte runes", thin, -1234567, 0, "−1\u202f234\u202f567"},
		{"zero runes", zero, -1234.5, 1, "-1,234.5"},
		{"sep clash", clash, 1234.5, 1, "1234.5"},
		{"negative decimals", LocaleEnUS, 12.6, -1, "13"},
		{"decimals clamp", LocaleEnUS, 1, 25, "1." + strings.Repeat("0", 20)},
		// The largest finite value overflows the stack buffers; the
		// result must still be exact and grouped.
		{"max float", LocaleEnUS, math.MaxFloat64, 20, maxFloatGrouped + "." + strings.Repeat("0", 20)},
		{"bad sizes fall back to 3", badSizes, 1234567, 0, "1,234,567"},
		{"NaN", LocaleEnUS, math.NaN(), 2, "NaN"},
		{"+Inf", LocaleEnUS, math.Inf(1), 2, "+Inf"},
		{"-Inf", LocaleEnUS, math.Inf(-1), 2, "-Inf"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.FormatNumber(tt.v, tt.decimals, tt.decimals); got != tt.want {
				t.Fatalf("FormatNumber(%v, %d, %[2]d) = %q, want %q",
					tt.v, tt.decimals, got, tt.want)
			}
		})
	}
}

// Between the two limits, only trailing zeros go.
func TestLocaleFormatNumberDecimalRange(t *testing.T) {
	for _, tt := range []struct {
		v                        float64
		minDecimals, maxDecimals int
		want                     string
	}{
		{1234.5, 0, 4, "1.234,5"},
		{1234, 0, 4, "1.234"},
		{1200, 0, 0, "1.200"},
		{0, 0, 4, "0"},
		{1.23456789, 0, 4, "1,2346"},
		{1.10, 0, 4, "1,1"},
		{1.05, 0, 4, "1,05"},
		{0.1 + 0.2, 0, 4, "0,3"},
		{1.5, 2, 4, "1,50"},
		{1.23456, 2, 4, "1,2346"},
		{-0.00001, 0, 4, "0"},
		{-0.00001, 2, 4, "0,00"},
		{-1000.10, 0, 4, "-1.000,1"},
		// The minimum counts for both when it is the larger one.
		{1.239, 2, 0, "1,24"},
		{1, 2, -5, "1,00"},
		{12.6, -3, -1, "13"},
		{1, 25, 30, "1," + strings.Repeat("0", 20)},
		{1.5, 0, 25, "1,5"},
	} {
		if got := LocaleDeDE.FormatNumber(tt.v, tt.minDecimals, tt.maxDecimals); got != tt.want {
			t.Errorf("FormatNumber(%v, %d, %d) = %q, want %q",
				tt.v, tt.minDecimals, tt.maxDecimals, got, tt.want)
		}
	}
}

func TestLocaleFormatCurrency(t *testing.T) {
	noDecimals := LocaleEnUS
	noDecimals.Currency.Decimals = 0
	noSymbol := LocaleEnUS
	noSymbol.Currency.Symbol = ""
	noSymbol.Currency.Spacing = true
	spacedPrefix := LocaleEnUS
	spacedPrefix.Currency.Spacing = true
	unspacedSuffix := LocaleDeDE
	unspacedSuffix.Currency.Spacing = false
	badPosition := LocaleEnUS
	badPosition.Currency.Position = NumericAffixPosition(9)

	tests := []struct {
		name string
		loc  Locale
		v    float64
		want string
	}{
		{"en prefix", LocaleEnUS, 1234.5, "$1,234.50"},
		{"en negative", LocaleEnUS, -1234.5, "-$1,234.50"},
		{"de suffix spaced", LocaleDeDE, 1234.5, "1.234,50 €"},
		{"de negative", LocaleDeDE, -1234.5, "-1.234,50 €"},
		{"ar multi-rune symbol", LocaleArSA, 1234.5, "1,234.50 ر.س"},
		{"prefix spaced", spacedPrefix, 5, "$ 5.00"},
		{"zero decimals", noDecimals, 1234.6, "$1,235"},
		{"empty symbol", noSymbol, 5, "5.00"},
		{"bad position is prefix", badPosition, 5, "$5.00"},
		{"suffix unspaced", unspacedSuffix, 5, "5,00€"},
		{"NaN", LocaleEnUS, math.NaN(), "NaN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.FormatCurrency(tt.v); got != tt.want {
				t.Fatalf("FormatCurrency(%v) = %q, want %q",
					tt.v, got, tt.want)
			}
		})
	}
}

// Views call these per label per frame. The result string is the only
// allocation: reading the app's locale copies no data behind it and the
// digits are formatted on the stack.
func TestLocaleFormatNumberCurrencyAllocs(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	SetLocale(LocaleDeDE)
	if got := testing.AllocsPerRun(100, func() {
		_ = CurrentLocale().FormatNumber(-1234567.891, 2, 2)
	}); got != 1 {
		t.Errorf("FormatNumber allocs = %v, want 1", got)
	}
	if got := testing.AllocsPerRun(100, func() {
		_ = CurrentLocale().FormatCurrency(-1234567.891)
	}); got != 1 {
		t.Errorf("FormatCurrency allocs = %v, want 1", got)
	}
	// Groups of 1 with a 3-byte separator put more separator bytes
	// than digits. The builder is sized from the real break count,
	// so it still grows once.
	ones := LocaleDeDE
	ones.Number.GroupSizes = [2]int{1}
	ones.Number.GroupSep = '\u2009' // 3 bytes in UTF-8
	SetLocale(ones)
	if got := testing.AllocsPerRun(100, func() {
		_ = CurrentLocale().FormatCurrency(-1234567891234.5)
	}); got != 1 {
		t.Errorf("FormatCurrency [1] groups allocs = %v, want 1", got)
	}
}

// The data grid formats row, page and match counts each frame. The
// digits go through a stack buffer, so the result is the only
// allocation.
func TestLocaleFormatIntAllocs(t *testing.T) {
	if got := testing.AllocsPerRun(100, func() {
		_ = LocaleEnUS.FormatInt(-1234567)
	}); got != 1 {
		t.Errorf("allocs = %v, want 1", got)
	}
	ones := LocaleEnUS
	ones.Number.GroupSizes = [2]int{1}
	ones.Number.GroupSep = '\u2009' // 3 bytes in UTF-8
	if got := testing.AllocsPerRun(100, func() {
		_ = ones.FormatInt(-1234567891234)
	}); got != 1 {
		t.Errorf("[1] groups allocs = %v, want 1", got)
	}
}

// maxFloatGrouped is math.MaxFloat64's integer digits in en-US
// grouping, built from strconv so the test does not restate 309
// digits by hand.
var maxFloatGrouped = func() string {
	digits := strconv.FormatFloat(math.MaxFloat64, 'f', 0, 64)
	var sb strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			sb.WriteByte(',')
		}
		sb.WriteRune(d)
	}
	return sb.String()
}()
