package main

import (
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	datagrid "github.com/go-gui-org/go-gui/gui/datagrid"
)

// pagingSlowMs is how long the page's slow source takes, in
// milliseconds: long enough to see Loading... in the page bar.
const pagingSlowMs = 1200

// The grids have a fixed height, so the page bar stays under the pointer
// while a page loads and on a short last page.
const (
	pagingSourceHeight = 300
	pagingLocalHeight  = 224
)

// pagingLocalSize is the page size of the grid that holds its rows.
const pagingLocalSize = 5

// pagingDemo is the state of the Data Grid Paging page.
type pagingDemo struct {
	Source         *pagingSource
	Rows           []datagrid.GridRow
	Selection      datagrid.GridSelection
	LocalSelection datagrid.GridSelection
	PageLimit      int
	LocalPage      int
	// Page and Cursor are where the first grid is: it tells the app
	// each move, and goes where the app changes them to (#1603).
	Page      int
	Cursor    string
	ByCursor  bool
	HideTotal bool
	Slow      bool
	Fail      bool
	// OwnBar hides the grid's page bar and shows the app's own
	// buttons in its place (#1603).
	OwnBar bool
	// LoadErrors counts the calls of the grid's OnLoadError (#1619).
	LoadErrors int
}

func newPagingDemo() *pagingDemo {
	d := &pagingDemo{Rows: showcaseDataSourceRows(), PageLimit: 25}
	d.rebuildSource()
	return d
}

// pagingSource is the source of the first grid. It reads the switches
// Slow source and Next page fails to load on each load, so they keep
// the source, and the grid keeps its page. A new source starts the grid
// over on its first page (#1604).
type pagingSource struct {
	*datagrid.InMemoryDataSource
	slow, fail atomic.Bool
}

func (s *pagingSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	for waited := 0; s.slow.Load() && waited < pagingSlowMs && !req.Signal.IsAborted(); waited += 20 {
		time.Sleep(20 * time.Millisecond)
	}
	if s.fail.Load() {
		return datagrid.GridDataResult{}, errors.New("the demo's source is switched to fail")
	}
	return s.InMemoryDataSource.FetchData(req)
}

// rebuildSource makes a new source, for the switch Total not known:
// what a source can do, the grid asks only once per source.
func (d *pagingDemo) rebuildSource() {
	src := datagrid.NewInMemoryDataSource(d.Rows)
	src.RowCountKnown = !d.HideTotal
	d.Source = &pagingSource{InMemoryDataSource: src}
	d.setSwitches()
}

// setSwitches hands Slow source and Next page fails to load to the
// source.
func (d *pagingDemo) setSwitches() {
	d.Source.slow.Store(d.Slow)
	d.Source.fail.Store(d.Fail)
}

// pagingGridID is the ID of the grid with the source.
const pagingGridID = "paging-source"

func demoDataPaging(w *gui.Window) gui.View {
	app := appState(w)
	theme := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Pages from a data source", TextStyle: theme.TextStyleTitleSmall}),
			gui.Text(gui.TextCfg{
				Text: "The grid asks the source for one page at a time. " +
					"Use the arrows in the bar below the rows, or type a row number into Jump and press Enter.",
				Mode: gui.TextModeWrap,
			}),
			pagingChoices(app.Paging),
			pagingSwitches(app.Paging),
			pagingSourceGrid(w, app.Paging),
			pagingOwnBar(w, app.Paging),
			pagingStats(w, app.Paging),
			gui.Text(gui.TextCfg{Text: "Pages of rows in your app's memory", TextStyle: theme.TextStyleTitleSmall}),
			gui.Text(gui.TextCfg{
				Text: "Your app has all rows and keeps the page number, so your own buttons can change it too.",
				Mode: gui.TextModeWrap,
			}),
			pagingLocalGrid(w, app.Paging),
			pagingLocalButtons(app.Paging),
		},
	})
}

func pagingChoices(d *pagingDemo) gui.View {
	kind := "offset"
	if d.ByCursor {
		kind = "cursor"
	}
	return pagingControlRow(
		gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
			ID:      "paging-kind",
			Title:   "Pages by",
			TitleBG: gui.CurrentTheme().ColorBackground,
			Value:   kind,
			Options: []gui.RadioOption{
				gui.NewRadioOption("Position (offset)", "offset"),
				gui.NewRadioOption("Cursor", "cursor"),
			},
			OnSelect: func(value string, ctx gui.EventCtx) {
				appState(ctx.Window).Paging.ByCursor = value == "cursor"
				ctx.Consume()
			},
		}),
		gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
			ID:      "paging-limit",
			Title:   "Rows per page",
			TitleBG: gui.CurrentTheme().ColorBackground,
			Value:   strconv.Itoa(d.PageLimit),
			Items:   []string{"10", "25", "50"},
			OnSelect: func(value string, ctx gui.EventCtx) {
				if limit, err := strconv.Atoi(value); err == nil {
					appState(ctx.Window).Paging.PageLimit = limit
					ctx.Consume()
				}
			},
		}),
	)
}

func pagingSwitches(d *pagingDemo) gui.View {
	return pagingControlRow(
		pagingSwitch("paging-hide-total", "Total not known", d.HideTotal,
			func(d *pagingDemo) { d.HideTotal = !d.HideTotal; d.rebuildSource() }),
		pagingSwitch("paging-slow", "Slow source", d.Slow,
			func(d *pagingDemo) { d.Slow = !d.Slow }),
		pagingSwitch("paging-fail", "Next page fails to load", d.Fail,
			func(d *pagingDemo) { d.Fail = !d.Fail }),
		pagingSwitch("paging-own-bar", "Your own page bar", d.OwnBar,
			func(d *pagingDemo) { d.OwnBar = !d.OwnBar }),
		// The app moves the grid by changing what the grid told it.
		gui.Button(gui.ButtonCfg{
			ID:    "paging-app-first",
			Label: "Your app: first page",
			OnClick: func(ctx gui.EventCtx) {
				d := appState(ctx.Window).Paging
				d.Page = 0
				d.Cursor = ""
				ctx.Consume()
			},
		}),
	)
}

func pagingSwitch(id, label string, on bool, flip func(*pagingDemo)) gui.View {
	return gui.Switch(gui.SwitchCfg{
		ID:       id,
		Label:    label,
		Selected: on,
		OnClick: func(ctx gui.EventCtx) {
			d := appState(ctx.Window).Paging
			flip(d)
			d.setSwitches()
			ctx.Consume()
		},
	})
}

// pagingControlRow lays controls side by side, on more lines in a narrow
// window.
func pagingControlRow(controls ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		VAlign:     gui.VAlignMiddle,
		Wrap:       true,
		Content:    controls,
	})
}

func pagingSourceGrid(w *gui.Window, d *pagingDemo) gui.View {
	kind := datagrid.GridPaginationOffset
	if d.ByCursor {
		kind = datagrid.GridPaginationCursor
	}
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:             pagingGridID,
		Sizing:         gui.FillFixed,
		Height:         pagingSourceHeight,
		Columns:        pagingColumns(),
		DataSource:     d.Source,
		PaginationKind: kind,
		PageLimit:      d.PageLimit,
		ShowPager:      new(!d.OwnBar),
		PageIndex:      d.Page,
		Cursor:         d.Cursor,
		OnPageChange: func(page int, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.Page = page
		},
		OnCursorChange: func(cursor string, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.Cursor = cursor
		},
		OnLoadError: func(_ string, ctx gui.EventCtx) {
			// An app would log the text; the demo counts the calls.
			appState(ctx.Window).Paging.LoadErrors++
		},
		Selection: d.Selection,
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.Selection = sel
		},
	})
}

// pagingOwnBar is the app's own page bar, in place of the grid's: it
// reads GetSourceStats and steps the grid as the grid's bar does.
func pagingOwnBar(w *gui.Window, d *pagingDemo) gui.View {
	if !d.OwnBar {
		return nil
	}
	gridID := gui.ScopeID(scrollDetail, pagingGridID)
	stats := datagrid.GetSourceStats(w, gridID)
	controls := []gui.View{
		pagingOwnButton("paging-own-prev", "Previous page", gridID, stats.CanPrev, datagrid.SourcePrevPage),
		pagingOwnButton("paging-own-next", "Next page", gridID, stats.CanNext, datagrid.SourceNextPage),
		gui.Text(gui.TextCfg{Text: pagingOwnRows(stats)}),
	}
	switch {
	case stats.Loading:
		controls = append(controls, gui.Text(gui.TextCfg{Text: "Loading the page..."}))
	case stats.LoadError() != "":
		controls = append(controls,
			gui.Text(gui.TextCfg{Text: "The page did not load."}),
			gui.Button(gui.ButtonCfg{
				ID:    "paging-own-retry",
				Label: "Try again",
				OnClick: func(ctx gui.EventCtx) {
					datagrid.RetrySource(ctx.Window, gridID)
					ctx.Consume()
				},
			}))
	}
	return pagingControlRow(controls...)
}

// pagingOwnRows shows the rows on the screen in the app's own words,
// from the numbers of the grid's bar (#1623).
func pagingOwnRows(stats datagrid.SourceStats) string {
	total := "?"
	if stats.RowCount != nil {
		total = strconv.Itoa(*stats.RowCount)
	}
	switch {
	case stats.FirstRow > 0:
		return fmt.Sprintf("%d - %d / %s", stats.FirstRow, stats.LastRow, total)
	case stats.Page > 0 && stats.PageCount > 0:
		return fmt.Sprintf("page %d of %d", stats.Page, stats.PageCount)
	case stats.Page > 0:
		return fmt.Sprintf("page %d", stats.Page)
	default:
		return total + " rows"
	}
}

// pagingOwnButton does what ◀ or ▶ of the grid's bar does. The grid
// then tells the app the new page or cursor, as for its own bar.
func pagingOwnButton(id, label, gridID string, enabled bool, step func(*gui.Window, string)) gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:       id,
		Label:    label,
		Disabled: !enabled,
		OnClick: func(ctx gui.EventCtx) {
			step(ctx.Window, gridID)
			ctx.Consume()
		},
	})
}

// pagingStats shows what the app can read about the grid's source.
func pagingStats(w *gui.Window, d *pagingDemo) gui.View {
	stats := datagrid.GetSourceStats(w, gui.ScopeID(scrollDetail, pagingGridID))
	text := fmt.Sprintf("GetSourceStats: RequestCount %d, CancelledCount %d, Loading %t",
		stats.RequestCount, stats.CancelledCount, stats.Loading)
	if msg := stats.LoadError(); msg != "" {
		text += fmt.Sprintf(", LoadError %q", msg)
	}
	if d.LoadErrors > 0 {
		text += fmt.Sprintf(". OnLoadError ran %d times", d.LoadErrors)
	}
	if d.ByCursor {
		text += fmt.Sprintf(". The app was told Cursor %q", d.Cursor)
	} else {
		text += fmt.Sprintf(". The app was told page %d (from 0)", d.Page)
	}
	return gui.Text(gui.TextCfg{
		Text:      text,
		TextStyle: gui.CurrentTheme().TextStyleSecondary,
		Mode:      gui.TextModeWrap,
	})
}

func pagingLocalGrid(w *gui.Window, d *pagingDemo) gui.View {
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:        "paging-local",
		Sizing:    gui.FillFixed,
		Height:    pagingLocalHeight,
		Columns:   pagingColumns(),
		Rows:      pagingLocalRows(d),
		PageSize:  pagingLocalSize,
		PageIndex: d.LocalPage,
		Selection: d.LocalSelection,
		OnPageChange: func(page int, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.LocalPage = page
		},
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.LocalSelection = sel
		},
	})
}

// pagingLocalRows are the rows of the second grid.
func pagingLocalRows(d *pagingDemo) []datagrid.GridRow {
	return d.Rows[:min(23, len(d.Rows))]
}

func pagingLocalButtons(d *pagingDemo) gui.View {
	last := max(0, (len(pagingLocalRows(d))-1)/pagingLocalSize)
	return pagingControlRow(
		pagingLocalButton("paging-first", "First page", 0, d.LocalPage <= 0),
		pagingLocalButton("paging-last", "Last page", last, d.LocalPage >= last),
	)
}

func pagingLocalButton(id, label string, page int, disabled bool) gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:       id,
		Disabled: disabled,
		Content:  []gui.View{gui.Text(gui.TextCfg{Text: label})},
		OnClick: func(ctx gui.EventCtx) {
			appState(ctx.Window).Paging.LocalPage = page
			ctx.Consume()
		},
	})
}

func pagingColumns() []datagrid.GridColumnCfg {
	return []datagrid.GridColumnCfg{
		{ID: "name", Title: "Name", Width: gui.SomeF(180)},
		{ID: "team", Title: "Team", Width: gui.SomeF(120)},
		{ID: "status", Title: "Status", Width: gui.SomeF(100)},
		{ID: "email", Title: "Email", Width: gui.SomeF(220), Flex: 1},
	}
}
