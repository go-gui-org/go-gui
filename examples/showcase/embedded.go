package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/go-gui-org/go-glyph"
	"github.com/go-gui-org/go-gui/gui"
)

//go:embed docs/*.md locales/*.json assets/*
var showcaseFS embed.FS

var showcaseLocaleIDs = []string{"en-US", "de-DE", "ar-SA", "ja-JP"}
var showcaseLocaleLabels = []string{"EN", "DE", "AR", "JA"}

var docPageFiles = map[string]string{
	"welcome":        "docs/welcome.md",
	"commands":       "docs/commands.md",
	"sound":          "docs/widget_sound.md",
	"dx_cheat_sheet": "docs/dx_cheat_sheet.md",
	"common_types":   "docs/common_types.md",
	"mouse_lock":     "docs/widget_mouse_lock.md",
	"native_menubar": "docs/widget_native_menubar.md",
}

func loadEmbeddedLocales() {
	for _, name := range []string{
		"locales/de-DE.json",
		"locales/ar-SA.json",
		"locales/ja-JP.json",
	} {
		data, err := showcaseFS.ReadFile(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "showcase: failed to read %s: %v\n", name, err)
			continue
		}
		locale, err := gui.LocaleParse(string(data))
		if err != nil {
			fmt.Fprintf(os.Stderr, "showcase: failed to parse %s: %v\n", name, err)
			continue
		}
		gui.LocaleRegister(locale)
	}
}

func showcaseLocaleAt(idx int) (gui.Locale, bool) {
	if idx < 0 || idx >= len(showcaseLocaleIDs) {
		return gui.Locale{}, false
	}
	locale, ok := gui.LocaleGet(showcaseLocaleIDs[idx])
	return locale, ok
}

// setShowcaseLocale makes showcase locale idx the active one. The
// catalog button and the Locale page switch both call it, so the two
// controls never disagree. An index outside the list changes nothing.
func setShowcaseLocale(w *gui.Window, idx int) {
	locale, ok := showcaseLocaleAt(idx)
	if !ok {
		return
	}
	appState(w).LocaleIndex = idx
	gui.SetLocale(locale)
}

func localeLabel(idx int) string {
	if idx < 0 || idx >= len(showcaseLocaleLabels) {
		return "EN"
	}
	return showcaseLocaleLabels[idx]
}

func localeCount() int {
	return len(showcaseLocaleIDs)
}

// isDocPage reports whether id is a catalog entry whose demo is a doc
// page from docPageFiles.
func isDocPage(id string) bool {
	_, ok := docPageFiles[id]
	return ok
}

func docPageSource(id string) string {
	file, ok := docPageFiles[id]
	if !ok {
		return ""
	}
	data, err := showcaseFS.ReadFile(file)
	if err != nil {
		return ""
	}
	return string(data)
}

func embeddedText(name string) string {
	data, err := showcaseFS.ReadFile(name)
	if err != nil {
		return ""
	}
	return string(data)
}

func floatString(v float32) string {
	return fmt.Sprintf("%.1f", v)
}

func relatedExamplePaths(id string) []string {
	examples, ok := relatedExampleMap[id]
	if !ok || len(examples) == 0 {
		if file, ok := docPageFiles[id]; ok {
			return []string{"examples/showcase/" + file}
		}
		return []string{"examples/showcase/main.go"}
	}
	return append([]string(nil), examples...)
}

func relatedExamples(id string) string {
	return strings.Join(relatedExamplePaths(id), ", ")
}

var relatedExampleMap = map[string][]string{
	"audio":               {"examples/showcase/demo_audio.go"},
	"welcome":             {"examples/showcase/demo_welcome.go", "examples/showcase/docs/welcome.md"},
	"commands":            {"examples/showcase/docs/commands.md", "examples/command_demo/main.go"},
	"sound":               {"examples/showcase/docs/widget_sound.md", "examples/showcase/sound_player.go", "examples/showcase/demo_audio.go"},
	"button":              {"examples/showcase/demo_feedback.go"},
	"input":               {"examples/showcase/demo_input.go", "examples/multiline_input/main.go"},
	"checkbox":            {"examples/showcase/demo_selection.go"},
	"toggle_button":       {"examples/showcase/demo_selection.go"},
	"toggle_group":        {"examples/showcase/demo_selection.go"},
	"switch":              {"examples/showcase/demo_selection.go"},
	"radio":               {"examples/showcase/demo_selection.go"},
	"radio_group":         {"examples/showcase/demo_selection.go"},
	"segmented_control":   {"examples/showcase/demo_selection.go"},
	"combobox":            {"examples/showcase/demo_selection.go"},
	"select":              {"examples/showcase/demo_selection.go"},
	"listbox":             {"examples/showcase/demo_selection.go", "examples/listbox/main.go"},
	"virtual_list":        {"examples/showcase/demo_virtual_list.go", "examples/virtual_list/main.go"},
	"slider":              {"examples/showcase/demo_selection.go"},
	"progress_bar":        {"examples/showcase/demo_feedback.go"},
	"pulsar":              {"examples/showcase/demo_feedback.go"},
	"toast":               {"examples/showcase/demo_feedback.go"},
	"native_notification": {"examples/showcase/demo_overlays.go", "examples/dialogs/main.go"},
	"badge":               {"examples/showcase/demo_feedback.go"},
	"skeleton":            {"examples/showcase/demo_feedback.go"},
	"breadcrumb":          {"examples/showcase/demo_navigation.go"},
	"menus":               {"examples/showcase/demo_navigation.go", "examples/menu_demo/main.go", "examples/context_menu/main.go"},
	"dialog":              {"examples/showcase/demo_overlays.go", "examples/dialogs/main.go"},
	"tree":                {"examples/showcase/demo_data.go"},
	"drag_reorder":        {"examples/showcase/demo_selection.go"},
	"printing":            {"examples/showcase/demo_layout.go"},
	"text":                {"examples/showcase/demo_text.go"},
	"typography":          {"examples/showcase/demo_typography.go", "examples/showcase/docs/widget_typography.md"},
	"rtf":                 {"examples/showcase/demo_text.go", "examples/rtf/main.go"},
	"table":               {"examples/showcase/demo_data.go"},
	"data_grid":           {"examples/showcase/demo_data.go", "examples/data_grid_data_source/main.go"},
	"data_source":         {"examples/showcase/demo_data.go", "examples/data_grid_data_source/main.go"},
	"data_paging":         {"examples/showcase/demo_data_paging.go", "examples/data_grid_data_source/main.go"},
	"numeric_input":       {"examples/showcase/demo_input.go"},
	"input_group":         {"examples/showcase/demo_input_group.go"},
	"forms":               {"examples/showcase/demo_input.go"},
	"date_picker":         {"examples/showcase/demo_input.go", "examples/date_picker_options/main.go"},
	"input_date":          {"examples/showcase/demo_input.go", "examples/date_picker_options/main.go"},
	"date_picker_roller":  {"examples/showcase/demo_input.go"},
	"svg":                 {"examples/showcase/demo_graphics.go", "examples/svg/main.go"},
	"image":               {"examples/showcase/demo_graphics.go"},
	"expand_panel":        {"examples/showcase/demo_layout.go"},
	"flip_panel":          {"examples/showcase/demo_flip_panel.go", "examples/flip_panel/main.go"},
	"icons":               {"examples/showcase/demo_graphics.go"},
	"gradient":            {"examples/showcase/demo_graphics.go", "examples/gradient_demo/main.go"},
	"box_shadows":         {"examples/showcase/demo_graphics.go", "examples/shadow_demo/main.go"},
	"shader":              {"examples/showcase/demo_graphics.go", "examples/custom_shader/main.go"},
	"draw_canvas":         {"examples/showcase/demo_graphics.go", "examples/showcase/demo_path_trim.go", "examples/draw_canvas/main.go", "examples/path_trim/main.go"},
	"transform":           {"examples/showcase/demo_transform.go", "examples/transforms/main.go"},
	"animations":          {"examples/showcase/demo_animations.go", "examples/animations/main.go"},
	"content_transition":  {"examples/showcase/demo_content_transition.go", "examples/content_transition/main.go"},
	"color_fields":        {"examples/showcase/demo_input.go", "examples/color_picker/main.go"},
	"color_picker":        {"examples/showcase/demo_input.go", "examples/color_picker/main.go"},
	"theme_gen":           {"examples/showcase/demo_theme.go", "examples/showcase/main.go"},
	"html":                {"examples/showcase/demo_html.go", "examples/html_preview/main.go"},
	"markdown":            {"examples/showcase/demo_text.go", "examples/markdown/main.go", "examples/markdown/markdown_source.md"},
	"tab_bar":             {"examples/showcase/demo_navigation.go"},
	"command_palette":     {"examples/showcase/demo_navigation.go"},
	"context_menu":        {"examples/showcase/demo_overlays.go", "examples/context_menu/main.go"},
	"tooltip":             {"examples/showcase/demo_overlays.go"},
	"popover":             {"examples/showcase/demo_overlays.go"},
	"menu_button":         {"examples/showcase/demo_overlays.go"},
	"rectangle":           {"examples/showcase/demo_graphics.go", "examples/gradient_demo/main.go"},
	"scrollbar":           {"examples/showcase/demo_layout.go", "examples/scroll_demo/main.go"},
	"splitter":            {"examples/showcase/demo_layout.go"},
	"rotate_panel":        {"examples/showcase/demo_layout.go"},
	"row":                 {"examples/showcase/demo_layout.go"},
	"column_demo":         {"examples/showcase/demo_layout.go"},
	"stack":               {"examples/showcase/demo_stack.go", "examples/stack/main.go"},
	"grid":                {"examples/showcase/demo_grid.go", "examples/grid/main.go"},
	"wrap":                {"examples/showcase/demo_layout.go"},
	"overflow_panel":      {"examples/showcase/demo_overflow.go"},
	"side_panel":          {"examples/showcase/demo_layout.go"},
	"dock_panel":          {"examples/showcase/demo_dock_layout.go", "examples/dock_layout/main.go"},
	"multi_window":        {"examples/showcase/demo_layout.go", "examples/multi_window/main.go"},
	"locale":              {"examples/showcase/demo_locale.go"},
	"window_opacity":      {"examples/showcase/demo_window_opacity.go", "examples/transparent/main.go"},
	"command_button":      {"examples/showcase/demo_feedback.go", "examples/command_demo/main.go"},
	"theme_picker":        {"examples/showcase/demo_feedback.go"},
}

func themeCfgSave(path string, cfg gui.ThemeCfg) error {
	data, err := json.Marshal(themeCfgJSONFromCfg(cfg))
	if err != nil {
		return err
	}
	// #nosec G306 — standard 0644 for user config
	return os.WriteFile(path, data, 0o644)
}

func themeCfgLoad(path string) (gui.ThemeCfg, error) {
	// #nosec G304 — path from OS file dialog
	data, err := os.ReadFile(path)
	if err != nil {
		return gui.ThemeCfg{}, err
	}
	var stored themeCfgJSON
	if err := json.Unmarshal(data, &stored); err != nil {
		return gui.ThemeCfg{}, err
	}
	var old oldStepsJSON
	if err := json.Unmarshal(data, &old); err != nil {
		return gui.ThemeCfg{}, err
	}
	old.migrate(&stored)
	return stored.toThemeCfg(), nil
}

// oldStepsJSON is how a theme file stated its steps before
// padding_steps and radius_steps: as sizes, not as factors.
type oldStepsJSON struct {
	RadiusSmall  float32     `json:"radius_small"`
	RadiusLarge  float32     `json:"radius_large"`
	PaddingSmall paddingJSON `json:"padding_small"`
	PaddingLarge paddingJSON `json:"padding_large"`
}

// migrate turns the old sizes into factors, so an old file keeps its
// look. The showcase always wrote the same padding on all four sides,
// so the top side stands for all.
func (old oldStepsJSON) migrate(cfg *themeCfgJSON) {
	if cfg.RadiusSteps == (stepsJSON{}) && cfg.Radius > 0 {
		cfg.RadiusSteps = stepsJSON{
			Small: old.RadiusSmall / cfg.Radius, Large: old.RadiusLarge / cfg.Radius}
	}
	if cfg.PaddingSteps == (stepsJSON{}) && cfg.Padding.Top > 0 {
		cfg.PaddingSteps = stepsJSON{
			Small: old.PaddingSmall.Top / cfg.Padding.Top,
			Large: old.PaddingLarge.Top / cfg.Padding.Top}
	}
}

type themeCfgJSON struct {
	TextStyleDef  textStyleJSON `json:"text_style_def"`
	Name          string        `json:"name"`
	SizeBorder    float32       `json:"size_border"`
	Radius        float32       `json:"radius"`
	RadiusSteps   stepsJSON     `json:"radius_steps"`
	Padding       paddingJSON   `json:"padding"`
	PaddingSteps  stepsJSON     `json:"padding_steps"`
	SizeScrollbar float32       `json:"size_scrollbar"`
	// Pointer, not float32: nil is "unset", which an Opt zero and an
	// explicit zero gap must stay distinguishable from.
	SizeScrollbarGap  *float32  `json:"size_scrollbar_gap"`
	ColorBackground   colorJSON `json:"color_background"`
	ColorPanel        colorJSON `json:"color_panel"`
	ColorInterior     colorJSON `json:"color_interior"`
	ColorHover        colorJSON `json:"color_hover"`
	ColorFocus        colorJSON `json:"color_focus"`
	ColorActive       colorJSON `json:"color_active"`
	ColorBorder       colorJSON `json:"color_border"`
	ColorBorderFocus  colorJSON `json:"color_border_focus"`
	ColorSeparator    colorJSON `json:"color_separator"`
	ColorSelect       colorJSON `json:"color_select"`
	ColorTextOnSelect colorJSON `json:"color_text_on_select"`
	TitlebarDark      bool      `json:"titlebar_dark"`
}

// stepsJSON mirrors gui.Steps. A theme file without it gets the
// built-in proportions.
type stepsJSON struct {
	Small float32 `json:"small"`
	Large float32 `json:"large"`
}

// paddingJSON mirrors gui.Padding. gui.Padding carries an unexported
// set flag, so it is rebuilt with gui.NewPadding on the way back in
// rather than unmarshalled directly.
type paddingJSON struct {
	Top    float32 `json:"top"`
	Right  float32 `json:"right"`
	Bottom float32 `json:"bottom"`
	Left   float32 `json:"left"`
}

func paddingJSONFromPadding(p gui.Padding) paddingJSON {
	return paddingJSON{Top: p.Top, Right: p.Right, Bottom: p.Bottom, Left: p.Left}
}

func (p paddingJSON) toPadding() gui.Padding {
	return gui.NewPadding(p.Top, p.Right, p.Bottom, p.Left)
}

type colorJSON struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
	A uint8 `json:"a"`
}

type affineTransformJSON struct {
	XX float32 `json:"xx"`
	XY float32 `json:"xy"`
	YX float32 `json:"yx"`
	YY float32 `json:"yy"`
	X0 float32 `json:"x0"`
	Y0 float32 `json:"y0"`
}

type gradientStopJSON struct {
	Color    colorJSON `json:"color"`
	Position float32   `json:"position"`
}

type gradientConfigJSON struct {
	Stops     []gradientStopJSON      `json:"stops"`
	Direction glyph.GradientDirection `json:"direction"`
}

type textStyleJSON struct {
	AffineTransform *affineTransformJSON `json:"affine_transform,omitempty"`
	Gradient        *gradientConfigJSON  `json:"gradient,omitempty"`
	Family          string               `json:"family"`
	Size            float32              `json:"size"`
	LineSpacing     float32              `json:"line_spacing"`
	LetterSpacing   float32              `json:"letter_spacing"`
	RotationRadians float32              `json:"rotation_radians"`
	StrokeWidth     float32              `json:"stroke_width"`
	Color           colorJSON            `json:"color"`
	BgColor         colorJSON            `json:"bg_color"`
	StrokeColor     colorJSON            `json:"stroke_color"`
	Align           gui.TextAlignment    `json:"align"`
	Underline       bool                 `json:"underline"`
	Strikethrough   bool                 `json:"strikethrough"`
}

func themeCfgJSONFromCfg(cfg gui.ThemeCfg) themeCfgJSON {
	return themeCfgJSON{
		Name:              cfg.Name,
		ColorBackground:   colorJSONFromColor(cfg.ColorBackground),
		ColorPanel:        colorJSONFromColor(cfg.ColorPanel),
		ColorInterior:     colorJSONFromColor(cfg.ColorInterior),
		ColorHover:        colorJSONFromColor(cfg.ColorHover),
		ColorFocus:        colorJSONFromColor(cfg.ColorFocus),
		ColorActive:       colorJSONFromColor(cfg.ColorActive),
		ColorBorder:       colorJSONFromColor(cfg.ColorBorder),
		ColorBorderFocus:  colorJSONFromColor(cfg.ColorBorderFocus),
		ColorSeparator:    colorJSONFromColor(cfg.ColorSeparator),
		ColorSelect:       colorJSONFromColor(cfg.ColorSelect),
		ColorTextOnSelect: colorJSONFromColor(cfg.ColorTextOnSelect),
		TitlebarDark:      cfg.TitlebarDark,
		SizeBorder:        cfg.SizeBorder,
		Radius:            cfg.Radius,
		RadiusSteps:       stepsJSON(cfg.RadiusSteps),
		Padding:           paddingJSONFromPadding(cfg.Padding),
		PaddingSteps:      stepsJSON(cfg.PaddingSteps),
		SizeScrollbar:     cfg.SizeScrollbar,
		SizeScrollbarGap:  optFloatJSON(cfg.SizeScrollbarGap),
		TextStyleDef:      textStyleJSONFromTextStyle(cfg.TextStyleDef),
	}
}

// optFloatJSON flattens an Opt into a nullable JSON number.
func optFloatJSON(o gui.Opt[float32]) *float32 {
	v, ok := o.Value()
	if !ok {
		return nil
	}
	return &v
}

// optFloatFromJSON is the inverse of optFloatJSON.
func optFloatFromJSON(p *float32) gui.Opt[float32] {
	if p == nil {
		return gui.Opt[float32]{}
	}
	return gui.SomeF(*p)
}

func (cfg themeCfgJSON) toThemeCfg() gui.ThemeCfg {
	return gui.ThemeCfg{
		Name:              cfg.Name,
		ColorBackground:   cfg.ColorBackground.toColor(),
		ColorPanel:        cfg.ColorPanel.toColor(),
		ColorInterior:     cfg.ColorInterior.toColor(),
		ColorHover:        cfg.ColorHover.toColor(),
		ColorFocus:        cfg.ColorFocus.toColor(),
		ColorActive:       cfg.ColorActive.toColor(),
		ColorBorder:       cfg.ColorBorder.toColor(),
		ColorBorderFocus:  cfg.ColorBorderFocus.toColor(),
		ColorSeparator:    cfg.ColorSeparator.toColor(),
		ColorSelect:       cfg.ColorSelect.toColor(),
		ColorTextOnSelect: cfg.ColorTextOnSelect.toColor(),
		TitlebarDark:      cfg.TitlebarDark,
		SizeBorder:        cfg.SizeBorder,
		Radius:            cfg.Radius,
		RadiusSteps:       gui.Steps(cfg.RadiusSteps),
		Padding:           cfg.Padding.toPadding(),
		PaddingSteps:      gui.Steps(cfg.PaddingSteps),
		SizeScrollbar:     cfg.SizeScrollbar,
		SizeScrollbarGap:  optFloatFromJSON(cfg.SizeScrollbarGap),
		TextStyleDef:      cfg.TextStyleDef.toTextStyle(),
	}
}

func colorJSONFromColor(c gui.Color) colorJSON {
	return colorJSON{R: c.R, G: c.G, B: c.B, A: c.A}
}

func (c colorJSON) toColor() gui.Color {
	return gui.RGBA(c.R, c.G, c.B, c.A)
}

func affineTransformJSONFromGlyph(
	t *glyph.AffineTransform,
) *affineTransformJSON {
	if t == nil {
		return nil
	}
	return &affineTransformJSON{
		XX: t.XX, XY: t.XY, YX: t.YX, YY: t.YY, X0: t.X0, Y0: t.Y0,
	}
}

func (t *affineTransformJSON) toGlyph() *glyph.AffineTransform {
	if t == nil {
		return nil
	}
	return &glyph.AffineTransform{
		XX: t.XX, XY: t.XY, YX: t.YX, YY: t.YY, X0: t.X0, Y0: t.Y0,
	}
}

func gradientConfigJSONFromGlyph(
	g *glyph.GradientConfig,
) *gradientConfigJSON {
	if g == nil {
		return nil
	}
	stops := make([]gradientStopJSON, 0, len(g.Stops))
	for _, stop := range g.Stops {
		stops = append(stops, gradientStopJSON{
			Color:    colorJSON{R: stop.Color.R, G: stop.Color.G, B: stop.Color.B, A: stop.Color.A},
			Position: stop.Position,
		})
	}
	return &gradientConfigJSON{
		Stops:     stops,
		Direction: g.Direction,
	}
}

func (g *gradientConfigJSON) toGlyph() *glyph.GradientConfig {
	if g == nil {
		return nil
	}
	stops := make([]glyph.GradientStop, 0, len(g.Stops))
	for _, stop := range g.Stops {
		stops = append(stops, glyph.GradientStop{
			Color: glyph.Color{
				R: stop.Color.R,
				G: stop.Color.G,
				B: stop.Color.B,
				A: stop.Color.A,
			},
			Position: stop.Position,
		})
	}
	return &glyph.GradientConfig{
		Stops:     stops,
		Direction: g.Direction,
	}
}

func textStyleJSONFromTextStyle(ts gui.TextStyle) textStyleJSON {
	return textStyleJSON{
		Family:          ts.Family,
		Color:           colorJSONFromColor(ts.Color),
		BgColor:         colorJSONFromColor(ts.BgColor),
		Size:            ts.Size,
		LineSpacing:     ts.LineSpacing,
		LetterSpacing:   ts.LetterSpacing,
		Align:           ts.Align,
		Underline:       ts.Underline,
		Strikethrough:   ts.Strikethrough,
		RotationRadians: ts.RotationRadians,
		AffineTransform: affineTransformJSONFromGlyph(ts.AffineTransform),
		Gradient:        gradientConfigJSONFromGlyph(ts.Gradient),
		StrokeWidth:     ts.StrokeWidth,
		StrokeColor:     colorJSONFromColor(ts.StrokeColor),
	}
}

func (ts textStyleJSON) toTextStyle() gui.TextStyle {
	return gui.TextStyle{
		Family:          ts.Family,
		Color:           ts.Color.toColor(),
		BgColor:         ts.BgColor.toColor(),
		Size:            ts.Size,
		LineSpacing:     ts.LineSpacing,
		LetterSpacing:   ts.LetterSpacing,
		Align:           ts.Align,
		Underline:       ts.Underline,
		Strikethrough:   ts.Strikethrough,
		RotationRadians: ts.RotationRadians,
		AffineTransform: ts.AffineTransform.toGlyph(),
		Gradient:        ts.Gradient.toGlyph(),
		StrokeWidth:     ts.StrokeWidth,
		StrokeColor:     ts.StrokeColor.toColor(),
	}
}
