// This example builds its own toolbar for a DataGrid (#1451). The grid
// is controlled: the app owns its query and its hidden columns, so any
// control can change them. Here a search field sets Query.QuickFilter, a
// switch per column edits HiddenColumnIDs, and a switch sets
// FreezeHeader. The grid's built-in quick filter and Columns button stay
// off; its filter row stays on and writes to the same query.
package main

import (
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// App holds the window state.
type App struct {
	Query        datagrid.GridQueryState
	Hidden       map[string]bool
	FreezeHeader bool
}

func newApp() *App {
	return &App{Hidden: map[string]bool{}, FreezeHeader: true}
}

func main() {
	w := gui.SimpleWindow("DataGrid Toolbar", 760, 480, newApp(),
		func(w *gui.Window) { w.SetView(mainView) })
	backend.Run(w)
}

// columns returns the grid's columns. A new slice each frame: the grid
// fills in the defaults of the columns it is given.
func columns() []datagrid.GridColumnCfg {
	return []datagrid.GridColumnCfg{
		{ID: "name", Title: "Name", Filterable: true},
		{ID: "team", Title: "Team", Filterable: true},
		{ID: "city", Title: "City", Filterable: true},
	}
}

// people returns the rows the grid shows before the query.
func people() []datagrid.GridRow {
	names := []string{"Alex", "Riley", "Jordan", "Sam", "Priya", "Noah",
		"Mina", "Omar", "Lena", "Kai", "Ivy", "Theo", "Zara", "Ravi", "Eli"}
	teams := []string{"Core", "Platform", "Growth"}
	cities := []string{"Austin", "Seattle", "Denver", "Boston"}
	rows := make([]datagrid.GridRow, len(names))
	for i, name := range names {
		rows[i] = datagrid.GridRow{ID: strconv.Itoa(i), Cells: map[string]string{
			"name": name, "team": teams[i%len(teams)], "city": cities[i%len(cities)],
		}}
	}
	return rows
}

// applyQuery keeps the rows that match the search text in any cell and
// every column filter. A grid with local rows leaves this to the app.
func applyQuery(rows []datagrid.GridRow, q datagrid.GridQueryState) []datagrid.GridRow {
	out := make([]datagrid.GridRow, 0, len(rows))
	for _, row := range rows {
		if matches(row, q) {
			out = append(out, row)
		}
	}
	return out
}

func matches(row datagrid.GridRow, q datagrid.GridQueryState) bool {
	if q.QuickFilter != "" {
		needle := strings.ToLower(q.QuickFilter)
		found := false
		for _, v := range row.Cells {
			if strings.Contains(strings.ToLower(v), needle) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, f := range q.Filters {
		if !strings.Contains(strings.ToLower(row.Cells[f.ColID]), strings.ToLower(f.Value)) {
			return false
		}
	}
	return true
}

// mainView builds the UI from the current state. It runs again for each
// frame.
func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Padding:    gui.PadAll(gui.PadMedium),
		Spacing:    gui.SpacingMedium,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			toolbar(app),
			datagrid.New(w, datagrid.DataGridCfg{
				ID:              "people",
				Sizing:          gui.FillFill,
				Columns:         columns(),
				Rows:            applyQuery(people(), app.Query),
				Query:           app.Query,
				HiddenColumnIDs: app.Hidden,
				ShowFilterRow:   true,
				FreezeHeader:    new(app.FreezeHeader),
				OnQueryChange: func(q datagrid.GridQueryState, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Query = q
				},
				OnHiddenColumnsChange: func(h map[string]bool, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Hidden = h
				},
			}),
		},
	})
}

// toolbar is the app's own toolbar: it reads and writes the state the
// grid is built from, so the grid follows on the next frame.
func toolbar(app *App) gui.View {
	content := []gui.View{
		gui.Input(gui.InputCfg{
			ID:          "search",
			Text:        app.Query.QuickFilter,
			Placeholder: "Search",
			Width:       220,
			Sizing:      gui.FixedFit,
			OnTextChanged: func(text string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Query.QuickFilter = text
			},
		}),
		gui.Button(gui.ButtonCfg{
			ID:       "clear",
			Disabled: app.Query.QuickFilter == "",
			Content:  []gui.View{gui.Text(gui.TextCfg{Text: "Clear"})},
			OnClick: func(ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Query.QuickFilter = ""
				ctx.Consume()
			},
		}),
	}
	for _, col := range columns() {
		content = append(content, gui.Checkbox(gui.CheckboxCfg{
			ID:       gui.ScopeID("columns", col.ID),
			Label:    col.Title,
			Selected: !app.Hidden[col.ID],
			OnClick: func(ctx gui.EventCtx) {
				toggleColumn(gui.State[App](ctx.Window), col.ID)
				ctx.Consume()
			},
		}))
	}
	content = append(content, gui.Checkbox(gui.CheckboxCfg{
		ID:       "freeze-header",
		Label:    "Fixed header",
		Selected: app.FreezeHeader,
		OnClick: func(ctx gui.EventCtx) {
			a := gui.State[App](ctx.Window)
			a.FreezeHeader = !a.FreezeHeader
			ctx.Consume()
		},
	}))
	return gui.Wrap(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		VAlign:     gui.VAlignMiddle,
		Content:    content,
	})
}

// toggleColumn shows or hides a column. The last shown column stays.
func toggleColumn(app *App, id string) {
	next := make(map[string]bool, len(app.Hidden)+1)
	shown := 0
	for _, col := range columns() {
		if app.Hidden[col.ID] {
			next[col.ID] = true
		} else {
			shown++
		}
	}
	switch {
	case next[id]:
		delete(next, id)
	case shown > 1:
		next[id] = true
	}
	app.Hidden = next
}
