package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	datagrid "github.com/go-gui-org/go-gui/gui/datagrid"
	"github.com/go-gui-org/go-gui/gui/highlight"
)

const showcaseDataGridFeaturesSource = `# Data Grid Features

- Virtual row rendering
- Single and multi-column sorting
- Per-column filter row and quick filter input
- Row selection: single, toggle, and range
- Header controls for sort, reorder, resize, and pin
- Controlled pagination and detail rows
- CRUD mutations for data-source backed grids
- Clipboard and export helpers`

func demoTable(w *gui.Window) gui.View {
	app := appState(w)
	rows := showcaseTableRowsSorted(app.TableSortBy, app.TableMoreColumns)
	cfg := gui.TableCfgFromData(rows)
	cfg.ID = "catalog-table"
	// The table takes the page's width. Columns wider than that scroll
	// sideways inside the table, the header with them (#1293).
	cfg.Sizing = gui.FillFit
	cfg.MaxHeight = 260
	cfg.SizeBorder = 1
	cfg.SizeBorderHeader = 2
	cfg.BorderStyle = tableBorderStyleFromValue(app.TableBorderStyle)
	cfg.Colors = gui.ColorSet{Border: gui.Gray}
	cfg.TextStyleHead = gui.CurrentTheme().TextStyleBodySmall.Bold()
	cfg.MultiSelect = app.TableMultiSelect
	cfg.FreezeHeader = app.TableFreezeHeader
	cfg.RowHeader = app.TableRowHeader
	cfg.FreezeRowHeader = app.TableFreezeRowHeader
	if app.TableFreezeColumn {
		cfg.FreezeColumns = 1
	}
	// The first column takes the width the columns leave free (#1744).
	if app.TableFlexColumn {
		cfg.ColumnFlex = []float32{1}
	}
	cfg.Selected = app.TableSelected
	cfg.OnSelect = func(sel map[int]bool, _ int, ctx gui.EventCtx) {
		appState(ctx.Window).TableSelected = sel
		ctx.Consume()
	}

	if cfg.BorderStyle == gui.TableBorderNone {
		alt := gui.CurrentTheme().ColorPanel
		cfg.ColorRowAlt = &alt
	}

	header := make([]gui.TableCellCfg, 0, len(cfg.Data[0].Cells))
	for idx, cell := range cfg.Data[0].Cells {
		col := idx + 1
		label := cell.Value
		switch app.TableSortBy {
		case col:
			label += "  ↓"
		case -col:
			label += " ↑"
		}
		header = append(header, gui.TableCellCfg{
			Value:    label,
			HeadCell: true,
			OnClick: func(ctx gui.EventCtx) {
				app := appState(ctx.Window)
				switch app.TableSortBy {
				case col:
					app.TableSortBy = -col
				case -col:
					app.TableSortBy = 0
				default:
					app.TableSortBy = col
				}
				// Selection is kept by row index, so a new row order
				// would select other people.
				app.TableSelected = nil
				ctx.Consume()
			},
		})
	}
	cfg.Data[0] = gui.TR(header)

	selectedText := "none"
	if len(app.TableSelected) > 0 {
		parts := make([]string, 0, len(app.TableSelected))
		for idx := range app.TableSelected {
			if idx > 0 && idx < len(rows) {
				parts = append(parts, rows[idx][0])
			}
		}
		selectedText = strings.Join(parts, ", ")
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				// Wraps in a narrow window, so the row does not make the
				// page wider than the window and push the table's
				// vertical scrollbar out of view.
				Wrap: true,
				Content: []gui.View{
					gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
						ID:      "demo_data_demo_table",
						Title:   "Border style",
						TitleBG: gui.CurrentTheme().ColorBackground,
						Value:   app.TableBorderStyle,
						Options: []gui.RadioOption{
							gui.NewRadioOption("All", "all"),
							gui.NewRadioOption("Horizontal", "horizontal"),
							gui.NewRadioOption("Header only", "header_only"),
							gui.NewRadioOption("None", "none"),
						},
						OnSelect: func(value string, ctx gui.EventCtx) {
							appState(ctx.Window).TableBorderStyle = value
							ctx.Consume()
						},
					}),
					gui.Column(gui.ContainerCfg{
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Spacing:    gui.SpacingSmall,
						Content: []gui.View{
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_multiselect",
								Label:    "Multi-select",
								Selected: app.TableMultiSelect,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableMultiSelect = !a.TableMultiSelect
									a.TableSelected = nil
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_freeze_header",
								Label:    "Freeze header",
								Selected: app.TableFreezeHeader,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableFreezeHeader = !a.TableFreezeHeader
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_row_header",
								Label:    "Row header",
								Selected: app.TableRowHeader,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableRowHeader = !a.TableRowHeader
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_freeze_row_header",
								Label:    "Freeze row header",
								Selected: app.TableFreezeRowHeader,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableFreezeRowHeader = !a.TableFreezeRowHeader
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_freeze_column",
								Label:    "Freeze first column",
								Selected: app.TableFreezeColumn,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableFreezeColumn = !a.TableFreezeColumn
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_flex_column",
								Label:    "Flex first column",
								Selected: app.TableFlexColumn,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableFlexColumn = !a.TableFlexColumn
									ctx.Consume()
								},
							}),
							gui.Checkbox(gui.CheckboxCfg{
								ID:       "showcase_table_more_columns",
								Label:    "10 columns",
								Selected: app.TableMoreColumns,
								OnClick: func(ctx gui.EventCtx) {
									a := appState(ctx.Window)
									a.TableMoreColumns = !a.TableMoreColumns
									// Back to the unsorted order, which moves the
									// rows, so the index-keyed selection goes too.
									a.TableSortBy = 0
									a.TableSelected = nil
									ctx.Consume()
								},
							}),
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text: "Selected: " + selectedText,
			}),
			gui.Text(gui.TextCfg{
				Text:      "Click a column header to sort. Scroll to see all rows, and sideways to see all columns.",
				TextStyle: gui.CurrentTheme().TextStyleCaption,
			}),
			w.Table(cfg),
		},
	})
}

func demoDataGrid(w *gui.Window) gui.View {
	app := appState(w)
	rows := showcaseDataGridApplyQuery(showcaseDataGridRows(), app.DataGridQuery)
	gridFeaturesStyle := gui.DefaultMarkdownStyle()
	gridFeaturesStyle.CodeHighlighter = highlight.Default()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Simple controlled grid. Sort, filter, and select rows. Hover a header and click the dot to pin its column.",
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
			gui.Text(gui.TextCfg{
				Text: fmt.Sprintf("Rows: %d  Selected: %d", len(rows), len(app.DataGridSelection.SelectedRowIDs)),
			}),
			gui.Button(gui.ButtonCfg{
				ID:      "catalog-data-grid-jump",
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "Scroll to last row"})},
				OnClick: func(ctx gui.EventCtx) {
					// The index is a data row. The grid finds its place
					// below group headers and detail rows.
					if ids := ctx.Window.ResolveID("catalog-data-grid"); len(ids) > 0 {
						datagrid.ScrollRowIntoView(ctx.Window, ids[0], len(rows)-1)
					}
					ctx.Consume()
				},
			}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID: "catalog-data-grid",
				// The grid takes the page's width and scrolls sideways
				// when its columns are wider.
				Sizing:            gui.FillFit,
				Columns:           showcaseDataGridPinned(app.DataGridPins),
				Rows:              rows,
				Query:             app.DataGridQuery,
				Selection:         app.DataGridSelection,
				HiddenColumnIDs:   app.DataGridHidden,
				MaxHeight:         260,
				ShowQuickFilter:   true,
				ShowFilterRow:     true,
				ShowColumnChooser: true,
				OnHiddenColumnsChange: func(hidden map[string]bool, ctx gui.EventCtx) {
					appState(ctx.Window).DataGridHidden = hidden
				},
				OnColumnPinChange: func(colID string, pin datagrid.GridColumnPin, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					if a.DataGridPins == nil {
						a.DataGridPins = map[string]datagrid.GridColumnPin{}
					}
					a.DataGridPins[colID] = pin
				},
				OnQueryChange: func(query datagrid.GridQueryState, ctx gui.EventCtx) {
					appState(ctx.Window).DataGridQuery = query
				},
				OnSelectionChange: func(selection datagrid.GridSelection, ctx gui.EventCtx) {
					appState(ctx.Window).DataGridSelection = selection
				},
				DetailExpandedRowIDs: app.DataGridDetails,
				DetailRowView:        showcaseDataGridDetail,
				OnDetailExpandedChange: func(expanded map[string]bool, ctx gui.EventCtx) {
					appState(ctx.Window).DataGridDetails = expanded
				},
			}),
			w.Markdown(gui.MarkdownCfg{
				ID:     "catalog-data-grid-features",
				Source: showcaseDataGridFeaturesSource,
				Style:  gridFeaturesStyle,
			}),
		},
	})
}

// showcaseDataGridDetail is the content of an expanded row. The grid
// gives the row the height of this column.
func showcaseDataGridDetail(row datagrid.GridRow, _ *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Email: " + row.Cells["email"]}),
			gui.Text(gui.TextCfg{Text: "City: " + row.Cells["city"]}),
			gui.Text(gui.TextCfg{Text: "Started: " + row.Cells["start"]}),
		},
	})
}

// showcaseDataGridPinned returns the demo's columns with the pins the
// user clicked.
func showcaseDataGridPinned(pins map[string]datagrid.GridColumnPin) []datagrid.GridColumnCfg {
	columns := showcaseDataGridColumns()
	for i := range columns {
		columns[i].Pin = pins[columns[i].ID]
	}
	return columns
}

func demoDataSource(w *gui.Window) gui.View {
	app := appState(w)
	if app.DataSource == nil {
		app.DataSource = datagrid.NewInMemoryDataSource(showcaseDataSourceRows())
	}
	// The page is inside the detail panel, so the grid's ID is scoped.
	stats := datagrid.GetSourceStats(w, gui.ScopeID(scrollDetail, "catalog-data-source"))
	countText := "?"
	if stats.RowCount != nil {
		countText = strconv.Itoa(*stats.RowCount)
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: fmt.Sprintf("loading=%t  req=%d  rows=%d/%s", stats.Loading, stats.RequestCount, stats.ReceivedCount, countText),
			}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID: "catalog-data-source",
				// The grid takes the page's width and scrolls
				// sideways when its columns are wider.
				Sizing:          gui.FillFit,
				Columns:         showcaseDataSourceColumns(),
				DataSource:      app.DataSource,
				PaginationKind:  datagrid.GridPaginationCursor,
				PageLimit:       50,
				ShowQuickFilter: true,
				ShowCRUDToolbar: true,
				Query:           app.DataSourceQuery,
				Selection:       app.DataSourceSelection,
				MaxHeight:       260,
				OnQueryChange: func(query datagrid.GridQueryState, ctx gui.EventCtx) {
					appState(ctx.Window).DataSourceQuery = query
				},
				OnSelectionChange: func(selection datagrid.GridSelection, ctx gui.EventCtx) {
					appState(ctx.Window).DataSourceSelection = selection
				},
			}),
			gui.Text(gui.TextCfg{Text: "- DataGridDataSource interface for async backends"}),
			gui.Text(gui.TextCfg{Text: "- InMemoryDataSource for cursor and offset pagination"}),
			gui.Text(gui.TextCfg{Text: "- CRUD mutations and simulated loading states"}),
		},
	})
}

func demoTree(w *gui.Window) gui.View {
	app := appState(w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: "Selected: " + treeSelectedText(app.TreeSelected),
				Mode: gui.TextModeWrap,
			}),
			gui.Text(gui.TextCfg{
				Text:      "Expand folders with the mouse or keyboard. The second tree enables virtualization, and the third simulates lazy loading.",
				TextStyle: gui.CurrentTheme().TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.Text(gui.TextCfg{Text: "Basic tree", TextStyle: gui.CurrentTheme().TextStyleTitleSmall}),
			gui.Tree(gui.TreeCfg{
				ID:       "showcase-tree-basic",
				Sizing:   gui.FillFit,
				OnSelect: showcaseTreeOnSelect,
				Nodes: []gui.TreeNodeCfg{
					{
						Text: "Mammals",
						Icon: gui.IconGithubAlt,
						Nodes: []gui.TreeNodeCfg{
							{Text: "Lion"},
							{Text: "Cat"},
							{Text: "Human", Icon: gui.IconUser},
						},
					},
					{
						Text: "Birds",
						Icon: gui.IconTwitter,
						Nodes: []gui.TreeNodeCfg{
							{Text: "Condor"},
							{
								Text: "Eagle",
								Nodes: []gui.TreeNodeCfg{
									{Text: "Bald"},
									{Text: "Golden"},
									{Text: "Sea"},
								},
							},
							{Text: "Parrot", Icon: gui.IconCage},
							{Text: "Robin"},
						},
					},
				},
			}),
			gui.Text(gui.TextCfg{Text: "Custom disclosure icons", TextStyle: gui.CurrentTheme().TextStyleTitleSmall}),
			gui.Tree(gui.TreeCfg{
				ID:     "showcase-tree-disclosure",
				Sizing: gui.FillFit,
				// Plus and minus in place of the arrows. Any IconCfg works:
				// a glyph, a custom icon font, or an inline SVG.
				DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
				DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
				OnSelect:         showcaseTreeOnSelect,
				Nodes: []gui.TreeNodeCfg{
					{Text: "Fruit", Nodes: []gui.TreeNodeCfg{
						{Text: "Apple"}, {Text: "Pear"},
					}},
					{Text: "Vegetables", Nodes: []gui.TreeNodeCfg{
						{Text: "Carrot"}, {Text: "Leek"},
					}},
				},
			}),
			gui.Text(gui.TextCfg{Text: "Virtualized tree (scroll)", TextStyle: gui.CurrentTheme().TextStyleTitleSmall}),
			gui.Tree(gui.TreeCfg{
				ID:        "showcase-tree-virtual",
				Sizing:    gui.FillFit,
				MaxHeight: 200,
				OnSelect:  showcaseTreeOnSelect,
				Nodes:     showcaseBigTreeNodes(),
			}),
			gui.Text(gui.TextCfg{Text: "Lazy-loading tree", TextStyle: gui.CurrentTheme().TextStyleTitleSmall}),
			gui.Tree(gui.TreeCfg{
				ID:         "showcase-tree-lazy",
				Sizing:     gui.FillFit,
				OnSelect:   showcaseTreeOnSelect,
				OnLazyLoad: showcaseTreeOnLazyLoad,
				Nodes: []gui.TreeNodeCfg{
					{
						ID:    "remote_a",
						Text:  "Remote folder A",
						Icon:  gui.IconFolder,
						Lazy:  true,
						Nodes: append([]gui.TreeNodeCfg(nil), app.TreeLazyNodes["remote_a"]...),
					},
					{
						ID:    "remote_b",
						Text:  "Remote folder B",
						Icon:  gui.IconFolder,
						Lazy:  true,
						Nodes: append([]gui.TreeNodeCfg(nil), app.TreeLazyNodes["remote_b"]...),
					},
					{ID: "local_item", Text: "Local item"},
				},
			}),
		},
	})
}

func showcaseDataSourceColumns() []datagrid.GridColumnCfg {
	return []datagrid.GridColumnCfg{
		{ID: "name", Title: "Name", Width: gui.SomeF(180), Sortable: true, Filterable: true, Reorderable: true, Editable: true, DefaultValue: "New"},
		{ID: "team", Title: "Team", Width: gui.SomeF(140), Sortable: true, Filterable: true, Reorderable: true, Editable: true, Editor: datagrid.GridCellEditorSelect, EditorOptions: []string{"Core", "Data", "Platform", "R&D", "Web", "Security"}, DefaultValue: "Core"},
		{ID: "status", Title: "Status", Width: gui.SomeF(120), Sortable: true, Filterable: true, Reorderable: true, Editable: true, Editor: datagrid.GridCellEditorSelect, EditorOptions: []string{"Open", "Paused", "Closed"}, DefaultValue: "Open"},
		// More columns than the page is wide, so the grid scrolls
		// sideways (#1293).
		{ID: "email", Title: "Email", Width: gui.SomeF(220), Sortable: true, Filterable: true, Reorderable: true, Editable: true},
		{ID: "city", Title: "City", Width: gui.SomeF(140), Sortable: true, Filterable: true, Reorderable: true, Editable: true},
		{ID: "start", Title: "Start date", Width: gui.SomeF(120), Sortable: true, Filterable: true, Reorderable: true, Editable: true},
	}
}

func showcaseDataGridColumns() []datagrid.GridColumnCfg {
	return []datagrid.GridColumnCfg{
		{ID: "name", Title: "Name", Width: gui.SomeF(180), Sortable: true, Filterable: true, Reorderable: true},
		{ID: "team", Title: "Team", Width: gui.SomeF(140), Sortable: true, Filterable: true, Reorderable: true},
		{ID: "status", Title: "Status", Width: gui.SomeF(120), Sortable: true, Filterable: true, Reorderable: true},
		// More columns than the page is wide, so the grid scrolls
		// sideways (#1293). On a wider page, Email takes the width the
		// columns leave free (#1457).
		{ID: "email", Title: "Email", Width: gui.SomeF(220), Flex: 1, Sortable: true, Filterable: true, Reorderable: true},
		{ID: "city", Title: "City", Width: gui.SomeF(140), Sortable: true, Filterable: true, Reorderable: true},
		{ID: "role", Title: "Role", Width: gui.SomeF(140), Sortable: true, Filterable: true, Reorderable: true},
		{ID: "start", Title: "Start date", Width: gui.SomeF(120), Sortable: true, Filterable: true, Reorderable: true},
	}
}

func showcaseDataGridRows() []datagrid.GridRow {
	return []datagrid.GridRow{
		{ID: "1", Cells: map[string]string{"name": "Alex", "team": "Core", "status": "Active", "email": "alex@example.com", "city": "Austin", "role": "Designer", "start": "2024-02-08"}},
		{ID: "2", Cells: map[string]string{"name": "Mina", "team": "Data", "status": "Active", "email": "mina@example.com", "city": "San Diego", "role": "Engineer", "start": "2023-11-15"}},
		{ID: "3", Cells: map[string]string{"name": "Noah", "team": "Platform", "status": "Paused", "email": "noah@example.com", "city": "Boston", "role": "Designer", "start": "2025-04-22"}},
		{ID: "4", Cells: map[string]string{"name": "Priya", "team": "Core", "status": "Active", "email": "priya@example.com", "city": "Chicago", "role": "Engineer", "start": "2022-06-01"}},
		{ID: "5", Cells: map[string]string{"name": "Sam", "team": "Security", "status": "Offline", "email": "sam@example.com", "city": "Denver", "role": "QA", "start": "2025-09-30"}},
		{ID: "6", Cells: map[string]string{"name": "Lena", "team": "Data", "status": "Active", "email": "lena@example.com", "city": "Seattle", "role": "Engineer", "start": "2023-03-14"}},
		{ID: "7", Cells: map[string]string{"name": "Omar", "team": "Platform", "status": "Active", "email": "omar@example.com", "city": "Miami", "role": "QA", "start": "2024-07-19"}},
		{ID: "8", Cells: map[string]string{"name": "Ines", "team": "Security", "status": "Paused", "email": "ines@example.com", "city": "Portland", "role": "Engineer", "start": "2022-12-05"}},
		{ID: "9", Cells: map[string]string{"name": "Theo", "team": "Web", "status": "Offline", "email": "theo@example.com", "city": "Atlanta", "role": "Designer", "start": "2025-01-27"}},
		{ID: "10", Cells: map[string]string{"name": "Yuki", "team": "Data", "status": "Active", "email": "yuki@example.com", "city": "Phoenix", "role": "QA", "start": "2023-08-03"}},
	}
}

func showcaseDataGridApplyQuery(rows []datagrid.GridRow, query datagrid.GridQueryState) []datagrid.GridRow {
	filtered := make([]datagrid.GridRow, 0, len(rows))
	for _, row := range rows {
		if showcaseDataGridRowMatchesQuery(row, query) {
			filtered = append(filtered, row)
		}
	}
	for _, gridSort := range slices.Backward(query.Sorts) {
		slices.SortStableFunc(filtered, func(a, b datagrid.GridRow) int {
			va := a.Cells[gridSort.ColID]
			vb := b.Cells[gridSort.ColID]
			c := cmp.Compare(va, vb)
			if gridSort.Dir == datagrid.GridSortDesc {
				c = -c
			}
			return c
		})
	}
	return filtered
}

func showcaseDataGridRowMatchesQuery(row datagrid.GridRow, query datagrid.GridQueryState) bool {
	if query.QuickFilter != "" {
		needle := strings.ToLower(query.QuickFilter)
		match := false
		for _, value := range row.Cells {
			if strings.Contains(strings.ToLower(value), needle) {
				match = true
				break
			}
		}
		if !match {
			return false
		}
	}
	for _, filter := range query.Filters {
		if !strings.Contains(strings.ToLower(row.Cells[filter.ColID]), strings.ToLower(filter.Value)) {
			return false
		}
	}
	return true
}

func showcaseTableRows() [][]string {
	return [][]string{
		{"Name", "Role", "Team", "City"},
		{"Alex", "Designer", "Foundations", "Austin"},
		{"Riley", "Engineer", "Core UI", "Seattle"},
		{"Jordan", "PM", "Platform", "New York"},
		{"Sam", "QA", "Core UI", "Denver"},
		{"Priya", "Engineer", "Platform", "Chicago"},
		{"Noah", "Designer", "Growth", "Boston"},
		{"Mina", "Engineer", "Foundations", "San Diego"},
		{"Omar", "PM", "Growth", "Atlanta"},
		{"Lena", "Engineer", "Security", "Portland"},
		{"Kai", "Designer", "Platform", "Miami"},
		{"Ivy", "QA", "Growth", "Dallas"},
		{"Theo", "PM", "Core UI", "Phoenix"},
		{"Zara", "Engineer", "Foundations", "Nashville"},
		{"Ravi", "Designer", "Security", "Houston"},
		{"Eli", "QA", "Platform", "Detroit"},
	}
}

// showcaseTableMoreColumns adds columns to showcaseTableRows, so the
// table is wider than the page and scrolls sideways.
func showcaseTableMoreColumns(rows [][]string) [][]string {
	more := make([][]string, len(rows))
	for i, r := range rows {
		if i == 0 {
			more[i] = append(slices.Clone(r),
				"Email", "Phone", "Office", "Manager", "Start date", "Project")
			continue
		}
		name := r[0]
		more[i] = append(slices.Clone(r),
			strings.ToLower(name)+"@example.com",
			fmt.Sprintf("+1 555 01%02d", i),
			"Floor "+strconv.Itoa(1+i%4),
			rows[1+(i%(len(rows)-1))][0],
			fmt.Sprintf("2025-%02d-%02d", 1+i%12, 1+(i*7)%28),
			[]string{"Atlas", "Beacon", "Compass", "Delta"}[i%4],
		)
	}
	return more
}

func showcaseTableRowsSorted(sortBy int, moreColumns bool) [][]string {
	rows := append([][]string(nil), showcaseTableRows()...)
	if moreColumns {
		rows = showcaseTableMoreColumns(rows)
	}
	if sortBy == 0 || len(rows) <= 2 {
		return rows
	}
	isAscending := sortBy > 0
	idx := int(math.Abs(float64(sortBy))) - 1
	body := slices.Clone(rows[1:])
	slices.SortStableFunc(body, func(a, b []string) int {
		c := cmp.Compare(strings.ToLower(a[idx]), strings.ToLower(b[idx]))
		if !isAscending {
			c = -c
		}
		return c
	})
	return append([][]string{rows[0]}, body...)
}

func tableBorderStyleFromValue(value string) gui.TableBorderStyle {
	switch value {
	case "horizontal":
		return gui.TableBorderHorizontal
	case "header_only":
		return gui.TableBorderHeaderOnly
	case "none":
		return gui.TableBorderNone
	default:
		return gui.TableBorderAll
	}
}

func showcaseDataSourceRows() []datagrid.GridRow {
	names := []string{"Ada", "Grace", "Alan", "Katherine", "Barbara", "Linus", "Margaret", "Edsger"}
	teams := []string{"Core", "Data", "Platform", "R&D", "Web", "Security"}
	statuses := []string{"Open", "Paused", "Closed"}
	cities := []string{"Austin", "Boston", "Chicago", "Denver", "Miami"}
	rows := make([]datagrid.GridRow, 0, 200)
	for i := range 200 {
		id := i + 1
		name := names[i%len(names)]
		rows = append(rows, datagrid.GridRow{
			ID: strconv.Itoa(id),
			Cells: map[string]string{
				"name":   fmt.Sprintf("%s %d", name, id),
				"team":   teams[(i/30)%len(teams)],
				"status": statuses[i%len(statuses)],
				"email":  fmt.Sprintf("%s.%d@example.com", strings.ToLower(name), id),
				"city":   cities[i%len(cities)],
				"start":  fmt.Sprintf("2025-%02d-%02d", 1+i%12, 1+i%28),
			},
		})
	}
	return rows
}

func showcaseBigTreeNodes() []gui.TreeNodeCfg {
	nodes := make([]gui.TreeNodeCfg, 0, 20)
	for i := range 20 {
		children := make([]gui.TreeNodeCfg, 0, 10)
		for j := range 10 {
			children = append(children, gui.TreeNodeCfg{
				ID:   fmt.Sprintf("group_%02d_item_%02d", i, j),
				Text: fmt.Sprintf("Item %d-%d", i, j),
			})
		}
		nodes = append(nodes, gui.TreeNodeCfg{
			ID:    fmt.Sprintf("group_%02d", i),
			Text:  fmt.Sprintf("Group %d", i),
			Icon:  gui.IconFolder,
			Nodes: children,
		})
	}
	return nodes
}

func showcaseTreeOnSelect(id string, ctx gui.EventCtx) {
	appState(ctx.Window).TreeSelected = id
}

func showcaseTreeOnLazyLoad(_ string, nodeID string, w *gui.Window) {
	// Capture abort counter now (under w.mu) so the goroutine can
	// detect navigation-away before applying its result.
	abortAt := appState(w).TreeLazyLoadAbort
	go func() {
		time.Sleep(800 * time.Millisecond)

		var children []gui.TreeNodeCfg
		switch nodeID {
		case "remote_a":
			children = []gui.TreeNodeCfg{
				{ID: "remote_a_alpha", Text: "alpha.txt"},
				{ID: "remote_a_beta", Text: "beta.txt"},
				{ID: "remote_a_gamma", Text: "gamma.txt"},
			}
		case "remote_b":
			children = []gui.TreeNodeCfg{
				{ID: "remote_b_one", Text: "one.rs"},
				{ID: "remote_b_two", Text: "two.rs"},
			}
		default:
			children = []gui.TreeNodeCfg{{ID: nodeID + "_empty", Text: "(empty)"}}
		}

		w.QueueCommand(func(w *gui.Window) {
			app := appState(w)
			if app.TreeLazyLoadAbort != abortAt {
				return // navigated away; discard stale result
			}
			app.TreeLazyNodes[nodeID] = children
			w.InvalidateLayout()
		})
	}()
}

func treeSelectedText(selected string) string {
	if selected == "" {
		return "none"
	}
	return selected
}
