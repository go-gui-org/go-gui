package gui

import (
	"slices"
	"strings"
	"testing"
)

// filterRecorder is a platform with a working picker. It keeps the
// extensions it was given.
type filterRecorder struct {
	noopNativePlatform
	calls      int
	extensions []string
	defaultExt string
}

func (r *filterRecorder) ShowOpenDialog(_, _ string, extensions []string, _ bool) PlatformDialogResult {
	r.calls++
	r.extensions = extensions
	return PlatformDialogResult{Status: DialogCancel}
}

func (r *filterRecorder) ShowSaveDialog(_, _, _, defaultExt string, extensions []string, _ bool) PlatformDialogResult {
	r.calls++
	r.extensions = extensions
	r.defaultExt = defaultExt
	return PlatformDialogResult{Status: DialogCancel}
}

func extFilters(groups ...[]string) []NativeFileFilter {
	filters := make([]NativeFileFilter, len(groups))
	for i, g := range groups {
		filters[i] = NativeFileFilter{Extensions: g}
	}
	return filters
}

// The picker gets one list for all filters. One filter that takes every
// file must empty that list, or its files stay hidden (#1690).
func TestNativeOpenDialogFilterExtensions(t *testing.T) {
	for _, c := range []struct {
		name    string
		filters []NativeFileFilter
		want    []string
	}{
		{"no filters", nil, nil},
		{"plain", extFilters([]string{"pdf", ".TXT"}), []string{"pdf", "txt"}},
		{"star dot ext", extFilters([]string{"*.pdf", " *.TXT "}), []string{"pdf", "txt"}},
		{"two filters", extFilters([]string{"go"}, []string{"md"}), []string{"go", "md"}},
		{"star", extFilters([]string{"*"}), nil},
		{"star dot star", extFilters([]string{"*.*"}), nil},
		{"star beside an extension", extFilters([]string{"pdf", "*"}), nil},
		{"star in the last filter", extFilters([]string{"go"}, []string{"*"}), nil},
		{"star in the first filter", extFilters([]string{"*"}, []string{"go"}), nil},
		{"filter with no extension", extFilters([]string{"go"}, nil), nil},
		// An empty text is skipped: it does not remove the limit.
		{"empty text in a filter", extFilters([]string{"pdf"}, []string{""}), []string{"pdf"}},
		{"spaces in a filter", extFilters([]string{"pdf"}, []string{"  "}), []string{"pdf"}},
		{"dots in a filter", extFilters([]string{"pdf"}, []string{".."}), []string{"pdf"}},
		{"only empty text", extFilters([]string{""}), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := &filterRecorder{}
			w := &Window{}
			w.nativePlatform = p
			nativeOpenDialogImpl(w, NativeOpenDialogCfg{Filters: c.filters}, false)
			if p.calls != 1 || !slices.Equal(p.extensions, c.want) {
				t.Fatalf("picker calls = %d, extensions = %q, want %q", p.calls, p.extensions, c.want)
			}
		})
	}
}

func TestNativeSaveDialogFilterExtensions(t *testing.T) {
	for _, c := range []struct {
		name    string
		filters []NativeFileFilter
		want    []string
	}{
		{"no filters", nil, []string{"json"}},
		{"another extension", extFilters([]string{"txt"}), []string{"txt", "json"}},
		// The default extension must not limit the dialog again.
		{"star", extFilters([]string{"*"}), nil},
		{"json and star", extFilters([]string{"json"}, []string{"*.*"}), nil},
		{"filter with no extension", extFilters(nil), nil},
		{"empty text in a filter", extFilters([]string{""}), []string{"json"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := &filterRecorder{}
			w := &Window{}
			w.nativePlatform = p
			nativeSaveDialogImpl(w, NativeSaveDialogCfg{Filters: c.filters, DefaultExtension: "json"}, false)
			if p.calls != 1 || !slices.Equal(p.extensions, c.want) || p.defaultExt != "json" {
				t.Fatalf("picker calls = %d, extensions = %q, want %q; default = %q",
					p.calls, p.extensions, c.want, p.defaultExt)
			}
		})
	}
}

// Text that is no extension and no catch-all still reports. The message
// names the text the app wrote, and a wildcard does not hide the error.
func TestNativeDialogInvalidFilterExtension(t *testing.T) {
	for _, raw := range []string{"a*b", "*pdf", "*.", "*..", "*..pdf", "*. pdf", "**", "*.*.pdf", "tar.gz", "*.tar.gz", "*.p?f"} {
		for _, exts := range [][]string{{raw}, {"*", raw}} {
			p := &filterRecorder{}
			w := &Window{}
			w.nativePlatform = p
			var got NativeDialogResult
			nativeOpenDialogImpl(w, NativeOpenDialogCfg{
				Filters: extFilters(exts),
				OnDone:  func(r NativeDialogResult, _ *Window) { got = r },
			}, false)
			if p.calls != 0 || got.ErrorCode != "invalid_cfg" || !strings.HasSuffix(got.ErrorMessage, ": "+raw) {
				t.Errorf("%q: picker calls = %d, result = %+v", exts, p.calls, got)
			}
		}
	}
}

// DefaultExtension is one extension that is added to a name, so a
// wildcard has no meaning there.
func TestNativeSaveDialogWildcardDefaultExtension(t *testing.T) {
	for _, raw := range []string{"*", "*.*", "*.txt"} {
		p := &filterRecorder{}
		w := &Window{}
		w.nativePlatform = p
		var got NativeDialogResult
		nativeSaveDialogImpl(w, NativeSaveDialogCfg{
			Filters:          extFilters([]string{"*"}),
			DefaultExtension: raw,
			OnDone:           func(r NativeDialogResult, _ *Window) { got = r },
		}, false)
		if p.calls != 0 || got.ErrorCode != "invalid_cfg" {
			t.Errorf("%q: picker calls = %d, result = %+v", raw, p.calls, got)
		}
	}
}

// The in-window browser keeps the filters apart: the first one limits the
// list, and the wildcard filter shows every file.
func TestFileBrowserWildcardFilter(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil,
		NativeFileFilter{Name: "Text", Extensions: []string{"*.txt"}},
		NativeFileFilter{Name: "All files", Extensions: []string{"*"}})
	if names := fbEntryNames(w); !slices.Equal(names, []string{"..", "sub", "a.txt"}) {
		t.Fatalf("entries under *.txt = %q", names)
	}
	fileBrowserFilterSelected([]string{"1"}, EventCtx{Window: w})
	if names := fbEntryNames(w); !slices.Equal(names, []string{"..", "sub", "a.txt", "b.md"}) {
		t.Fatalf("entries under * = %q", names)
	}
}

// The select adds its own "All files" only when no app filter is that
// choice already.
func TestFileBrowserTypeSelectOneAllFiles(t *testing.T) {
	text := NativeFileFilter{Name: "Text", Extensions: []string{"txt"}}
	for _, c := range []struct {
		name    string
		filters []NativeFileFilter
		want    []string
	}{
		{"only limits", []NativeFileFilter{text}, []string{"Text (*.txt)", "All files"}},
		{"star", []NativeFileFilter{text, {Name: "Everything", Extensions: []string{"*"}}}, []string{"Text (*.txt)", "Everything"}},
		{"no extension", []NativeFileFilter{text, {Name: "Any"}}, []string{"Text (*.txt)", "Any"}},
		{"no name", []NativeFileFilter{text, {Extensions: []string{"*.*"}}}, []string{"Text (*.txt)", "All files"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, _ := fbOpenBrowser(t, nil, c.filters...)
			sel, ok := fileBrowserTypeSelect(w.fileBrowser, LocaleEnUS).(*selectView)
			if !ok {
				t.Fatal("the type select is not a Select")
			}
			var labels []string
			for _, o := range sel.cfg.Options {
				labels = append(labels, o.Label)
			}
			if !slices.Equal(labels, c.want) {
				t.Fatalf("options = %q, want %q", labels, c.want)
			}
		})
	}
}

// A filter that holds only empty texts lists every file in the browser, as
// "*" does, and stays the app's first choice. The OS pickers skip it: see
// "empty text in a filter" above. The two differ on purpose (#1690).
func TestFileBrowserEmptyTextFilterListsEveryFile(t *testing.T) {
	all := []string{"..", "sub", "a.txt", "b.md"}
	for _, raw := range []string{"", "  ", "..", "*"} {
		w, _ := fbOpenBrowser(t, nil,
			NativeFileFilter{Name: "All files", Extensions: []string{raw}},
			NativeFileFilter{Name: "Text", Extensions: []string{"txt"}})
		if names := fbEntryNames(w); !slices.Equal(names, all) {
			t.Errorf("%q: first entries = %q, want %q", raw, names, all)
		}
		fileBrowserFilterSelected([]string{"1"}, EventCtx{Window: w})
		if names := fbEntryNames(w); !slices.Equal(names, []string{"..", "sub", "a.txt"}) {
			t.Errorf("%q: entries under Text = %q", raw, names)
		}
		fileBrowserFilterSelected([]string{"0"}, EventCtx{Window: w})
		if names := fbEntryNames(w); !slices.Equal(names, all) {
			t.Errorf("%q: entries under All files = %q", raw, names)
		}
	}
}

func TestFileBrowserWildcardFilterLabel(t *testing.T) {
	for _, c := range []struct {
		f    NativeFileFilter
		want string
	}{
		{NativeFileFilter{Name: "PDF", Extensions: []string{"*.pdf"}}, "PDF (*.pdf)"},
		{NativeFileFilter{Name: "All", Extensions: []string{"*"}}, "All"},
		{NativeFileFilter{Name: "Docs", Extensions: []string{"pdf", "*"}}, "Docs"},
		{NativeFileFilter{Extensions: []string{"*"}}, LocaleEnUS.StrAllFiles},
		{NativeFileFilter{}, LocaleEnUS.StrAllFiles},
	} {
		if got := fileBrowserFilterLabel(c.f); got != c.want {
			t.Errorf("label(%+v) = %q, want %q", c.f, got, c.want)
		}
	}
}
