package gui

import "testing"

// The app-default theme used to be published as &ThemeDark — a pointer
// into an exported, mutable package var. currentDefaultThemeRef hands
// that pointer to callers and promises nothing writes through it, so an
// app assigning gui.ThemeDark = someTheme rewrote a theme other
// goroutines were mid-read on. It publishes a copy now.
func TestDefaultThemeDoesNotAliasThemeDark(t *testing.T) {
	defaultThemeMu.RLock()
	published := defaultTheme
	defaultThemeMu.RUnlock()
	if published == &ThemeDark {
		t.Error("defaultTheme points at the exported ThemeDark var; " +
			"assigning gui.ThemeDark would write through a pointer " +
			"readers hold")
	}
	if ref := currentDefaultThemeRef(); ref == &ThemeDark {
		t.Error("currentDefaultThemeRef returned &ThemeDark")
	}
}

// BenchmarkInstallThemeSteadyState measures the frame path's no-op:
// one window whose theme is already installed. It answered that
// question by copying the whole ~12 KB Theme out of the window first,
// at 705 ns/op; by reference it is the atomic load it should always
// have been.
func BenchmarkInstallThemeSteadyState(b *testing.B) {
	w := &Window{}
	w.installTheme()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		w.installTheme()
	}
}
