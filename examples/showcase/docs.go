package main

import "sync"

// componentDoc returns the widget doc for a catalog entry, or "" when it
// has none. The detail panel calls it every frame, so the text is read
// from the embed once and kept: embed.FS.ReadFile copies on each call.
func componentDoc(id string) string {
	key := id
	switch key {
	case "native_notification":
		key = "notification"
	case "column_demo":
		key = "column"
	}
	return widgetDocs()[key]
}

// commonTypesDoc is the Common Types page, read once. docsSection
// appends it to every widget guide on every frame, and docPageSource
// copies the file on each call.
var commonTypesDoc = sync.OnceValue(func() string {
	return docPageSource("common_types")
})

// widgetDocs loads every widget doc on first use. A file that does not
// read is left out, so its page shows no docs section.
var widgetDocs = sync.OnceValue(func() map[string]string {
	docs := make(map[string]string, len(widgetDocFiles))
	for key, file := range widgetDocFiles {
		data, err := showcaseFS.ReadFile(file)
		if err != nil {
			continue
		}
		docs[key] = string(data)
	}
	return docs
})

var widgetDocFiles = map[string]string{
	"animations":         "docs/widget_animations.md",
	"audio":              "docs/widget_audio.md",
	"badge":              "docs/widget_badge.md",
	"blur":               "docs/widget_blur.md",
	"box_shadows":        "docs/widget_box_shadows.md",
	"breadcrumb":         "docs/widget_breadcrumb.md",
	"button":             "docs/widget_button.md",
	"color_fields":       "docs/widget_color_fields.md",
	"color_filter":       "docs/widget_color_filter.md",
	"color_picker":       "docs/widget_color_picker.md",
	"column":             "docs/widget_column.md",
	"combobox":           "docs/widget_combobox.md",
	"command_button":     "docs/widget_command_button.md",
	"command_palette":    "docs/widget_command_palette.md",
	"context_menu":       "docs/widget_context_menu.md",
	"popover":            "docs/widget_popover.md",
	"menu_button":        "docs/widget_menu_button.md",
	"data_grid":          "docs/widget_data_grid.md",
	"data_source":        "docs/widget_data_source.md",
	"data_paging":        "docs/widget_data_paging.md",
	"date_picker":        "docs/widget_date_picker.md",
	"date_picker_roller": "docs/widget_date_picker_roller.md",
	"dialog":             "docs/widget_dialog.md",
	"dock_panel":         "docs/widget_dock_panel.md",
	"drag_reorder":       "docs/widget_drag_reorder.md",
	"draw_canvas":        "docs/widget_draw_canvas.md",
	"expand_panel":       "docs/widget_expand_panel.md",
	"flip_panel":         "docs/widget_flip_panel.md",
	"forms":              "docs/widget_forms.md",
	"gesture":            "docs/widget_gesture.md",
	"gradient":           "docs/widget_gradient.md",
	"icons":              "docs/widget_icons.md",
	"image":              "docs/widget_image.md",
	"inspector":          "docs/widget_inspector.md",
	"input":              "docs/widget_input.md",
	"input_date":         "docs/widget_input_date.md",
	"listbox":            "docs/widget_listbox.md",
	"virtual_list":       "docs/widget_virtual_list.md",
	"locale":             "docs/widget_locale.md",
	"html":               "docs/widget_html.md",
	"markdown":           "docs/widget_markdown.md",
	"menus":              "docs/widget_menus.md",
	"multi_window":       "docs/widget_multi_window.md",
	"window_opacity":     "docs/widget_window_opacity.md",
	"notification":       "docs/widget_notification.md",
	"numeric_input":      "docs/widget_numeric_input.md",
	"input_group":        "docs/widget_input_group.md",
	"overflow_panel":     "docs/widget_overflow_panel.md",
	"printing":           "docs/widget_printing.md",
	"progress_bar":       "docs/widget_progress_bar.md",
	"pulsar":             "docs/widget_pulsar.md",
	"radio":              "docs/widget_radio.md",
	"radio_group":        "docs/widget_radio_group.md",
	"segmented_control":  "docs/widget_segmented_control.md",
	"rectangle":          "docs/widget_rectangle.md",
	"rotate_panel":       "docs/widget_rotate_panel.md",
	"row":                "docs/widget_row.md",
	"rtf":                "docs/widget_rtf.md",
	"scrollbar":          "docs/widget_scrollbar.md",
	"select":             "docs/widget_select.md",
	"shader":             "docs/widget_shader.md",
	"side_panel":         "docs/widget_side_panel.md",
	"skeleton":           "docs/widget_skeleton.md",
	"slider":             "docs/widget_slider.md",
	"spinner":            "docs/widget_spinner.md",
	"splitter":           "docs/widget_splitter.md",
	"stack":              "docs/widget_stack.md",
	"grid":               "docs/widget_grid.md",
	"svg":                "docs/widget_svg.md",
	"svg_spinner":        "docs/widget_svg_spinner.md",
	"switch":             "docs/widget_switch.md",
	"tab_bar":            "docs/widget_tab_bar.md",
	"table":              "docs/widget_table.md",
	"text":               "docs/widget_text.md",
	"typography":         "docs/widget_typography.md",
	"text_anim":          "docs/widget_text_anim.md",
	"content_transition": "docs/widget_content_transition.md",
	"thinking_orb":       "docs/widget_thinking_orb.md",
	"theme_gen":          "docs/widget_theme_gen.md",
	"theme_picker":       "docs/widget_theme_picker.md",
	"toast":              "docs/widget_toast.md",
	"checkbox":           "docs/widget_checkbox.md",
	"toggle_button":      "docs/widget_toggle_button.md",
	"toggle_group":       "docs/widget_toggle_group.md",
	"tooltip":            "docs/widget_tooltip.md",
	"transform":          "docs/widget_transform.md",
	"tree":               "docs/widget_tree.md",
	"wrap":               "docs/widget_wrap.md",
}
