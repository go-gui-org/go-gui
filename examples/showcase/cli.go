package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// writeUsage prints the help text. It lists every component name, by
// catalog group, so a coding agent can read the valid values for
// -component from -h without opening the source.
func writeUsage(out io.Writer) {
	// A Builder cannot fail, so the one write at the end is the only
	// error to drop (a closed stderr has nowhere to report to).
	var b strings.Builder
	b.WriteString(`Usage: showcase [-component NAME] [-screenshot FILE]

Flags:
  -component NAME   open the demo for component NAME (default: welcome)
  -screenshot FILE  render one frame to FILE (PNG) and exit, no window

Example, to check a widget change: showcase -component button -screenshot /tmp/b.png

Valid component names, by group:
`)
	b.WriteString(componentList())
	_, _ = io.WriteString(out, b.String())
}

// componentList is every component name, one line per catalog group, in
// the order -h and the unknown-name error both show it.
func componentList() string {
	var b strings.Builder
	for _, g := range demoGroups {
		var ids []string
		for _, e := range demoEntries {
			if e.Group == g.Key {
				ids = append(ids, e.ID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		slices.Sort(ids)
		fmt.Fprintf(&b, "  %s:\n    %s\n", g.Label, strings.Join(ids, " "))
	}
	return b.String()
}

// checkComponent reports whether name is a catalog entry. The empty
// name means "no choice" and passes. The error carries the full list,
// so a typo costs one run, not two.
func checkComponent(name string) error {
	if name == "" {
		return nil
	}
	for _, e := range demoEntries {
		if e.ID == name {
			return nil
		}
	}
	return fmt.Errorf("unknown component %q; valid names, by group:\n%s",
		name, componentList())
}

// selectComponent points the app at a component's demo. The group is
// reset to "all" so the entry is in the filtered list whatever its
// group, or the catalog would swap the selection for another one.
func selectComponent(app *ShowcaseApp, name string) {
	app.SelectedGroup = groupAll
	app.SelectedComponent = name
}

// scrollCatalogToSelected scrolls the catalog list to the selected
// entry, centred. A catalog built around a selection chosen at launch
// (-component) would otherwise open at the top, with the selected row
// off-screen and nothing highlighted in view. The request is retried
// for a few frames, so it may run before the first layout.
func scrollCatalogToSelected(w *gui.Window) {
	app := appState(w)
	items := catalogItems(filteredEntries(app))
	for i, it := range items {
		if it.entry != nil && it.entry.ID == app.SelectedComponent {
			w.ScrollToIndexAt(gui.ScopeID(catalogScopeID, scrollCatalog), i, 0.5)
			return
		}
	}
}
