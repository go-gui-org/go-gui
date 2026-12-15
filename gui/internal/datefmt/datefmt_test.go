package datefmt

import (
	"testing"
	"time"
)

func TestPad(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in, want string
	}{
		{"M/D/YYYY", "M/D/YYYY", "MM/DD/YYYY"},
		{"D.M.YYYY", "D.M.YYYY", "DD.MM.YYYY"},
		{"DD/MM/YYYY", "DD/MM/YYYY", "DD/MM/YYYY"},
		{"YYYY/M/D", "YYYY/M/D", "YYYY/MM/DD"},
		{"YYYY-M-D", "YYYY-M-D", "YYYY-MM-DD"},
		{"YYYY.M.D", "YYYY.M.D", "YYYY.MM.DD"},
		// Month-name tokens must not gain digits or be doubled.
		{"MMMM D, YYYY", "MMMM D, YYYY", "MMMM DD, YYYY"},
		{"D MMM YYYY", "D MMM YYYY", "DD MMM YYYY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Pad(tt.in)
			if got != tt.want {
				t.Errorf("Pad(%q) = %q, want %q",
					tt.in, got, tt.want)
			}
		})
	}
}

func TestUnpad(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"M/D/YYYY", "M/D/YYYY"},
		{"DD.MM.YYYY", "D.M.YYYY"},
		{"YYYY-MM-DD", "YYYY-M-D"},
		// Month-name tokens must not lose letters.
		{"DD MMMM YYYY", "D MMMM YYYY"},
		{"MMM DD, YYYY", "MMM D, YYYY"},
	}
	for _, tt := range tests {
		if got := Unpad(tt.in); got != tt.want {
			t.Errorf("Unpad(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestMaskPattern(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in, want string
	}{
		{"M/D/YYYY", "M/D/YYYY", "99/99/9999"},
		{"D.M.YYYY", "D.M.YYYY", "99.99.9999"},
		{"DD/MM/YYYY", "DD/MM/YYYY", "99/99/9999"},
		{"YYYY/M/D", "YYYY/M/D", "9999/99/99"},
		{"YYYY-M-D", "YYYY-M-D", "9999-99-99"},
		{"YYYY.M.D", "YYYY.M.D", "9999.99.99"},
		// Month names pass through as literals: masked fields
		// take numeric formats only.
		{"MMMM D, YYYY", "MMMM D, YYYY", "MMMM 99, 9999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := MaskPattern(tt.in)
			if got != tt.want {
				t.Errorf("MaskPattern(%q) = %q, want %q",
					tt.in, got, tt.want)
			}
		})
	}
}

// Parse is the only parse in the date path and had no test
// before issue #578 gave callers control of the format.
func TestParse(t *testing.T) {
	tests := []struct {
		format  string
		text    string
		wantErr bool
		year    int
		month   time.Month
		day     int
	}{
		{"MM/DD/YYYY", "12/24/2026", false, 2026, time.December, 24},
		{"DD.MM.YYYY", "24.12.2026", false, 2026, time.December, 24},
		{"DD/MM/YYYY", "24/12/2026", false, 2026, time.December, 24},
		{"YYYY-MM-DD", "2026-12-24", false, 2026, time.December, 24},
		{"M/D/YYYY", "1/5/2026", false, 2026, time.January, 5},
		{"DD.MM.YY", "24.12.26", false, 2026, time.December, 24},
		{"YYYY-MM-DD HH:mm:ss", "2026-12-24 14:05:09", false, 2026, time.December, 24},
		// The separators must match the format.
		{"DD.MM.YYYY", "24/12/2026", true, 0, 0, 0},
		// A day the month does not have.
		{"DD.MM.YYYY", "31.02.2026", true, 0, 0, 0},
		// Month names format but do not parse.
		{"MMMM D, YYYY", "March 15, 2025", true, 0, 0, 0},
		// A plain format reads the padded spelling too, as the data
		// grid's date filter needs.
		{"D/M/YYYY", "03/04/2023", false, 2023, time.April, 3},
		{"D/M/YYYY", "3/4/2023", false, 2023, time.April, 3},
		// Text after the date is not a date.
		{"D/M/YYYY", "3/4/2023x", true, 0, 0, 0},
		// A 4-digit year format does not read a 2-digit year.
		{"D/M/YYYY", "3/4/23", true, 0, 0, 0},
	}
	for _, tt := range tests {
		got, err := Parse(tt.text, tt.format)
		if tt.wantErr {
			if err == nil {
				t.Errorf("%s / %s: want error, got %v",
					tt.format, tt.text, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s / %s: %v", tt.format, tt.text, err)
			continue
		}
		if got.Year() != tt.year || got.Month() != tt.month ||
			got.Day() != tt.day {
			t.Errorf("%s / %s = %v, want %d-%02d-%02d",
				tt.format, tt.text, got, tt.year, tt.month, tt.day)
		}
	}
}
