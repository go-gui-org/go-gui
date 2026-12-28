package main

import (
	"strings"

	"github.com/go-gui-org/go-glyph"
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/highlight"
)

func demoText(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	wrapSample := "Wrap mode collapses repeated spaces and wraps words to fit the available width."
	keepSpacesSample := "wrap_keep_spaces keeps    repeated spaces.\nColumns:\nName\tRole\nAlex\tDesigner\nRiley\tEngineer"
	emojiSample := "Emoji: 😀🚀🎉👍🏽👩‍💻🧑‍🚀"
	graphemeSample := "Multi-grapheme: 👨‍👩‍👧‍👦🇺🇸1️⃣ café"
	i18nSample := "i18n: English | Español | العربية | हिन्दी | 日本語 | 한국어 | עברית | ไทย"

	content := []gui.View{
		gui.Text(gui.TextCfg{
			ID:        "text-intro",
			Text:      "Text supports style variants, alignment, wrapping modes, tabs, and selection/copy.",
			TextStyle: t.TextStyleBodySmall,
			Mode:      gui.TextModeWrap,
		}),
		gui.Row(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Spacing: gui.SpacingMedium,
			Padding: gui.NoPadding,
			VAlign:  gui.VAlignMiddle,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "Body text", TextStyle: t.TextStyleBody}),
				gui.Text(gui.TextCfg{Text: "TitleSmall text", TextStyle: t.TextStyleTitleSmall}),
				gui.Text(gui.TextCfg{Text: "Italic body text", TextStyle: t.TextStyleBody.Italic()}),
				gui.Text(gui.TextCfg{Text: "Code text", TextStyle: t.TextStyleCode}),
			},
		}),
		gui.Row(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Spacing: gui.SpacingMedium,
			Padding: gui.NoPadding,
			VAlign:  gui.VAlignMiddle,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text: "Underlined",
					TextStyle: gui.TextStyle{
						Color:     t.TextStyleBody.Color,
						Size:      t.TextStyleBody.Size,
						Underline: true,
					},
				}),
				gui.Text(gui.TextCfg{
					Text: "Strikethrough",
					TextStyle: gui.TextStyle{
						Color:         t.TextStyleBody.Color,
						Size:          t.TextStyleBody.Size,
						Strikethrough: true,
					},
				}),
				gui.Text(gui.TextCfg{
					Text: "Background color",
					TextStyle: gui.TextStyle{
						Color:   gui.White,
						Size:    t.TextStyleBody.Size,
						BgColor: gui.RGB(27, 54, 93),
					},
				}),
			},
		}),
		textDemoCard("", "Emoji, Multi-grapheme, and i18n", 0, []gui.View{
			gui.Text(gui.TextCfg{Text: emojiSample, TextStyle: t.TextStyleBody, Mode: gui.TextModeWrap}),
			gui.Text(gui.TextCfg{Text: graphemeSample, TextStyle: t.TextStyleBody, Mode: gui.TextModeWrap}),
			gui.Text(gui.TextCfg{Text: i18nSample, TextStyle: t.TextStyleBody, Mode: gui.TextModeWrap}),
			gui.Text(gui.TextCfg{
				Text:   "RTL sample: العربية עברית",
				Mode:   gui.TextModeWrap,
				Sizing: gui.FillFit,
				TextStyle: gui.TextStyle{
					Color: t.TextStyleBody.Color,
					Size:  t.TextStyleBody.Size,
					Align: gui.TextAlignRight,
				},
			}),
		}),
		gui.Row(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Spacing: gui.SpacingMedium,
			Padding: gui.NoPadding,
			VAlign:  gui.VAlignTop,
			Content: []gui.View{
				textDemoCard("", "mode: .wrap + alignment", 260, []gui.View{
					gui.Text(gui.TextCfg{
						ID:        "text-wrap-sample",
						Text:      wrapSample,
						Mode:      gui.TextModeWrap,
						Sizing:    gui.FillFit,
						TextStyle: gui.TextStyle{Color: t.TextStyleBodySmall.Color, Size: t.TextStyleBodySmall.Size, Align: gui.TextAlignLeft},
					}),
					gui.Text(gui.TextCfg{
						Text:      "Center aligned text",
						Mode:      gui.TextModeWrap,
						Sizing:    gui.FillFit,
						TextStyle: gui.TextStyle{Color: t.TextStyleBodySmall.Color, Size: t.TextStyleBodySmall.Size, Align: gui.TextAlignCenter},
					}),
					gui.Text(gui.TextCfg{
						Text:      "Right aligned text",
						Mode:      gui.TextModeWrap,
						Sizing:    gui.FillFit,
						TextStyle: gui.TextStyle{Color: t.TextStyleBodySmall.Color, Size: t.TextStyleBodySmall.Size, Align: gui.TextAlignRight},
					}),
				}),
				textDemoCard("", "mode: .wrap_keep_spaces", 260, []gui.View{
					gui.Text(gui.TextCfg{
						ID:        "text-wrap-keep-spaces",
						Text:      keepSpacesSample,
						Mode:      gui.TextModeWrapKeepSpaces,
						Sizing:    gui.FillFit,
						TabSize:   8,
						TextStyle: t.TextStyleCode,
					}),
				}),
			},
		}),
		textDemoCard("", "mode: .ellipsis", 180, []gui.View{ellipsizedLabel()}),
		textDemoCard("", "", 0, []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Focus/select/copy: click inside block, drag selection, then Cmd/Ctrl+C.",
				TextStyle: t.TextStyleBodySmall,
				Mode:      gui.TextModeWrap,
			}),
			gui.Text(gui.TextCfg{
				ID:        "text-selectable-block",
				Focusable: true,
				FocusSkip: false,
				Mode:      gui.TextModeMultiline,
				Sizing:    gui.FillFit,
				Text:      "Selectable text block\n- Click to focus\n- Drag to select range\n- Copy with Cmd/Ctrl+C",
				TextStyle: gui.TextStyle{
					Color:   t.TextStyleBody.Color,
					Size:    t.TextStyleBody.Size,
					BgColor: t.ColorPanel,
				},
			}),
		}),
	}

	content = append(content,
		textDemoCard("", "Transforms", 0, []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFixed,
				Height:  t.TextStyleBody.Bold().Size * 4,
				Padding: gui.NoPadding,
				VAlign:  gui.VAlignTop,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						ID:   "text-transform-rotation",
						Text: "Rotated text via TextStyle.RotationRadians",
						TextStyle: gui.TextStyle{
							Color:           t.TextStyleBody.Bold().Color,
							Size:            t.TextStyleBody.Bold().Size,
							Typeface:        t.TextStyleBody.Bold().Typeface,
							RotationRadians: 0.35,
						},
					}),
				},
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFixed,
				Height:  t.TextStyleBody.Bold().Size * 4,
				Padding: gui.NoPadding,
				VAlign:  gui.VAlignTop,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						ID:   "text-transform-affine",
						Text: "Affine text: skew + translate",
						TextStyle: gui.TextStyle{
							Color:    t.TextStyleBody.Bold().Color,
							Size:     t.TextStyleBody.Bold().Size,
							Typeface: t.TextStyleBody.Bold().Typeface,
							AffineTransform: &glyph.AffineTransform{
								XX: 1.0,
								XY: -0.35,
								YX: 0.15,
								YY: 1.0,
								X0: 24,
								Y0: 0,
							},
						},
					}),
				},
			}),
		}),
		textDemoCard("", "Gradient Text", 0, []gui.View{
			gui.Text(gui.TextCfg{
				ID:   "text-gradient-horizontal",
				Text: "Horizontal Rainbow Gradient",
				Mode: gui.TextModeWrap,
				TextStyle: gui.TextStyle{
					Color:    t.TextStyleTitle.Color,
					Size:     t.TextStyleTitle.Size,
					Typeface: t.TextStyleTitle.Typeface,
					Gradient: &glyph.GradientConfig{
						Direction: glyph.GradientHorizontal,
						Stops: []glyph.GradientStop{
							{Color: glyph.Color{R: 255, G: 0, B: 0, A: 255}, Position: 0.0},
							{Color: glyph.Color{R: 255, G: 200, B: 0, A: 255}, Position: 0.33},
							{Color: glyph.Color{R: 0, G: 180, B: 255, A: 255}, Position: 0.66},
							{Color: glyph.Color{R: 180, G: 0, B: 255, A: 255}, Position: 1.0},
						},
					},
				},
			}),
			gui.Text(gui.TextCfg{
				ID:   "text-gradient-vertical",
				Text: "Vertical Sunset Gradient",
				Mode: gui.TextModeWrap,
				TextStyle: gui.TextStyle{
					Color:    t.TextStyleTitle.Color,
					Size:     t.TextStyleTitle.Size,
					Typeface: t.TextStyleTitle.Typeface,
					Gradient: &glyph.GradientConfig{
						Direction: glyph.GradientVertical,
						Stops: []glyph.GradientStop{
							{Color: glyph.Color{R: 255, G: 100, B: 100, A: 255}, Position: 0.0},
							{Color: glyph.Color{R: 255, G: 200, B: 80, A: 255}, Position: 0.5},
							{Color: glyph.Color{R: 180, G: 80, B: 200, A: 255}, Position: 1.0},
						},
					},
				},
			}),
		}),
		textDemoCard("", "Outlined & Hollow Text", 0, []gui.View{
			gui.Text(gui.TextCfg{
				Text: "Outlined text (fill + stroke)",
				Mode: gui.TextModeWrap,
				TextStyle: gui.TextStyle{
					Color:       t.TextStyleTitle.Color,
					Size:        t.TextStyleTitle.Size,
					Typeface:    t.TextStyleTitle.Typeface,
					StrokeWidth: 1.5,
					StrokeColor: gui.Red,
				},
			}),
			gui.Text(gui.TextCfg{
				Text: "Hollow text (stroke only)",
				Mode: gui.TextModeWrap,
				TextStyle: gui.TextStyle{
					Color:       gui.ColorTransparent,
					Size:        t.TextStyleTitle.Size,
					Typeface:    t.TextStyleTitle.Typeface,
					StrokeWidth: 1.5,
					StrokeColor: t.TextStyleDef.Color,
				},
			}),
		}),
		textDemoCard("", "Curved Text (SVG textPath)", 0, []gui.View{
			gui.Svg(gui.SvgCfg{
				ID: "text-curved-svg",
				SvgData: `<svg viewBox="0 0 500 100" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <path id="curve" d="M20,80 Q250,10 480,80" fill="none"/>
  </defs>
  <text font-size="18" fill="#3399cc" font-weight="600">
    <textPath href="#curve" startOffset="50%" text-anchor="middle">Text flowing along a curved path</textPath>
  </text>
</svg>`,
				Width:  500,
				Height: 100,
			}),
		}),
	)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingSmall,
		Padding: gui.NoPadding,
		Content: content,
	})
}

func textDemoCard(
	id, title string,
	width float32,
	content []gui.View,
) gui.View {
	t := gui.CurrentTheme()
	items := content
	if title != "" {
		items = append([]gui.View{
			gui.Text(gui.TextCfg{Text: title, TextStyle: t.TextStyleBodySmall.Bold()}),
		}, content...)
	}
	cfg := gui.ContainerCfg{
		ID:          id,
		Sizing:      gui.FillFit,
		Color:       t.ColorPanel,
		ColorBorder: t.ColorBorder,
		SizeBorder:  gui.BorderThin,
		Padding:     t.PaddingSmall,

		Spacing: gui.SpacingSmall,
		Content: items,
	}
	if width > 0 {
		cfg.Width = width
		cfg.Sizing = gui.FixedFit
	}
	return gui.Column(cfg)
}

// doc:snippet-begin text-ellipsis
// Ellipsis lets the layout narrow a single-line label below its content,
// which then ends in an ellipsis. Ignored in wrap modes and for
// IsPassword; a running typewriter reveal defers the cut.

func ellipsizedLabel() gui.View {
	t := gui.CurrentTheme()
	return gui.Text(gui.TextCfg{
		Text:      "A label too long for its column",
		Ellipsis:  true,
		TextStyle: t.TextStyleBody,
	})
}

// doc:snippet-end text-ellipsis

func demoRtf(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Click any block to focus it, drag to select, Cmd/Ctrl+C to copy.",
				TextStyle: t.TextStyleCaption,
				Mode:      gui.TextModeWrap,
			}),

			// Mixed inline styles in a single paragraph
			sectionLabel(t, "Mixed Inline Styles"),
			gui.RTF(gui.RTFCfg{
				ID:        "rtf-inline-styles",
				Focusable: true,
				Mode:      gui.TextModeWrap,
				RichText: gui.RichText{
					Runs: []gui.RichTextRun{
						gui.RichRun("Rich text supports ", t.TextStyleBody),
						gui.RichRun("bold", t.TextStyleTitleSmall),
						gui.RichRun(", ", t.TextStyleBody),
						gui.RichRun("italic", t.TextStyleBody.Italic()),
						gui.RichRun(", ", t.TextStyleBody),
						gui.RichRun("monospace", t.TextStyleCode),
						gui.RichRun(", and ", t.TextStyleBody),
						gui.RichRun("colored", gui.TextStyle{
							Color: gui.ColorFromString("#3b82f6"),
							Size:  t.TextStyleBody.Size,
						}),
						gui.RichRun(" text in a single paragraph.", t.TextStyleBody),
					},
				},
			}),

			line(),

			// Underline and strikethrough
			sectionLabel(t, "Decorations"),
			gui.RTF(gui.RTFCfg{
				ID:        "rtf-decorations",
				Focusable: true,
				Mode:      gui.TextModeWrap,
				RichText: gui.RichText{
					Runs: []gui.RichTextRun{
						gui.RichRun("Underlined", gui.TextStyle{
							Color: t.TextStyleBody.Color, Size: t.TextStyleBody.Size,
							Underline: true,
						}),
						gui.RichRun(" and ", t.TextStyleBody),
						gui.RichRun("strikethrough", gui.TextStyle{
							Color: t.TextStyleBody.Color, Size: t.TextStyleBody.Size,
							Strikethrough: true,
						}),
						gui.RichRun(" within a single text block.", t.TextStyleBody),
					},
				},
			}),

			line(),

			// Clickable link
			sectionLabel(t, "Links & Abbreviations"),
			gui.RTF(gui.RTFCfg{
				ID:        "rtf-links",
				Focusable: true,
				Mode:      gui.TextModeWrap,
				RichText: gui.RichText{
					Runs: []gui.RichTextRun{
						gui.RichRun("Visit the ", t.TextStyleBody),
						// A RichTextRun literal, not gui.RichLink:
						// RichLink owns the link color (the theme's
						// select color), so a run that carries its
						// own color builds the struct directly.
						{
							Text: "Go-Gui repository",
							Link: "https://github.com/go-gui-org/go-gui",
							Style: gui.TextStyle{
								Color:     gui.ColorFromString("#3b82f6"),
								Size:      t.TextStyleBody.Size,
								Underline: true,
							},
						},
						gui.RichRun(" for more info. ", t.TextStyleBody),
						gui.RichAbbr("RTF", "Rich Text Format", t.TextStyleTitleSmall),
						gui.RichRun(" stands for Rich Text Format.", t.TextStyleBody),
					},
				},
			}),

			line(),

			// Multi-line with breaks
			sectionLabel(t, "Line Breaks"),
			gui.RTF(gui.RTFCfg{
				ID:        "rtf-line-breaks",
				Focusable: true,
				Mode:      gui.TextModeWrap,
				RichText: gui.RichText{
					Runs: []gui.RichTextRun{
						gui.RichRun("First line of text.", t.TextStyleBody),
						gui.RichBr(),
						gui.RichRun("Second line after a break.", t.TextStyleBody),
						gui.RichBr(),
						gui.RichRun("Third line with ", t.TextStyleBody),
						gui.RichRun("mixed styles", t.TextStyleTitleSmall),
						gui.RichRun(".", t.TextStyleBody),
					},
				},
			}),
		},
	})
}

func demoMarkdown(w *gui.Window) gui.View {
	style := gui.DefaultMarkdownStyle()
	style.CodeHighlighter = highlight.Default()
	return w.Markdown(gui.MarkdownCfg{
		ID:          "showcase_markdown",
		Focusable:   true,
		Style:       style,
		Padding:     gui.NoPadding,
		Source:      embeddedText("docs/markdown_demo.md"),
		RenderBlock: renderMarkdownCallout,
		// The demo document is embedded in the binary, so it is
		// trusted: let its gopher image download (#1105).
		AllowRemoteImages: true,
	})
}

// calloutMarkers are the blockquote prefixes the showcase promotes to
// a callout, each with the theme color it tints. The convention is the
// app's: markdown has no callouts, and RenderBlock is what lets an app
// add one without rewriting the source string.
var calloutMarkers = []struct {
	marker string
	label  string
	color  func(gui.Theme) gui.Color
}{
	{"[!NOTE]", "Note",
		func(t gui.Theme) gui.Color { return t.ColorAccentSubtle }},
	{"[!WARNING]", "Warning",
		func(t gui.Theme) gui.Color { return t.ColorWarningSubtle }},
	{"[!TIP]", "Tip",
		func(t gui.Theme) gui.Color { return t.ColorSuccessSubtle }},
}

// renderMarkdownCallout is the showcase's MarkdownCfg.RenderBlock. It
// claims blockquotes whose text opens with a known marker and returns
// a tinted panel; everything else returns ok=false and takes the
// default renderer.
//
// The body renders as plain text rather than as el.Content, because
// the marker has to come off the front and trimming it out of styled
// runs is more machinery than a demo needs. A hook that must keep
// inline styling would slice el.Content instead.
func renderMarkdownCallout(
	w *gui.Window, el gui.MarkdownElement,
) (gui.View, bool) {
	if el.Kind != gui.MarkdownKindBlockquote {
		return nil, false
	}
	text := strings.TrimSpace(el.PlainText)
	for _, c := range calloutMarkers {
		body, found := strings.CutPrefix(text, c.marker)
		if !found {
			continue
		}
		t := w.Theme()
		return gui.Column(gui.ContainerCfg{
			// Index, not the marker: two notes in one document would
			// otherwise claim the same identity.
			ID:      gui.ScopeIDN(el.DocID, "callout", el.Index),
			Sizing:  gui.FillFit,
			Padding: gui.PadAll(t.SpacingMedium),
			Spacing: gui.SpacingSmall,
			// The tint is the whole signal, so no border: a container
			// reserves border space whether or not it paints one, and
			// an unset SizeBorder would inherit the theme's and add
			// height for a line this design does not draw.
			SizeBorder: gui.NoBorder,
			Radius:     gui.RadiusMedium,
			Color:      c.color(t),
			A11YRole:   gui.AccessRoleGroup,
			A11YCfg:    gui.A11YCfg{A11YLabel: c.label},
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      c.label,
					TextStyle: t.TextStyleBodySmall.Bold(),
				}),
				gui.Text(gui.TextCfg{
					Text: strings.TrimSpace(body),
					Mode: gui.TextModeWrap,
				}),
			},
		}), true
	}
	return nil, false
}

func sectionLabel(t gui.Theme, text string) gui.View {
	return gui.Text(gui.TextCfg{Text: text, TextStyle: t.TextStyleTitleSmall})
}
