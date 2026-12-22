package gui

import (
	"encoding/json"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"time"
)

// markedLocale returns a locale in which every label is its own field
// name in brackets. A widget that shows one of them reads the locale,
// and an English text in the code stands out.
func markedLocale() Locale {
	l := LocaleEnUS
	v := reflect.ValueOf(&l).Elem()
	for i := range v.NumField() {
		if name := v.Type().Field(i).Name; strings.HasPrefix(name, "Str") {
			v.Field(i).SetString("[" + name + "]")
		}
	}
	l.StrDatesSelected = "[StrDatesSelected %s]"
	return l
}

// Every text that a widget shows or tells a screen reader comes from the
// locale (#1553). The app builds each view once, in English, and keeps it:
// the texts must still follow the switch to the marked locale.
func TestWidgetTextsFollowLocale(t *testing.T) {
	restoreLocale(t)
	// The diagram below is in the cache, so nothing is fetched.
	prev := markdownExternalAPIsEnabled
	markdownExternalAPIsEnabled = true
	t.Cleanup(func() { markdownExternalAPIsEnabled = prev })
	days := []time.Time{
		time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local),
		time.Date(2026, 3, 2, 0, 0, 0, 0, time.Local),
	}
	tabs := make([]TabBarItem, 30)
	for i := range tabs {
		id := ScopeIDN("", "tab", i)
		tabs[i] = TabBarItem{ID: id, Label: "A long tab label " + id}
	}
	orb := func(d ThinkingOrbDesign) View { return ThinkingOrb(ThinkingOrbCfg{ID: "o", Design: d}) }
	source := "graph TD\n  A-->B"
	for _, c := range []struct {
		name  string
		view  func(*Window) View
		shown []string // texts on screen
		read  []string // names for a screen reader
	}{
		// The window builds the two menus anew each frame.
		{"text field menu", func(*Window) View {
			return ViewFunc(func(w *Window) View { return inputMenuView(w, inputMenuState{}) })
		},
			[]string{"[StrCut]", "[StrCopy]", "[StrPaste]", "[StrSelectAll]"}, nil},
		{"link menu", func(*Window) View {
			return ViewFunc(func(w *Window) View {
				return rtfLinkMenuView(w, rtfLinkMenuState{Link: "https://a.b", Open: true})
			})
		},
			[]string{"[StrOpenLink]", "[StrCopyLink]"}, nil},
		{"loading diagram", func(w *Window) View {
			ensureDiagramCache(w).Set(diagramCacheHash(source), diagramCacheEntry{State: diagramLoading})
			return w.Markdown(MarkdownCfg{ID: "md", Source: "```mermaid\n" + source + "\n```\n"})
		}, []string{"[StrLoadingDiagram]"}, nil},
		{"command palette", func(w *Window) View {
			CommandPaletteShow("p", w)
			return CommandPalette(CommandPaletteCfg{ID: "p", Items: []CommandPaletteItem{{ID: "a", Label: "A"}}})
		}, []string{"[StrTypeCommand]"}, nil},
		{"date field", func(*Window) View { return InputDate(InputDateCfg{ID: "d", Dates: days}) },
			[]string{"[StrDatesSelected 2]"}, []string{"[StrDateInput]"}},
		{"calendar", func(*Window) View { return DatePicker(DatePickerCfg{ID: "d", Dates: days[:1]}) },
			nil, []string{"[StrDatePicker]"}},
		{"date roller", func(*Window) View { return DatePickerRoller(DatePickerRollerCfg{ID: "d", SelectedDate: days[0]}) },
			nil, []string{"[StrDateRoller]"}},
		{"color picker", func(*Window) View { return ColorPicker(ColorPickerCfg{ID: "c"}) },
			nil, []string{"[StrColorPicker]"}},
		{"color plane", func(*Window) View { return ColorPlane(ColorPlaneCfg{ID: "c"}) },
			nil, []string{"[StrColorPlane]"}},
		{"color wheel", func(*Window) View { return ColorWheel(ColorWheelCfg{ID: "c"}) },
			nil, []string{"[StrColorWheel]"}},
		{"color fields", func(*Window) View { return ColorFields(ColorFieldsCfg{ID: "c"}) },
			nil, []string{"[StrHexColor]"}},
		{"theme picker", func(*Window) View { return ThemePicker(ThemePickerCfg{ID: "t"}) },
			nil, []string{"[StrThemePicker]"}},
		{"row header", func(w *Window) View {
			return Table(TableCfg{ID: "t", RowHeader: true, Data: []TableRowCfg{
				TR([]TableCellCfg{TH("Name")}), TR([]TableCellCfg{TD("a")}),
			}})
		}, nil, []string{"[StrSelectAllRows]", "[StrSelectRow]"}},
		{"tabs that do not fit", func(*Window) View {
			return TabBar(TabBarCfg{ID: "t", Items: tabs, Overflow: TabMenu, Sizing: FillFit})
		}, nil, []string{"[StrMoreTabs]"}},
		{"dot badge", func(*Window) View { return Badge(BadgeCfg{Dot: true}) },
			nil, []string{"[StrStatus]"}},
		{"skeleton", func(*Window) View { return Skeleton(SkeletonCfg{ID: "s", Width: 50, Height: 10}) },
			nil, []string{"[StrLoading]"}},
		{"orb working", func(*Window) View { return orb(ThinkingOrbWorking) }, nil, []string{"[StrWorking]"}},
		{"orb searching", func(*Window) View { return orb(ThinkingOrbSearching) }, nil, []string{"[StrSearching]"}},
		{"orb solving", func(*Window) View { return orb(ThinkingOrbSolving) }, nil, []string{"[StrSolving]"}},
		{"orb listening", func(*Window) View { return orb(ThinkingOrbListening) }, nil, []string{"[StrListening]"}},
		{"orb connecting", func(*Window) View { return orb(ThinkingOrbConnecting) }, nil, []string{"[StrConnecting]"}},
		{"orb weaving", func(*Window) View { return orb(ThinkingOrbWeaving) }, nil, []string{"[StrWeaving]"}},
		{"orb composing", func(*Window) View { return orb(ThinkingOrbComposing) }, nil, []string{"[StrComposing]"}},
		{"orb breathing", func(*Window) View { return orb(ThinkingOrbBreathing) }, nil, []string{"[StrThinking]"}},
		{"orb shaping", func(*Window) View { return orb(ThinkingOrbShaping) }, nil, []string{"[StrShaping]"}},
		{"scrollbars", func(*Window) View {
			return Column(ContainerCfg{ID: "s", Scrollable: true, Width: 80, Height: 80, Sizing: FixedFixed,
				Content: []View{Rectangle(RectangleCfg{Width: 500, Height: 500, Sizing: FixedFixed})}})
		}, nil, []string{"[StrHorizontalScrollbar]", "[StrVerticalScrollbar]"}},
		{"month arrows", func(*Window) View { return DatePicker(DatePickerCfg{ID: "d", Dates: days[:1]}) },
			nil, []string{"[StrPrevMonth]", "[StrNextMonth]"}},
		{"calendar button", func(*Window) View { return InputDate(InputDateCfg{ID: "d"}) },
			nil, []string{"[StrDatePicker]"}},
		{"step buttons", func(*Window) View {
			return NumericInput(NumericInputCfg{ID: "n", StepCfg: NumericStepCfg{ShowButtons: true}})
		}, nil, []string{"[StrIncrease]", "[StrDecrease]"}},
		{"dock tab close", func(*Window) View {
			return DockPanel(DockPanelCfg{ID: "k", Root: DockPanelGroup("g", []string{"a"}, "a"),
				Panels:       []DockPanelDef{{ID: "a", Label: "A", Closable: true}},
				OnPanelClose: func(string, EventCtx) {}})
		}, nil, []string{"[StrClose]"}},
		{"toast dismiss", func(w *Window) View {
			w.Toast(ToastCfg{Title: "Saved"})
			return Column(ContainerCfg{})
		}, nil, []string{"[StrClose]"}},
		{"overflow trigger", func(*Window) View { return OverflowPanel(OverflowPanelCfg{ID: "o"}) },
			nil, []string{"[StrMoreItems]"}},
		{"splitter buttons", func(*Window) View { return namesSplitter(SplitterHorizontal, SplitterCollapseFirst) },
			nil, []string{"[StrExpand]", "[StrCollapse]"}},
	} {
		SetLocale(LocaleEnUS)
		w := NewTestWindow(t, WindowCfg{Width: 600, Height: 600})
		var kept View
		w.TestRender(func(w *Window) View {
			if kept == nil {
				kept = c.view(w)
			}
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{kept}})
		})
		SetLocale(markedLocale())
		layout := w.TestRender(nil)
		for _, want := range c.shown {
			if !layoutContainsText(layout, want) {
				t.Errorf("%s: %s is not on screen", c.name, want)
			}
		}
		names := map[string]bool{}
		var nodes []A11yNode
		var live []liveNode
		a11yCollect(layout, -1, &nodes, "", &live)
		for _, n := range nodes {
			names[n.Label] = true
		}
		for _, want := range c.read {
			if !names[want] {
				t.Errorf("%s: no element is named %s", c.name, want)
			}
		}
	}
}

// An app's own name wins over the locale's.
func TestWidgetTextsAppNameWins(t *testing.T) {
	restoreLocale(t)
	SetLocale(markedLocale())
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400})
	layout := w.TestRender(func(*Window) View {
		return DatePicker(DatePickerCfg{ID: "d", A11YCfg: A11YCfg{A11YLabel: "Due date"}})
	})
	var nodes []A11yNode
	var live []liveNode
	a11yCollect(layout, -1, &nodes, "", &live)
	for _, n := range nodes {
		if n.Label == "Due date" {
			return
		}
	}
	t.Error("no element is named Due date")
}

// Each bundled locale has every label, and a format keeps its one %s. A
// label that a file leaves out would show in English.
func TestLocalePresetsHaveEveryText(t *testing.T) {
	const marker = "marker:"
	names, err := fs.Glob(localeFS, "locales/*.json")
	if err != nil || len(names) == 0 {
		t.Fatalf("no bundled locales: %v", err)
	}
	for _, name := range names {
		data, readErr := localeFS.ReadFile(name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		var doc map[string]any
		if err = json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		strs, _ := doc["strings"].(map[string]any)
		for k, v := range strs {
			s, _ := v.(string)
			strs[k] = marker + s
		}
		marked, marshalErr := json.Marshal(doc)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		l, parseErr := LocaleParse(string(marked))
		if parseErr != nil {
			t.Fatalf("%s: %v", name, parseErr)
		}
		v, en := reflect.ValueOf(l), reflect.ValueOf(LocaleEnUS)
		for i := range v.NumField() {
			field := v.Type().Field(i).Name
			if !strings.HasPrefix(field, "Str") {
				continue
			}
			got, ok := strings.CutPrefix(v.Field(i).String(), marker)
			if !ok || strings.TrimSpace(got) == "" {
				t.Errorf("%s: no text for %s", name, field)
			}
			if a, b := strings.Count(got, "%s"), strings.Count(en.Field(i).String(), "%s"); a != b ||
				strings.Count(got, "%") != b {
				t.Errorf("%s: %s = %q, want %d %%s", name, field, got, b)
			}
		}
	}
}
