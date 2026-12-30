package main

import (
	"os"
	"strings"
	"testing"
)

// Guides quote Go sources so a reader can paste the block and have
// it compile. Nothing enforces that on its own: a guide is markdown
// and the source is Go, and an edit to either is invisible to the
// other. This test is the enforcement. It fails when a marked region
// and its quoted block stop being byte-identical, in whichever
// direction the drift happened.

// snippetEntry pins one marked region to every guide quoting it.
// The repo keeps mirrors of some guides (showcase embedded copies
// plus docs/), so each entry lists all of them; a fix that lands in
// one and not the other is exactly the drift this catches.
type snippetEntry struct {
	sourceFile string
	// beginMark and endMark bound the quoted region. When both are
	// empty the guide quotes the whole file, so the source needs no
	// markers. The get_started example uses this: markers would add
	// noise to the first file a new reader opens.
	beginMark string
	endMark   string
	// anchor is a substring the marked region must contain. It
	// catches the markers drifting off the code they pin.
	anchor string
	// heading keys the quoted fence in each guide, so adding a
	// snippet earlier in a guide does not silently retarget this.
	heading string
	guides  []string
}

var snippetEntries = []snippetEntry{
	{
		sourceFile: "../icons/main.go",
		beginMark:  "// doc:snippet-begin icon-cfg",
		endMark:    "// doc:snippet-end icon-cfg",
		anchor:     "gui.Icon(gui.IconCfg{SvgData: heartSvg",
		heading:    "## How it works",
		guides: []string{
			"../icons/README.md",
		},
	},
	{
		sourceFile: "../icons/main.go",
		beginMark:  "// doc:snippet-begin custom-icon-font",
		endMark:    "// doc:snippet-end custom-icon-font",
		anchor:     "gui.RegisterAppFontBytes(fontData)",
		heading:    "## Custom icon font",
		guides: []string{
			"../icons/README.md",
		},
	},
	{
		sourceFile: "../../gui/icon_doc_example_test.go",
		beginMark:  "// doc:snippet-begin icon-cfg-guide",
		endMark:    "// doc:snippet-end icon-cfg-guide",
		anchor:     "func iconViews(",
		heading:    "## IconCfg and Icon",
		guides:     []string{"docs/widget_icons.md"},
	},
	{
		sourceFile: "../../gui/icon_doc_example_test.go",
		beginMark:  "// doc:snippet-begin theme-picker-icon",
		endMark:    "// doc:snippet-end theme-picker-icon",
		anchor:     "func moonPicker(",
		heading:    "## Custom Icon",
		guides:     []string{"docs/widget_theme_picker.md"},
	},
	{
		sourceFile: "../../gui/theme_doc_example_test.go",
		beginMark:  "// doc:snippet-begin register-theme",
		endMark:    "// doc:snippet-end register-theme",
		anchor:     "gui.ThemeRegister(ocean)",
		heading:    "## Register Your Own Theme",
		guides: []string{
			"docs/widget_theme_gen.md",
			"docs/widget_theme_picker.md",
		},
	},
	{
		sourceFile: "../../gui/icon_doc_example_test.go",
		beginMark:  "// doc:snippet-begin combobox-option-icons",
		endMark:    "// doc:snippet-end combobox-option-icons",
		anchor:     "func placeOptions(",
		heading:    "## Option Icons",
		guides:     []string{"docs/widget_combobox.md"},
	},
	{
		sourceFile: "../../gui/badge_doc_example_test.go",
		beginMark:  "// doc:snippet-begin badge-border",
		endMark:    "// doc:snippet-end badge-border",
		anchor:     "func paidBadge(",
		heading:    "## Border",
		guides:     []string{"docs/widget_badge.md"},
	},
	{
		sourceFile: "../../gui/select_detail_doc_example_test.go",
		beginMark:  "// doc:snippet-begin select-option-detail",
		endMark:    "// doc:snippet-end select-option-detail",
		anchor:     "func runtimeOptions(",
		heading:    "## Option Details",
		guides: []string{
			"docs/widget_select.md",
			"docs/widget_combobox.md",
		},
	},
	{
		sourceFile: "../../gui/icon_doc_example_test.go",
		beginMark:  "// doc:snippet-begin tree-disclosure-icons",
		endMark:    "// doc:snippet-end tree-disclosure-icons",
		anchor:     "func filesTree(",
		heading:    "## Disclosure Icons",
		guides:     []string{"docs/widget_tree.md"},
	},
	{
		sourceFile: "../../gui/icon_doc_example_test.go",
		beginMark:  "// doc:snippet-begin expand-panel-disclosure-icons",
		endMark:    "// doc:snippet-end expand-panel-disclosure-icons",
		anchor:     "func shippingPanel(",
		heading:    "## Disclosure Icons",
		guides:     []string{"docs/widget_expand_panel.md"},
	},
	{
		sourceFile: "../html_preview/main.go",
		beginMark:  "// doc:snippet-begin html-preview",
		endMark:    "// doc:snippet-end html-preview",
		anchor:     "return w.HTML(gui.MarkdownCfg{",
		heading:    "## How it works",
		guides: []string{
			"../html_preview/README.md",
		},
	},
	{
		sourceFile: "../visibility/main.go",
		beginMark:  "// doc:snippet-begin visibility-event",
		endMark:    "// doc:snippet-end visibility-event",
		anchor:     "e.Type != gui.EventVisibilityChanged",
		heading:    "## How it works",
		guides: []string{
			"../visibility/README.md",
		},
	},
	{
		sourceFile: "../keep_awake/main.go",
		beginMark:  "// doc:snippet-begin keep-awake",
		endMark:    "// doc:snippet-end keep-awake",
		anchor:     "app.release[i] = w.KeepAwake(",
		heading:    "## How it works",
		guides: []string{
			"../keep_awake/README.md",
		},
	},
	{
		sourceFile: "sound_player.go",
		beginMark:  "// doc:snippet-begin player",
		endMark:    "// doc:snippet-end player",
		anchor:     "func (p cueSoundPlayer) PlaySound(",
		heading:    "## A real player",
		guides: []string{
			"docs/widget_sound.md",
			"../../docs/widget-sound.md",
		},
	},
	{
		sourceFile: "../../gui/golden_example_test.go",
		beginMark:  "// doc:snippet-begin golden",
		endMark:    "// doc:snippet-end golden",
		anchor:     "w.TestGolden(t, gui.GoldenCfg{Name: ",
		heading:    "## Golden appearance tests",
		guides: []string{
			"../../docs/dx-cheat-sheet.md",
		},
	},
	{
		sourceFile: "../../gui/window_stream_example_test.go",
		beginMark:  "// doc:snippet-begin stream",
		endMark:    "// doc:snippet-end stream",
		anchor:     "func ExampleStream()",
		heading:    "## Streaming background data into a window",
		guides: []string{
			"../../docs/dx-cheat-sheet.md",
		},
	},
	{
		sourceFile: "demo_typography.go",
		beginMark:  "// doc:snippet-begin typography-scale",
		endMark:    "// doc:snippet-end typography-scale",
		anchor:     "func typographyScaleSpecimens(",
		heading:    "## Read the scale",
		guides: []string{
			"docs/widget_typography.md",
			"../../docs/typography.md",
		},
	},
	{
		sourceFile: "../app_manifest/main.go",
		beginMark:  "// doc:snippet-begin appinfo-embed",
		endMark:    "// doc:snippet-end appinfo-embed",
		anchor:     "AppInfo: info,",
		heading:    "## Reading the manifest at run time",
		guides: []string{
			"../../docs/deployment.md",
		},
	},
	{
		sourceFile: "../single_instance/main.go",
		beginMark:  "// doc:snippet-begin single-instance",
		endMark:    "// doc:snippet-end single-instance",
		anchor:     "lock.Attach(app)",
		heading:    "## The code",
		guides: []string{
			"../single_instance/README.md",
		},
	},
	{
		sourceFile: "../settings/main.go",
		beginMark:  "// doc:snippet-begin settings-store",
		endMark:    "// doc:snippet-end settings-store",
		anchor:     "gui.LoadSettings(w, &app.Settings)",
		heading:    "## App settings",
		guides: []string{
			"../../docs/dx-cheat-sheet.md",
		},
	},
	{
		sourceFile: "../transforms/main.go",
		beginMark:  "// doc:snippet-begin transforms-badge",
		endMark:    "// doc:snippet-end transforms-badge",
		anchor:     "Transform:  gui.Rotate(-12),",
		heading:    "## View transforms",
		guides: []string{
			"../../docs/dx-cheat-sheet.md",
		},
	},
	{
		sourceFile: "../../gui/toast_anchor_example_test.go",
		beginMark:  "// doc:snippet-begin toast-anchor",
		endMark:    "// doc:snippet-end toast-anchor",
		anchor:     "c.ToastAnchor = gui.Some(gui.ToastTopLeft)",
		heading:    "## Toast position",
		guides: []string{
			"../../docs/dx-cheat-sheet.md",
		},
	},
	{
		sourceFile: "../../gui/image_encoded_example_test.go",
		beginMark:  "// doc:snippet-begin encoded-image",
		endMark:    "// doc:snippet-end encoded-image",
		anchor:     `gui.RegisterEncodedImage("myapp/logo-v1", logoPNG)`,
		heading:    "## Encoded Bytes and `go:embed`",
		guides: []string{
			"docs/widget_image.md",
		},
	},
	{
		sourceFile: "../embedded_image/main.go",
		beginMark:  "// doc:snippet-begin embedded-image-register",
		endMark:    "// doc:snippet-end embedded-image-register",
		anchor:     "gui.RegisterEncodedImage(e.key, e.data)",
		heading:    "## How it works",
		guides: []string{
			"../embedded_image/README.md",
		},
	},
	{
		sourceFile: "../path_trim/main.go",
		beginMark:  "// doc:snippet-begin path-trim-draw",
		endMark:    "// doc:snippet-end path-trim-draw",
		anchor:     "s.mark.TrimTo(&s.trimmed, 0, s.progress)",
		heading:    "## How it works",
		guides: []string{
			"../path_trim/README.md",
		},
	},
	{
		sourceFile: "../stack/main.go",
		beginMark:  "// doc:snippet-begin stack-layers",
		endMark:    "// doc:snippet-end stack-layers",
		anchor:     "func stage(s *app, theme gui.Theme) gui.View",
		heading:    "## How it works",
		guides: []string{
			"../stack/README.md",
		},
	},
	{
		sourceFile: "../pixel_art/main.go",
		beginMark:  "// doc:snippet-begin pixel-art-draw",
		endMark:    "// doc:snippet-end pixel-art-draw",
		anchor:     "dc.SetImageFilter(gui.ImageFilterNearest)",
		heading:    "## How it works",
		guides: []string{
			"../pixel_art/README.md",
		},
	},
	{
		sourceFile: "../pixel_art/main.go",
		beginMark:  "// doc:snippet-begin pixel-art-widget",
		endMark:    "// doc:snippet-end pixel-art-widget",
		anchor:     "Filter: gui.ImageFilterNearest,",
		heading:    "## The Image widget",
		guides: []string{
			"../pixel_art/README.md",
		},
	},
	{
		sourceFile: "../stack/main.go",
		beginMark:  "// doc:snippet-begin stack-layers",
		endMark:    "// doc:snippet-end stack-layers",
		anchor:     "return gui.Stack(gui.ContainerCfg{",
		heading:    "## How it works",
		guides: []string{
			"../stack/README.md",
		},
	},
	{
		sourceFile: "../custom_shader/main.go",
		beginMark:  "// doc:snippet-begin custom-shader-rainbow",
		endMark:    "// doc:snippet-end custom-shader-rainbow",
		anchor:     "Animate: true,",
		heading:    "## Animated Shader",
		guides: []string{
			"docs/widget_shader.md",
		},
	},
	{
		sourceFile: "../custom_shader/main.go",
		beginMark:  "// doc:snippet-begin custom-shader-rainbow",
		endMark:    "// doc:snippet-end custom-shader-rainbow",
		anchor:     "cos(iTime + st.xyx",
		heading:    "## How it works",
		guides: []string{
			"../custom_shader/README.md",
		},
	},
	{
		sourceFile: "../custom_shader/main.go",
		beginMark:  "// doc:snippet-begin shaderport-tile",
		endMark:    "// doc:snippet-end shaderport-tile",
		anchor:     "Shader:  ringsShader,",
		heading:    "## Use the generated shader",
		guides: []string{
			"../../docs/shader-porting.md",
		},
	},
	{
		sourceFile: "../custom_shader/main.go",
		beginMark:  "// doc:snippet-begin shaderport-tile",
		endMark:    "// doc:snippet-end shaderport-tile",
		anchor:     "Shader:  ringsShader,",
		heading:    "## Ported from Shadertoy",
		guides: []string{
			"../custom_shader/README.md",
		},
	},
	{
		sourceFile: "demo_selection.go",
		beginMark:  "// doc:snippet-begin slider-thumb-styling",
		endMark:    "// doc:snippet-end slider-thumb-styling",
		anchor:     "ColorThumbBorder: t.ColorAccent,",
		heading:    "## Thumb Styling",
		guides:     []string{"docs/widget_slider.md"},
	},
	{
		sourceFile: "demo_text.go",
		beginMark:  "// doc:snippet-begin text-ellipsis",
		endMark:    "// doc:snippet-end text-ellipsis",
		anchor:     "A label too long for its column",
		heading:    "## Truncating Text",
		guides:     []string{"docs/widget_text.md"},
	},
	{
		sourceFile: "../../gui/backend/rune_example_test.go",
		beginMark:  "// doc:snippet-begin backend-rune",
		endMark:    "// doc:snippet-end backend-rune",
		anchor:     "backend.RunE(w)",
		heading:    "### Handle a startup failure",
		guides: []string{
			"../../docs/deployment.md",
		},
	},
	{
		sourceFile: "../get_started/main.go",
		anchor:     "func mainView(",
		heading:    "## It's just Go",
		guides: []string{
			"../../README.md",
		},
	},
}

// formGuideSnippets pins every Go block of the forms guide to
// gui/form_example_test.go (#1257): marker name, anchor, heading.
var formGuideSnippets = [][3]string{
	{"form-basic", "func signupView(w *gui.Window) gui.View {", "## Basic Usage"},
	{"form-widget-id", `WidgetID:       "signup-email",`, "## Linking a Field to Its Widget"},
	{"form-sync-validators", "func validatePassword(", "## Sync Validators"},
	{"form-async-validator", "func checkUsernameFree(", "## Async Validators"},
	{"form-cross-field", "func registerConfirm(", "## Cross-Field Validation"},
	{"form-issue-kinds", "gui.FormIssueWarning", "## Issue Codes and Kinds"},
	{"form-results", "w.FormFieldState(formID, fieldID)", "## Showing Validation Results"},
	{"form-reset", "func resetSignup(", "## Submit and Reset"},
	{"form-initial-value", "HasInitialValue: true,", "### InitialValue"},
	{"form-focus", "func submitAndFocusEmail(", "### Focus a Field"},
	{"form-allow-invalid", "AllowInvalidSubmit: true,", "## Allow Submit Despite Errors or Pending"},
	{"form-slots", "PendingSlot: func(p gui.FormPendingState) gui.View {", "## Custom Slots"},
}

func init() {
	for _, s := range formGuideSnippets {
		snippetEntries = append(snippetEntries, snippetEntry{
			sourceFile: "../../gui/form_example_test.go",
			beginMark:  "// doc:snippet-begin " + s[0],
			endMark:    "// doc:snippet-end " + s[0],
			anchor:     s[1],
			heading:    s[2],
			guides:     []string{"docs/widget_forms.md"},
		})
	}
}

// numericGuideSnippets pins the Go blocks of the number field guide to
// gui/numeric_doc_example_test.go (#1552), in the same form.
var numericGuideSnippets = [][3]string{
	{"numeric-basic", "func qtyField(", "## Usage"},
	{"numeric-show", "func showQty(", "## Text, Value and Locale"},
	{"numeric-fixed-format", "Number:   gui.LocaleEnUS.Number,", "### A Fixed Format"},
}

func init() {
	for _, s := range numericGuideSnippets {
		snippetEntries = append(snippetEntries, snippetEntry{
			sourceFile: "../../gui/numeric_doc_example_test.go",
			beginMark:  "// doc:snippet-begin " + s[0],
			endMark:    "// doc:snippet-end " + s[0],
			anchor:     s[1],
			heading:    s[2],
			guides:     []string{"docs/widget_numeric_input.md"},
		})
	}
}

// gridSourceGuideSnippets pins the Go blocks of the data source guides
// to gui/datagrid/data_source_doc_example_test.go (#1578): marker name,
// anchor, heading, guide.
var gridSourceGuideSnippets = [][4]string{
	{"source-paging", "DataSource:     app.Source,", "## Pages from a data source", "docs/widget_data_paging.md"},
	{"rows-paging", "PageIndex: app.Page,", "## Pages of rows in your app's memory", "docs/widget_data_paging.md"},
	{"source-follow-page", "OnPageChange: func(page int, ctx gui.EventCtx) {", "### Following the page", "docs/widget_data_paging.md"},
	{"source-own-bar", `datagrid.RetrySource(ctx.Window, "orders")`, "### Your own page bar", "docs/widget_data_paging.md"},
	{"source-paging", "DataSource:     app.Source,", "## Usage", "docs/widget_data_source.md"},
	{"source-paging", "DataSource:     app.Source,", "## With DataSource", "docs/widget_data_grid.md"},
	{"source-capabilities", "SupportsOffsetPagination: true,", "### Capabilities", "docs/widget_data_source.md"},
	{"source-by-position", "req.Page.(datagrid.GridOffsetPageReq)", "### Pages by position", "docs/widget_data_source.md"},
	{"source-by-cursor", "req.Page.(datagrid.GridCursorPageReq)", "### A complete example", "docs/widget_data_source.md"},
	{"source-editable-grid", "ShowCRUDToolbar: true,", "### The grid", "docs/widget_data_source.md"},
	{"source-save", "range req.NewRows", "### MutateData", "docs/widget_data_source.md"},
	{"refused-save", "stats := datagrid.GetCRUDStats(w, \"customers\")", "### When saving fails", "docs/widget_data_source.md"},
	{"source-reload", `datagrid.ReloadSource(ctx.Window, "customers")`, "## Data that changes outside the grid", "docs/widget_data_source.md"},
	{"source-orm-position", "FetchByPosition: p.fetch,", "### SQL pages by position", "docs/widget_data_source.md"},
	{"source-orm-cursor", "FetchByCursor: p.fetch,", "### SQL pages by cursor", "docs/widget_data_source.md"},
}

func init() {
	for _, s := range gridSourceGuideSnippets {
		snippetEntries = append(snippetEntries, snippetEntry{
			sourceFile: "../../gui/datagrid/data_source_doc_example_test.go",
			beginMark:  "// doc:snippet-begin " + s[0],
			endMark:    "// doc:snippet-end " + s[0],
			anchor:     s[1],
			heading:    s[2],
			guides:     []string{s[3]},
		})
	}
}

// fileDialogGuideSnippets pins the file dialog Go blocks of the dialog
// guide to gui/file_dialog_doc_example_test.go (#1690), in the same form.
var fileDialogGuideSnippets = [][3]string{
	{"file-dialog-open", "w.NativeOpenDialog(", "## File Dialogs"},
	{"file-dialog-filters", `Extensions: []string{"*"}`, "### File Type Filters"},
	{"file-dialog-save", `DefaultExtension: "txt",`, "### Default Extension"},
}

func init() {
	for _, s := range fileDialogGuideSnippets {
		snippetEntries = append(snippetEntries, snippetEntry{
			sourceFile: "../../gui/file_dialog_doc_example_test.go",
			beginMark:  "// doc:snippet-begin " + s[0],
			endMark:    "// doc:snippet-end " + s[0],
			anchor:     s[1],
			heading:    s[2],
			guides:     []string{"docs/widget_dialog.md"},
		})
	}
}

// markedRegion returns the source between the snippet markers, minus
// the marker's own explanatory comment block (which ends at the
// first blank line) and minus surrounding blank lines.
func markedRegion(
	t *testing.T,
	src, file, beginMark, endMark string,
) string {
	t.Helper()
	if strings.Count(src, beginMark) != 1 ||
		strings.Count(src, endMark) != 1 {
		t.Fatalf("%s must contain exactly one %q and one %q",
			file, beginMark, endMark)
	}
	_, rest, _ := strings.Cut(src, beginMark)
	body, _, _ := strings.Cut(rest, endMark)
	_, code, found := strings.Cut(body, "\n\n")
	if !found {
		t.Fatalf("%s: no blank line after the snippet marker comment",
			file)
	}
	return strings.Trim(code, "\n")
}

// guideSnippet returns the first fenced Go block that follows the
// entry's heading. Keyed on the heading rather than on block order.
func guideSnippet(
	t *testing.T,
	guide, doc, heading string,
) string {
	t.Helper()
	_, rest, found := strings.Cut(doc, heading)
	if !found {
		t.Fatalf("%s: no %q heading; the guide was restructured and "+
			"this test needs retargeting", guide, heading)
	}
	_, rest, found = strings.Cut(rest, "```go\n")
	if !found {
		t.Fatalf("%s: no Go code fence under %q", guide, heading)
	}
	block, _, found := strings.Cut(rest, "\n```")
	if !found {
		t.Fatalf("%s: unterminated Go code fence under %q", guide, heading)
	}
	return strings.Trim(block, "\n")
}

func TestGuideSnippetsMatchSource(t *testing.T) {
	for _, e := range snippetEntries {
		raw, err := os.ReadFile(e.sourceFile)
		if err != nil {
			t.Fatalf("read %s: %v", e.sourceFile, err)
		}
		want := strings.Trim(string(raw), "\n")
		if e.beginMark != "" || e.endMark != "" {
			want = markedRegion(t, string(raw), e.sourceFile,
				e.beginMark, e.endMark)
		}
		if !strings.Contains(want, e.anchor) {
			t.Fatalf("%s: marked region no longer contains %q; the "+
				"markers have drifted off the code they pin",
				e.sourceFile, e.anchor)
		}

		for _, guide := range e.guides {
			doc, errRead := os.ReadFile(guide)
			if errRead != nil {
				t.Errorf("read %s: %v", guide, errRead)
				continue
			}
			got := guideSnippet(t, guide, string(doc), e.heading)
			if got == want {
				continue
			}
			// Report the first differing line rather than dumping
			// both blocks twice: the fix is always to copy one
			// side over the other.
			gotLines := strings.Split(got, "\n")
			wantLines := strings.Split(want, "\n")
			for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
				g, w := "<missing>", "<missing>"
				if i < len(gotLines) {
					g = gotLines[i]
				}
				if i < len(wantLines) {
					w = wantLines[i]
				}
				if g == w {
					continue
				}
				t.Errorf("%s: snippet drifted from %s at block line %d\n"+
					"  guide:  %s\n  source: %s\n"+
					"fix: copy the region between the %q markers into "+
					"the guide's Go fence verbatim",
					guide, e.sourceFile, i+1, g, w, e.beginMark)
				break
			}
		}
	}
}
