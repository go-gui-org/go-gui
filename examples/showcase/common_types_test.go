package main

import (
	"os"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// commonTypeHeadings are the types the Common Types page explains (#1536).
// Each one shows up in the property tables of many widget guides, so the
// guides do not explain it again. A type removed from the page makes this
// test fail, because the guides then point the reader to nothing.
var commonTypeHeadings = []string{
	"Color",
	"ColorSet",
	"Padding",
	"Radius",
	"Border",
	"Spacing",
	"Sizing",
	"TextStyle",
	"Opt[T]",
	"A11YCfg",
	"HorizontalAlign and VerticalAlign",
	"FloatAttach",
	"IconCfg",
	"SoundCue",
	"BoxShadow",
	"GradientDef",
	"View",
	"EventCtx",
}

// TestCommonTypesPageHasEveryType reads the canonical file, not the
// mirror. TestDocMirrors keeps the two the same.
func TestCommonTypesPageHasEveryType(t *testing.T) {
	data, err := os.ReadFile("../../docs/common-types.md")
	if err != nil {
		t.Fatalf("read docs/common-types.md: %v", err)
	}
	headings := map[string]bool{}
	for line := range strings.SplitSeq(string(data), "\n") {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			headings[strings.Trim(h, "`")] = true
		}
	}
	for _, name := range commonTypeHeadings {
		if !headings[name] {
			t.Errorf("docs/common-types.md has no \"## %s\" heading", name)
		}
	}
}

// TestDocsSectionAppendsCommonTypes: every widget guide ends with the
// Common Types page, so a reader finds the shared types without leaving
// the widget. It is appended once in docsSection, not copied into each
// guide, so a new guide gets it too.
func TestDocsSectionAppendsCommonTypes(t *testing.T) {
	src := commonTypesDoc()
	if src == "" || src != docPageSource("common_types") {
		t.Fatalf("commonTypesDoc() does not return the Common Types page")
	}
	// Two guides, not one: the append must not be gated on a single id.
	for _, id := range []string{"select", "button"} {
		w := gui.NewTestWindow(t, gui.WindowCfg{State: newShowcaseApp()})
		layout := gui.GenerateViewLayout(docsSection(w, id, componentDoc(id)), w)
		// The markdown text is in rich-text runs, not in Shape.TC, so the
		// test finds the two documents by their IDs, in child order.
		guide := gui.ScopeID(docsSectionID, "doc-"+id)
		common := gui.ScopeID(docsSectionID, commonTypesDocID)
		guideAt, commonAt := -1, -1
		for i := range layout.Children {
			switch layout.Children[i].Shape.ID {
			case guide:
				guideAt = i
			case common:
				commonAt = i
			}
		}
		if guideAt < 0 || commonAt < 0 {
			t.Fatalf("docs section %q children: guide at %d, Common Types at %d; want both",
				id, guideAt, commonAt)
		}
		if commonAt < guideAt {
			t.Errorf("Common Types at child %d, before the guide at %d; want after",
				commonAt, guideAt)
		}
		// The appended page draws its own headings, one for each type.
		ids, _ := collectIDsAndTexts(&layout)
		if !ids[gui.ScopeID(common, "h", "padding")] {
			t.Errorf("appended Common Types in %q has no Padding heading", id)
		}
	}
}

// TestComponentDemoCommonTypesShowsDoc: the catalog entry renders the
// Common Types page, not the demo placeholder. A wrong docPageSource key
// here shows an empty panel while every other test still passes.
func TestComponentDemoCommonTypesShowsDoc(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{State: newShowcaseApp()})
	layout := gui.GenerateViewLayout(componentDemo(w, "common_types"), w)
	if _, ok := layout.FindByID("showcase-common-types"); !ok {
		t.Fatal("common_types demo has no showcase-common-types markdown")
	}
	// The ID alone passes with any source wired under it; the Padding
	// heading proves it is the Common Types page.
	ids, _ := collectIDsAndTexts(&layout)
	if !ids[gui.ScopeID("showcase-common-types", "h", "padding")] {
		t.Error("common_types demo has no Padding heading; wrong doc source?")
	}
}

// TestCommonTypesCatalogEntry: the page is in the catalog under its own
// label, as well as at the end of each guide.
func TestCommonTypesCatalogEntry(t *testing.T) {
	for _, e := range demoEntries {
		if e.ID != "common_types" {
			continue
		}
		if e.Label != commonTypesLabel {
			t.Errorf("catalog label = %q, want %q", e.Label, commonTypesLabel)
		}
		if e.Group != groupStart {
			t.Errorf("catalog group = %q, want %q", e.Group, groupStart)
		}
		return
	}
	t.Fatal("no common_types entry in demoEntries")
}
