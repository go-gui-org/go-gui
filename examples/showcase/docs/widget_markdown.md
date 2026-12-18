Render markdown strings with syntax highlighting, tables, blockquotes, math
(LaTeX via CodeCogs), and mermaid diagrams (via Kroki). Uses the built-in parser
and renders via RTF views internally.

## Usage

```go
w.Markdown(gui.MarkdownCfg{
    Source: "# Hello\n**Bold** and *italic*",
    Style:  gui.DefaultMarkdownStyle(),
})
```

## Custom Style

```go
style := gui.DefaultMarkdownStyle()
style.LinkColor = gui.ColorFromString("#3b82f6")
style.CodeBlockBG = gui.RGBA(30, 30, 30, 255)
w.Markdown(gui.MarkdownCfg{
    Source: src,
    Style:  style,
})
```

## Helpers

`gui.MarkdownToRichText(source, style)` runs the same parser and returns the
`RichText` the widget would render, for an app that wants the runs rather than
the view. In the `markdown` package, `markdown.RunsToText(runs)` flattens a run
list to its plain text and `markdown.HeadingSlug(text)` builds the anchor slug a
heading gets.

## Supported Elements

- Headings (H1–H6), paragraphs, line breaks
- **Bold**, _italic_, ~~strikethrough~~, `code`
- Ordered and unordered lists
- Tables with column alignment
- Fenced code blocks with syntax highlighting
- Blockquotes, horizontal rules
- Links and images (images load only when `AllowRemoteImages` or
  `AllowLocalImages` is set)
- Mermaid diagrams (` ```mermaid `)
- LaTeX math (requires `SetMarkdownExternalAPIsEnabled(true)`)

## Selection and Focus

With `Focusable` and a non-empty `ID`, a click focuses the document and the user
can select and copy text across blocks. The document is not in the Tab order.
`HTML` takes the same `MarkdownCfg`, and `Source` is HTML.

## Math and Mermaid

Math and mermaid need two things: the app calls
`SetMarkdownExternalAPIsEnabled(true)` (off by default for all documents), and
the cfg leaves `DisableExternalAPIs` unset. Otherwise the block shows as code.
`MathFetcher` and `MermaidFetcher` replace the default CodeCogs and Kroki
requests. The first request sends the block's text to that service.

## Key Properties

| Property            | Type                                        | Description                                                    |
| ------------------- | ------------------------------------------- | -------------------------------------------------------------- |
| Source              | string                                      | Markdown source string                                         |
| Style               | MarkdownStyle                               | Typography and color configuration                             |
| Mode                | Opt[TextMode]                               | Text wrap mode (default TextModeWrap)                          |
| Focusable           | bool                                        | Click to focus and select text (needs an ID; not in Tab order) |
| MinWidth            | float32                                     | Minimum width of each text block                               |
| MermaidWidth        | int                                         | Max mermaid diagram width (0 = 600)                            |
| DisableExternalAPIs | bool                                        | Never fetch math and mermaid for this document                 |
| MathFetcher         | MathFetcher                                 | Replaces the CodeCogs request                                  |
| MermaidFetcher      | MermaidFetcher                              | Replaces the Kroki request                                     |
| RenderBlock         | func(*Window, MarkdownElement) (View, bool) | Replace the output of a block                                  |
| AllowRemoteImages   | bool                                        | Download http(s) images (off: alt text shown instead)          |
| AllowLocalImages    | bool                                        | Read image paths from disk (off: alt text shown instead)       |
| Disabled            | bool                                        | Passed to each text block                                      |
| Invisible           | bool                                        | Takes no space and draws nothing                               |
| Clip                | bool                                        | Passed to each text block                                      |
| FocusSkip           | bool                                        | Passed to each text block                                      |

## Appearance

| Property    | Type    | Description      |
| ----------- | ------- | ---------------- |
| Color       | Color   | Background color |
| ColorBorder | Color   | Border color     |
| SizeBorder  | Border  | Border width     |
| Radius      | Radius  | Corner radius    |
| Padding     | Padding | Inner padding    |

## MarkdownStyle

| Field            | Type             | Description                   |
| ---------------- | ---------------- | ----------------------------- |
| Text             | TextStyle        | Body text style               |
| H1–H6            | TextStyle        | Heading styles                |
| Bold             | TextStyle        | Bold text style               |
| Italic           | TextStyle        | Italic text style             |
| BoldItalic       | TextStyle        | Bold+italic text style        |
| Code             | TextStyle        | Inline code style             |
| CodeBlockText    | TextStyle        | Code block text style         |
| CodeBlockBG      | Color            | Code block background         |
| CodeBlockPadding | Padding          | Code block padding            |
| CodeBlockRadius  | float32          | Code block corner radius      |
| LinkColor        | Color            | Hyperlink color               |
| HRColor          | Color            | Horizontal rule color         |
| BlockquoteBorder | Color            | Blockquote left border color  |
| BlockquoteBG     | Color            | Blockquote background         |
| BlockSpacing     | float32          | Spacing between blocks        |
| NestIndent       | float32          | Indent per nesting level      |
| H1Separator      | bool             | Show line under H1            |
| H2Separator      | bool             | Show line under H2            |
| TableBorderStyle | TableBorderStyle | Table border style            |
| TableBorderColor | Color            | Table border color            |
| TableHeadStyle   | TextStyle        | Table header text style       |
| TableCellStyle   | TextStyle        | Table cell text style         |
| HighlightBG      | Color            | Highlight background          |
| HardLineBreaks   | bool             | Treat newlines as hard breaks |
| MermaidBG        | Color            | Mermaid diagram background    |
