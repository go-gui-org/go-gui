package textfold

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestMatch(t *testing.T) {
	t.Parallel()
	const contains, equal, prefix, suffix = 1, 2, 4, 8
	for _, c := range []struct {
		s, query string
		want     int
	}{
		{"Hello World", "WORLD", contains | suffix},
		{"Hello World", "hello", contains | prefix},
		{"Hello World", "lo w", contains},
		{"Hello World", "hello world", contains | equal | prefix | suffix},
		{"Hello", "hello!", 0},
		{"Hello", "xyz", 0},
		{"anything", "", contains | prefix | suffix},
		{"", "", contains | equal | prefix | suffix},
		{"", "a", 0},
		// The neighbours of A and Z are not letters.
		{"@", "`", 0},
		{"[", "{", 0},
		// The start of a match that fails must not hide the next one.
		{"aab", "ab", contains | suffix},
		{"ÄÄB", "äb", contains | suffix},

		{"Äpfel", "äp", contains | prefix},
		{"Äpfel", "ÄP", contains | prefix},
		{"äpfel", "Äpfel", contains | equal | prefix | suffix},
		{"Rote Äpfel", "äpfel", contains | suffix},
		{"CAFÉ", "café", contains | equal | prefix | suffix},
		{"Москва", "МОСК", contains | prefix},
		// Accents count: an A is not an Ä.
		{"Äpfel", "ap", 0},
		{"Apfel", "äp", 0},

		// A sigma is written ς at the end of a word and σ elsewhere.
		{"ΟΔΟΣ", "οδος", contains | equal | prefix | suffix},
		{"οδος", "ΟΔΟΣ", contains | equal | prefix | suffix},
		// Turkish has four letters where English has I and i.
		{"İstanbul", "istanbul", contains | equal | prefix | suffix},
		{"ISPARTA", "ısparta", contains | equal | prefix | suffix},
		{"Straße", "STRAẞE", contains | equal | prefix | suffix},
		// Ⱥ has two bytes and its lower case three.
		{"xȺ", "ⱥ", contains | suffix},

		// Letters, not bytes: 所 has the first byte of 打 and the others
		// of 开.
		{"打开", "所", 0},
		{"打开", "开", contains | suffix},
		// Broken UTF-8 is compared, and ends.
		{"a\xffb", "\xffb", contains | suffix},
		{"a\xff", "b", 0},
	} {
		q := Fold(c.query)
		got := 0
		for _, f := range []struct {
			bit int
			fn  func(s, q string) bool
		}{{contains, Contains}, {equal, Equal}, {prefix, HasPrefix}, {suffix, HasSuffix}} {
			if f.fn(c.s, q) {
				got |= f.bit
			}
		}
		if got != c.want {
			t.Errorf("%q with query %q: contains/equal/prefix/suffix bits = %04b, want %04b", c.s, c.query, got, c.want)
		}
	}
}

// All case variants of a letter fold to one form, which folds to itself.
// The exceptions are three pairs of rare lower-case characters that look
// alike and have no upper case of one character to join them.
func TestRuneJoinsCaseVariants(t *testing.T) {
	t.Parallel()
	apart := map[rune]rune{
		0x0390: 0x1FD3, 0x1FD3: 0x0390,
		0x03B0: 0x1FE3, 0x1FE3: 0x03B0,
		0xFB05: 0xFB06, 0xFB06: 0xFB05,
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		f := Rune(r)
		if Rune(f) != f {
			t.Errorf("%U folds to %U, which folds to %U", r, f, Rune(f))
		}
		for _, v := range []rune{unicode.SimpleFold(r), unicode.ToLower(r), unicode.ToUpper(r), unicode.ToTitle(r)} {
			if Rune(v) != f && apart[r] != v {
				t.Errorf("%U folds to %U, its variant %U to %U", r, f, v, Rune(v))
			}
		}
	}
}

func FuzzMatch(f *testing.F) {
	f.Add("Hello World", "WORLD")
	f.Add("Äpfel", "äp")
	f.Add("xȺ", "ⱥ")
	f.Add("a\xffb", "\xff")
	f.Fuzz(func(t *testing.T, s, query string) {
		q := Fold(query)
		if Fold(q) != q {
			t.Fatalf("folding %q twice gives another query", query)
		}
		if !utf8.ValidString(s) || !utf8.ValidString(query) {
			Contains(s, q)
			Equal(s, q)
			HasSuffix(s, q)
			return
		}
		folded := Fold(s)
		for _, c := range []struct {
			name      string
			got, want bool
		}{
			{"Contains", Contains(s, q), strings.Contains(folded, q)},
			{"Equal", Equal(s, q), folded == q},
			{"HasPrefix", HasPrefix(s, q), strings.HasPrefix(folded, q)},
			{"HasSuffix", HasSuffix(s, q), strings.HasSuffix(folded, q)},
		} {
			if c.got != c.want {
				t.Errorf("%s(%q, %q) = %v, want %v", c.name, s, q, c.got, c.want)
			}
		}
	})
}

func TestMatchAllocatesNothing(t *testing.T) {
	q := Fold("ÄPFEL")
	if n := testing.AllocsPerRun(100, func() {
		Contains("Der Fuchs springt über Äpfel", q)
		Equal("Äpfel", q)
		HasPrefix("Äpfel", q)
		HasSuffix("Rote Äpfel", q)
	}); n != 0 {
		t.Errorf("%v allocations, want 0", n)
	}
}

func BenchmarkContains(b *testing.B) {
	for _, c := range []struct{ name, s, q string }{
		{"ascii_miss", "The quick brown Fox jumps over it", "zebra"},
		{"ascii_hit", "The quick brown Fox jumps over it", "over"},
		{"umlaut_hit", "Der schnelle Fuchs springt über Äpfel", "äpfel"},
		{"cyrillic_miss", "Съешь же ещё этих мягких булок", "чаю"},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Contains(c.s, c.q)
			}
		})
	}
}
