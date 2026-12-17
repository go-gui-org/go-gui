package main

import (
	"errors"
	"fmt"
	"strconv"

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
	Source         datagrid.DataGridDataSource
	Rows           []datagrid.GridRow
	Selection      datagrid.GridSelection
	LocalSelection datagrid.GridSelection
	PageLimit      int
	LocalPage      int
	ByCursor       bool
	HideTotal      bool
	Slow           bool
	Fail           bool
}

func newPagingDemo() *pagingDemo {
	d := &pagingDemo{Rows: showcaseDataSourceRows(), PageLimit: 25}
	d.rebuildSource()
	return d
}

// failingSource loads no page, like a server that is down.
type failingSource struct{ *datagrid.InMemoryDataSource }

func (failingSource) FetchData(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	return datagrid.GridDataResult{}, errors.New("the demo's source is switched to fail")
}

// rebuildSource makes the source the switches ask for. The grid keeps
// its page and asks the new source from its next load on.
func (d *pagingDemo) rebuildSource() {
	src := datagrid.NewInMemoryDataSource(d.Rows)
	src.RowCountKnown = !d.HideTotal
	if d.Slow {
		src.LatencyMs = pagingSlowMs
	}
	d.Source = src
	if d.Fail {
		d.Source = failingSource{src}
	}
}

// gridID is the ID of the grid with the source. A grid asks its source
// once what it can do, so a source that can do something else, here tell
// the total, needs a grid with another ID.
func (d *pagingDemo) gridID() string {
	if d.HideTotal {
		return "paging-source-no-total"
	}
	return "paging-source"
}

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
					"Use the arrows in the bar below the rows, or type a row number into Jump.",
				Mode: gui.TextModeWrap,
			}),
			pagingChoices(app.Paging),
			pagingSwitches(app.Paging),
			pagingSourceGrid(w, app.Paging),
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
			func(d *pagingDemo) { d.HideTotal = !d.HideTotal }),
		pagingSwitch("paging-slow", "Slow source", d.Slow,
			func(d *pagingDemo) { d.Slow = !d.Slow }),
		pagingSwitch("paging-fail", "Next page fails to load", d.Fail,
			func(d *pagingDemo) { d.Fail = !d.Fail }),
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
			d.rebuildSource()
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
		ID:             d.gridID(),
		Sizing:         gui.FillFixed,
		Height:         pagingSourceHeight,
		Columns:        pagingColumns(),
		DataSource:     d.Source,
		PaginationKind: kind,
		PageLimit:      d.PageLimit,
		Selection:      d.Selection,
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			appState(ctx.Window).Paging.Selection = sel
		},
	})
}

// pagingStats shows what the app can read about the grid's source.
func pagingStats(w *gui.Window, d *pagingDemo) gui.View {
	stats := datagrid.GetSourceStats(w, gui.ScopeID(scrollDetail, d.gridID()))
	text := fmt.Sprintf("GetSourceStats: RequestCount %d, CancelledCount %d, Loading %t",
		stats.RequestCount, stats.CancelledCount, stats.Loading)
	if msg := stats.LoadError(); msg != "" {
		text += fmt.Sprintf(", LoadError %q", msg)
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
