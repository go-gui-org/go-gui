// This example shows a data grid with 50,000 rows that loads them page by
// page from a data source, by cursor or by position.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
	datagrid "github.com/go-gui-org/go-gui/gui/datagrid"
)

type App struct {
	Selection  datagrid.GridSelection
	Source     *demoSource
	Query      datagrid.GridQueryState
	LastAction string
	Columns    []datagrid.GridColumnCfg
	UseOffset  bool
}

// pageLimit is the number of rows per page.
const pageLimit = 220

// simulatedLatency is how long the source waits before it answers while
// "Simulate latency" is on.
const simulatedLatency = 140 * time.Millisecond

// demoSource keeps the rows in memory and can answer slowly, as a server
// would. The app keeps one for its whole life: it holds the rows the
// user saved. The grid calls it from other goroutines, so the switch is
// an atomic.
type demoSource struct {
	*datagrid.InMemoryDataSource
	slow atomic.Bool
}

func newDemoSource(rows []datagrid.GridRow, slow bool) *demoSource {
	s := &demoSource{InMemoryDataSource: datagrid.NewInMemoryDataSource(rows)}
	s.slow.Store(slow)
	return s
}

func (s *demoSource) wait() {
	if s.slow.Load() {
		time.Sleep(simulatedLatency)
	}
}

func (s *demoSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	s.wait()
	return s.InMemoryDataSource.FetchData(req)
}

func (s *demoSource) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	s.wait()
	return s.InMemoryDataSource.MutateData(req)
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)
	w := gui.NewWindow(gui.WindowCfg{
		State:  &App{},
		Title:  "Data Grid Data Source Demo",
		Width:  1240,
		Height: 760,
		OnInit: func(w *gui.Window) {
			app := gui.State[App](w)
			app.Columns = makeColumns()
			app.Source = newDemoSource(makeRows(50000), true)
			w.SetView(mainView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)
	stats := datagrid.GetSourceStats(w, "source-grid")
	theme := gui.CurrentTheme()

	mode := "cursor"
	if app.UseOffset {
		mode = "offset"
	}
	loading := "no"
	if stats.Loading {
		loading = "yes"
	}
	countText := "?"
	if stats.RowCount != nil {
		countText = strconv.Itoa(*stats.RowCount)
	}

	paginationKind := datagrid.GridPaginationCursor
	if app.UseOffset {
		paginationKind = datagrid.GridPaginationOffset
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Padding: theme.PaddingSmall,

		Spacing: gui.SpacingSmall,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Data Source Demo (50k rows)",
				TextStyle: theme.TextStyleTitle,
			}),
			gui.Row(gui.ContainerCfg{
				VAlign:  gui.VAlignMiddle,
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingSmall,
				Content: []gui.View{
					gui.Switch(gui.SwitchCfg{
						ID:       "dgds_use_offset",
						Label:    "Use offset pagination",
						Selected: app.UseOffset,
						OnClick: func(ctx gui.EventCtx) {
							state := gui.State[App](ctx.Window)
							// The source can page both ways, so only the
							// grid's PaginationKind changes.
							state.UseOffset = !state.UseOffset
						},
					}),
					gui.Switch(gui.SwitchCfg{
						ID:       "dgds_slow_mode",
						Label:    "Simulate latency",
						Selected: app.Source.slow.Load(),
						OnClick: func(ctx gui.EventCtx) {
							source := gui.State[App](ctx.Window).Source
							source.slow.Store(!source.slow.Load())
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text: fmt.Sprintf(
					"mode=%s loading=%s req=%d cancel=%d stale=%d rows=%d/%s %s",
					mode, loading, stats.RequestCount, stats.CancelledCount,
					stats.StaleDropCount, stats.ReceivedCount, countText, app.LastAction,
				),
				TextStyle: theme.TextStyleBodySmall,
			}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID: "source-grid",
				// Fit width and height: the grid hugs its columns and rows
				// instead of stretching to fill the window.
				Sizing:          gui.FitFit,
				MaxHeight:       620,
				ShowCRUDToolbar: true,
				ShowQuickFilter: true,
				Columns:         app.Columns,
				DataSource:      app.Source,
				PaginationKind:  paginationKind,
				PageLimit:       pageLimit,
				Query:           app.Query,
				Selection:       app.Selection,
				OnQueryChange: func(query datagrid.GridQueryState, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Query = query
				},
				OnSelectionChange: func(selection datagrid.GridSelection, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Selection = selection
				},
				OnCellEdit: func(edit datagrid.GridCellEdit, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).LastAction = fmt.Sprintf("Edited %s.%s", edit.RowID, edit.ColID)
				},
				OnCRUDError: func(msg string, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).LastAction = "CRUD error: " + msg
				},
			}),
		},
	})
}

func makeColumns() []datagrid.GridColumnCfg {
	return []datagrid.GridColumnCfg{
		{
			ID:           "name",
			Title:        "Name",
			Width:        gui.SomeF(180),
			Editable:     true,
			DefaultValue: "New User",
		},
		{
			ID:            "team",
			Title:         "Team",
			Width:         gui.SomeF(140),
			Editable:      true,
			Editor:        datagrid.GridCellEditorSelect,
			EditorOptions: []string{"Core", "Data", "Platform", "R&D", "Web", "Security"},
			DefaultValue:  "Core",
		},
		{
			ID:           "email",
			Title:        "Email",
			Width:        gui.SomeF(250),
			Editable:     true,
			DefaultValue: "new@grid.dev",
		},
		{
			ID:            "status",
			Title:         "Status",
			Width:         gui.SomeF(120),
			Editable:      true,
			Editor:        datagrid.GridCellEditorSelect,
			EditorOptions: []string{"Open", "Paused", "Closed"},
			DefaultValue:  "Open",
		},
		{
			ID:           "active",
			Title:        "Active",
			Width:        gui.SomeF(90),
			Editable:     true,
			Editor:       datagrid.GridCellEditorCheckbox,
			DefaultValue: "true",
		},
		{
			ID:           "score",
			Title:        "Score",
			Width:        gui.SomeF(110),
			Align:        gui.HAlignEnd,
			Editable:     true,
			DefaultValue: "70",
		},
		{
			ID:           "start",
			Title:        "Start",
			Width:        gui.SomeF(130),
			Editable:     true,
			Editor:       datagrid.GridCellEditorDate,
			DefaultValue: "1/1/2026",
		},
	}
}

func makeRows(count int) []datagrid.GridRow {
	names := []string{"Ada", "Grace", "Alan", "Katherine", "Barbara", "Linus", "Margaret", "Edsger"}
	teams := []string{"Core", "Data", "Platform", "R&D", "Web", "Security"}
	statuses := []string{"Open", "Paused", "Closed"}
	startDates := []string{"1/12/2026", "2/5/2026", "3/18/2026", "4/22/2026", "5/9/2026"}

	rows := make([]datagrid.GridRow, 0, count)
	for i := range count {
		id := i + 1
		active := "false"
		if i%2 == 0 {
			active = "true"
		}
		rows = append(rows, datagrid.GridRow{
			ID: strconv.Itoa(id),
			Cells: map[string]string{
				"name":   names[i%len(names)] + " " + strconv.Itoa(id),
				"team":   teams[(i/300)%len(teams)],
				"email":  "user" + strconv.Itoa(id) + "@grid.dev",
				"status": statuses[i%len(statuses)],
				"active": active,
				"score":  strconv.Itoa(60 + ((i * 7) % 41)),
				"start":  startDates[i%len(startDates)],
			},
		})
	}
	return rows
}
