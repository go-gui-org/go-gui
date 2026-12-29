Single-style text rendering with theme typography. Supports wrapping, alignment,
gradients, outlines, rotation, custom colors, and text selection via
`Focusable` + `ID`. Use for labels, headings, or larger blocks of text.

## Usage

```go
t := gui.CurrentTheme()

// Basic text
gui.Text(gui.TextCfg{Text: "Hello", TextStyle: t.TextStyleBody})

// Wrapping text
gui.Text(gui.TextCfg{
    Text:      "Long paragraph that wraps to container width.",
    TextStyle: t.TextStyleBodySmall,
    Mode:      gui.TextModeWrap,
})

// Custom color
gui.Text(gui.TextCfg{
    Text: "Colored",
    TextStyle: gui.TextStyle{
        Color: gui.ColorFromString("#3b82f6"),
        Size:  t.TextStyleBody.Size,
    },
})
```

## Theme Style Shortcuts

| Prefix | Meaning   | Sizes               |
| ------ | --------- | ------------------- |
| N      | Normal    | N1–N6 (XLarge–Tiny) |
| B      | Bold      | B1–B6               |
| I      | Italic    | I1–I6               |
| M      | Monospace | M1–M6               |
| Icon   | Icon font | Icon1–Icon6         |

## Text Modes

| Mode                   | Behavior                                                       |
| ---------------------- | -------------------------------------------------------------- |
| TextModeSingleLine     | One line, no wrapping; a line break shows as a space (default) |
| TextModeMultiline      | Honors `\\n` line breaks                                       |
| TextModeWrap           | Word-wraps to container width                                  |
| TextModeWrapKeepSpaces | Wraps preserving whitespace                                    |

## Truncating Text

`Ellipsis` ends a single-line text with an ellipsis when the layout narrows it
below its content. It sets the box to fill and drops its minimum width, so a
parent can shrink it. Ignored in wrap modes and for `IsPassword`; a running
typewriter reveal defers the cut until it completes. A copy from a cut text
reads the full text: a selection that includes the ellipsis takes the hidden
tail. A `Fade` or `Replace` content transition on the text is clipped to the old
and current boxes, except when the style rotates or transforms the text. A
`Numeric` roll is always clipped to its box.

```go
func ellipsizedLabel() gui.View {
	t := gui.CurrentTheme()
	return gui.Text(gui.TextCfg{
		Text:      "A label too long for its column",
		Ellipsis:  true,
		TextStyle: t.TextStyleBody,
	})
}
```

## Key Properties

| Property   | Type              | Description                                                                                                                        |
| ---------- | ----------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| Text       | string            | Content to display                                                                                                                 |
| TextStyle  | TextStyle         | Font, size, color, decorations                                                                                                     |
| Mode       | TextMode          | Wrapping behavior                                                                                                                  |
| Focusable  | bool              | Turns on focus and text selection (needs a non-empty ID)                                                                           |
| TabSize    | uint32            | Tab width in spaces                                                                                                                |
| MinWidth   | float32           | Least width of the text box                                                                                                        |
| Clip       | bool              | Cut the text at the edge of its box                                                                                                |
| Ellipsis   | bool              | End a narrowed single-line text with an ellipsis (ignored in wrap modes and passwords; a running typewriter reveal defers the cut) |
| Opacity    | Opt[float32]      | Text opacity (0.0–1.0, default 1)                                                                                                  |
| Hero       | bool              | Animate text transitions                                                                                                           |
| Anim       | TextAnimCfg       | Canned or custom animation (see Text Animation)                                                                                    |
| IsPassword | bool              | Draw a bullet for each character                                                                                                   |
| Transition | ContentTransition | Animate a change of Text (needs an ID; see Content Transition)                                                                     |
| Sizing     | Sizing            | Size mode (default FitFit; FillFit for a wrap mode)                                                                                |
| Disabled   | bool              | Draw in the theme's disabled text color                                                                                            |
| Invisible  | bool              | Takes no space and draws nothing                                                                                                   |
| FocusSkip  | bool              | Focusable text stays out of the Tab order; a click still focuses it                                                                |

## TextStyle Fields

| Field           | Type                  | Description                    |
| --------------- | --------------------- | ------------------------------ |
| Color           | Color                 | Text fill color                |
| Size            | float32               | Font size in points            |
| Align           | TextAlignment         | Left, center, or right         |
| Underline       | bool                  | Underline decoration           |
| Strikethrough   | bool                  | Strikethrough decoration       |
| LetterSpacing   | float32               | Extra space between characters |
| LineSpacing     | float32               | Extra space between lines      |
| Gradient        | *glyph.GradientConfig | Gradient text fill             |
| StrokeWidth     | float32               | Text outline width             |
| StrokeColor     | Color                 | Text outline color             |
| RotationRadians | float32               | Text rotation                  |

A `Gradient`, or a `TextAnimShimmer` animation, applies up to 10,240 bytes of
text. A longer text draws in its `Color`.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
