package main

import (
	"slices"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

func testWindow(t *testing.T, slow bool) (*gui.Window, *App) {
	t.Helper()
	app := &App{Columns: makeColumns(), Source: newDemoSource(makeRows(1000), slow)}
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 1240, Height: 760})
	w.TestRender(mainView)
	load(t, w)
	return w, app
}

// load runs frames until the grid's source has answered.
func load(t *testing.T, w *gui.Window) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w.FrameFn()
		w.TestRender(nil)
		if !datagrid.GetSourceStats(w, "source-grid").Loading {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the grid still loads after 10 s")
		}
		time.Sleep(time.Millisecond)
	}
}

func click(t *testing.T, w *gui.Window, id string) {
	t.Helper()
	if err := w.TestClick(id); err != nil {
		t.Fatalf("click %s: %v", id, err)
	}
	load(t, w)
}

func wantText(t *testing.T, w *gui.Window, when, want string) {
	t.Helper()
	var texts []string
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if l.Shape != nil && l.Shape.TC != nil {
			texts = append(texts, l.Shape.TC.Text)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(w.TestRender(nil))
	if !slices.Contains(texts, want) {
		t.Errorf("%s: no text %q in %q", when, want, texts)
	}
}

func hasJump(w *gui.Window) bool {
	_, ok := w.TestRender(nil).FindByID("source-grid:jump")
	return ok
}

// The offset switch changes how the grid pages. It changed only the
// label before: the grid went on by cursor (#1578).
func TestSwitchPagingKind(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w, _ := testWindow(t, false)
	wantText(t, w, "start", "Rows 1-220/1,000")
	if hasJump(w) {
		t.Error("pages by cursor show a Jump field")
	}
	click(t, w, "source-grid:src_next")
	wantText(t, w, "by cursor, next page", "Rows 221-440/1,000")

	click(t, w, "dgds_use_offset")
	wantText(t, w, "switched to offset", "Rows 1-220/1,000")
	if !hasJump(w) {
		t.Error("pages by position show no Jump field")
	}
	click(t, w, "source-grid:src_next")
	wantText(t, w, "by position, next page", "Rows 221-440/1,000")
}

// The latency switch keeps the source, and with it the rows the user
// saved. It built a new source from the first rows before (#1578).
func TestSwitchLatencyKeepsSource(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w, app := testWindow(t, true)
	_, err := app.Source.MutateData(datagrid.GridMutationRequest{
		Kind: datagrid.GridMutationDelete, RowIDs: []string{"1", "2", "3"}})
	if err != nil {
		t.Fatal(err)
	}
	click(t, w, "dgds_slow_mode")
	if app.Source.slow.Load() {
		t.Fatal("the source still answers slowly")
	}
	click(t, w, "source-grid:src_next")
	wantText(t, w, "after the switch", "Rows 221-440/997")
}
