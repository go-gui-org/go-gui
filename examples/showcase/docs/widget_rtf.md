Mixed styles, links, abbreviations, footnotes, and decorations within a single
text block. Build a paragraph from `RichTextRun` slices rendered by `gui.RTF`.

## Usage

```go
t := gui.CurrentTheme()
gui.RTF(gui.RTFCfg{
    RichText: gui.RichText{
        Runs: []gui.RichTextRun{
            gui.RichRun("Normal, ", t.TextStyleBody),
            gui.RichRun("bold, ", t.TextStyleTitleSmall),
            gui.RichRun("italic", t.TextStyleBody.Italic()),
        },
    },
})
```

## With Links and Abbreviations

```go
gui.RTF(gui.RTFCfg{
    RichText: gui.RichText{
        Runs: []gui.RichTextRun{
            gui.RichRun("Visit ", t.TextStyleBody),
            gui.RichLink("Go docs", "https://go.dev", t.TextStyleBody),
            gui.RichRun(". ", t.TextStyleBody),
            gui.RichAbbr("HTML", "HyperText Markup Language", t.TextStyleBody),
        },
    },
    Mode: gui.TextModeWrap,
})
```

## Run Helpers

| Helper                             | Description                              |
| ---------------------------------- | ---------------------------------------- |
| `RichRun(text, style)`             | Styled text run                          |
| `RichLink(text, url, style)`       | Hyperlink (auto underline + theme color) |
| `RichAbbr(text, expansion, style)` | Abbreviation with tooltip                |
| `RichBr()`                         | Line break                               |

## Text Decorations

Set `Underline` or `Strikethrough` on a `TextStyle`:

```go
gui.RichRun("underlined", gui.TextStyle{
    Color: t.TextStyleBody.Color, Size: t.TextStyleBody.Size,
    Underline: true,
})
```

## Key Properties

| Property      | Type       | Description                                                              |
| ------------- | ---------- | ------------------------------------------------------------------------ |
| RichText      | RichText   | Runs of styled text                                                      |
| MinWidth      | float32    | Minimum block width                                                      |
| Mode          | TextMode   | Line handling; zero is single line, `TextModeWrap` wraps                 |
| HangingIndent | float32    | Negative indent for wrapped lines                                        |
| Clip          | bool       | Clip text to bounds                                                      |
| BaseTextStyle | *TextStyle | Style under the runs and source of line spacing; nil takes the first run |
| Focusable     | bool       | Turns on focus and text selection (needs a non-empty ID)                 |
| Disabled      | bool       | Disable interaction                                                      |
| Invisible     | bool       | Hides the view; it takes no space                                        |
| FocusSkip     | bool       | Skip in tab-order navigation                                             |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
