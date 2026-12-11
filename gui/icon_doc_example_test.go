package gui_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// This file is the source of the IconCfg Go blocks in the showcase
// guides (#1476). Each block is a marked region here, quoted byte for
// byte and pinned by examples/showcase/sound_snippet_test.go. The test
// at the end builds each view so the quoted code compiles and runs.

// doc:snippet-begin icon-cfg-guide
//
// Quoted in widget_icons.md under "IconCfg and Icon".

// iconViews draws three icons: a themed glyph, a tinted SVG and a
// glyph from a custom font.
func iconViews(t gui.Theme, svg string) []gui.View {
	return []gui.View{
		gui.Icon(gui.IconCfg{Glyph: gui.IconStar, Size: 32, Color: t.ColorAccent}),
		// An SVG keeps its own colors unless Color is set.
		gui.Icon(gui.IconCfg{SvgData: svg, Size: 24, Color: t.TextStyleBody.Color}),
		gui.Icon(gui.IconCfg{Glyph: "", Family: "myicons"}),
	}
}

// doc:snippet-end icon-cfg-guide

// doc:snippet-begin theme-picker-icon
//
// Quoted in widget_theme_picker.md under "Custom Icon".

// moonPicker is a ThemePicker with a moon glyph in place of the palette.
func moonPicker() gui.View {
	return gui.ThemePicker(gui.ThemePickerCfg{
		ID:   "theme",
		Icon: gui.IconCfg{Glyph: gui.IconMoon},
	})
}

// doc:snippet-end theme-picker-icon

// doc:snippet-begin combobox-option-icons
//
// Quoted in widget_combobox.md under "Option Icons".

// placeOptions are options with an icon before each label.
func placeOptions() []gui.SelectOption {
	return []gui.SelectOption{
		{Label: "Home", Value: "home", Icon: gui.IconCfg{Glyph: gui.IconHome}},
		{Label: "Office", Value: "office", Icon: gui.IconCfg{Glyph: gui.IconBuilding}},
	}
}

// doc:snippet-end combobox-option-icons

// doc:snippet-begin tree-disclosure-icons
//
// Quoted in widget_tree.md under "Disclosure Icons".

// filesTree shows plus and minus in place of the arrows.
func filesTree(nodes []gui.TreeNodeCfg) gui.View {
	return gui.Tree(gui.TreeCfg{
		ID:               "files",
		DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
		DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
		Nodes:            nodes,
	})
}

// doc:snippet-end tree-disclosure-icons

// doc:snippet-begin expand-panel-disclosure-icons
//
// Quoted in widget_expand_panel.md under "Disclosure Icons".

// shippingPanel shows plus and minus in place of the triangle.
func shippingPanel(open bool, body gui.View, onToggle func(gui.EventCtx)) gui.View {
	return gui.ExpandPanel(gui.ExpandPanelCfg{
		ID:               "shipping",
		Open:             open,
		DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
		DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
		Head:             gui.Text(gui.TextCfg{Text: "Shipping"}),
		Content:          body,
		OnToggle:         onToggle,
	})
}

// doc:snippet-end expand-panel-disclosure-icons

// TestIconGuideSnippetsBuild builds every quoted view in one window, so
// the guides quote code that compiles and runs.
func TestIconGuideSnippetsBuild(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{})
	w.TestRender(func(*gui.Window) gui.View {
		content := iconViews(gui.CurrentTheme(), `<svg viewBox="0 0 1 1"/>`)
		content = append(content,
			moonPicker(),
			gui.Combobox(gui.ComboboxCfg{ID: "place", Options: placeOptions()}),
			filesTree([]gui.TreeNodeCfg{{Text: "a", Nodes: []gui.TreeNodeCfg{{Text: "b"}}}}),
			shippingPanel(true, gui.Text(gui.TextCfg{Text: "body"}), func(gui.EventCtx) {}),
		)
		return gui.Column(gui.ContainerCfg{Content: content})
	})
	if dups := w.TestDuplicateIDs(); len(dups) > 0 {
		t.Errorf("duplicate IDs: %v", dups)
	}
}
