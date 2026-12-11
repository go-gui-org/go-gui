package gui

// goldenIconCases records the IconCfg slots on ThemePicker, Combobox,
// Tree and ExpandPanel (#1476). Kept out of golden_cases_test.go, which
// is past the file-size limit.
func goldenIconCases() []goldenCase {
	return []goldenCase{
		{
			// A custom glyph and color in place of the palette glyph.
			name: "theme_picker_icon",
			build: func(_ *Window) View {
				return ThemePicker(ThemePickerCfg{
					ID:   "tp",
					Icon: IconCfg{Glyph: IconMoon},
				})
			},
		},
		{
			// Option icons draw in the icon family before the label,
			// and widen the dropdown floor.
			name: "combobox_open_icons",
			build: func(w *Window) View {
				comboboxOpen("cb", "", w)
				return goldenWideColumn(Combobox(ComboboxCfg{
					ID: "cb",
					Options: []SelectOption{
						{Label: "Code", Value: "code", Icon: IconCfg{Glyph: IconCode}},
						{Label: "Home", Value: "home", Icon: IconCfg{Glyph: IconHome}},
						{Label: "Plain", Value: "plain"},
					},
					Value: "code",
				}))
			},
		},
		{
			// Same rows in an open Select.
			name: "select_open_icons",
			build: func(w *Window) View {
				StateMap[string, bool](w, nsSelect, capModerate).
					Set("sel", true)
				return goldenWideColumn(Select(SelectCfg{
					ID: "sel",
					Options: []SelectOption{
						{Label: "Code", Value: "code", Icon: IconCfg{Glyph: IconCode}},
						{Label: "Home", Value: "home", Icon: IconCfg{Glyph: IconHome}},
						{Label: "Plain", Value: "plain"},
					},
					Selected: []string{"code"},
				}))
			},
		},
		{
			// Plus/minus in place of the arrows: Alpha open, Beta
			// closed.
			name: "tree_disclosure_icons",
			build: func(w *Window) View {
				treeExpandedSet(w, "tr", "a", true)
				return Tree(TreeCfg{
					ID:               "tr",
					DisclosureOpen:   IconCfg{Glyph: IconMinus},
					DisclosureClosed: IconCfg{Glyph: IconPlus},
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha", Nodes: []TreeNodeCfg{
							{ID: "a1", Text: "One"},
						}},
						{ID: "b", Text: "Beta", Nodes: []TreeNodeCfg{
							{ID: "b1", Text: "Two"},
						}},
					},
				})
			},
		},
		{
			// No arrow column.
			name: "tree_disclosure_hidden",
			build: func(w *Window) View {
				treeExpandedSet(w, "tr", "a", true)
				return Tree(TreeCfg{
					ID:               "tr",
					DisclosureHidden: true,
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha", Nodes: []TreeNodeCfg{
							{ID: "a1", Text: "One"},
						}},
						{ID: "b", Text: "Beta"},
					},
				})
			},
		},
		{
			// A custom open icon in place of the triangle.
			name: "expand_panel_disclosure_icon",
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:             "ep",
					Head:           Text(TextCfg{Text: "Details"}),
					Content:        Text(TextCfg{Text: "content"}),
					Open:           true,
					DisclosureOpen: IconCfg{Glyph: IconMinus},
				})
			},
		},
	}
}
