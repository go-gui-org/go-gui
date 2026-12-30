Single-line, password, and multiline text input with IME composition, keyboard
focus, masked input, and accessibility support.

## Usage

```go
gui.Input(gui.InputCfg{
    ID:          "name",
    Sizing:      gui.FillFit,
    Text:        app.Name,
    Placeholder: "Enter name...",
    OnTextChanged: func(s string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Name = s
    },
})
```

## Password

```go
gui.Input(gui.InputCfg{
    ID:         "pw",
    IsPassword: true,
    Text:       app.Password,
    OnTextChanged: func(s string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Password = s
    },
})
```

## Multiline

```go
gui.Input(gui.InputCfg{
    ID:     "notes",
    Mode:   gui.InputMultiline,
    Height: 90,
    Text:   app.Notes,
    OnTextChanged: func(s string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Notes = s
    },
})
```

In text that mixes directions, the arrow keys move the caret in stored order, so
inside a right-to-left run Left moves it to the right. Digits right after
right-to-left text are drawn as part of it, as the Unicode bidi rules say:
delete the line break after a line that ends in Arabic, and the next line's
number moves to the left of the Arabic.

## Masked Input

```go
gui.Input(gui.InputCfg{
    ID:         "phone",
    MaskPreset: gui.MaskPhoneUS,
    Text:       app.Phone,
})
```

Presets: MaskPhoneUS, MaskCreditCard16, MaskCreditCardAmex, MaskExpiryMMYY,
MaskCVC. For custom masks, set Mask (pattern string) and MaskTokens (custom
token definitions).

## Key Properties

| Property            | Type            | Description                                                       |
| ------------------- | --------------- | ----------------------------------------------------------------- |
| ID                  | string          | Optional; set it to focus or find the field                       |
| Text                | string          | Current text; the app stores it and passes it in                  |
| Placeholder         | string          | Hint text shown when empty                                        |
| Label               | string          | Built-in label above the field; fills A11YLabel                   |
| MaxLength           | int             | Rune budget; 0 means 1,048,576                                    |
| IsPassword          | bool            | Mask characters for password entry                                |
| Keyboard            | KeyboardKind    | Soft-keyboard layout on touch devices                             |
| Mode                | InputMode       | InputSingleLine or InputMultiline                                 |
| MaskPreset          | InputMaskPreset | Built-in mask (phone, card, and more)                             |
| Mask                | string          | Custom mask pattern                                               |
| MaskTokens          | []MaskTokenDef  | Custom token definitions for mask                                 |
| ReadOnly            | bool            | Blocks edits; focus, selection and copy stay                      |
| Disabled            | bool            | Greys out; no focus and no input                                  |
| FocusDisabled       | bool            | Removes the field from focus and Tab order                        |
| ContextMenuDisabled | bool            | Turns off the built-in Cut/Copy/Paste menu                        |
| Scrollable          | bool            | Multiline only: joins the scroll system                           |
| SpellCheck          | bool            | Platform spell checking (Mac only)                                |
| Sound               | SoundCue        | Cue for an Enter commit; zero takes the theme's                   |
| SoundDisabled       | bool            | No sound from this field                                          |
| Invisible           | bool            | Hides the field and its Label                                     |
| Sizing              | Sizing          | Axis sizing; a Label wrapper takes width only                     |
| Width               | float32         | Fixed width; also skips the theme floor                           |
| Height              | float32         | Fixed height (useful for multiline)                               |
| MinWidth            | float32         | Hard minimum width; with Width also 0 takes the theme floor       |
| NoMinWidthFloor     | bool            | Skip the theme floor (for an Input inside your own sized control) |
| MaxWidth            | float32         | Maximum width                                                     |
| MinHeight           | float32         | Minimum height                                                    |
| MaxHeight           | float32         | Maximum height                                                    |

## Appearance

| Property         | Type       | Description                                                              |
| ---------------- | ---------- | ------------------------------------------------------------------------ |
| Padding          | Padding    | Inner padding; unset takes the theme                                     |
| Radius           | Radius     | Corner radius; unset takes the theme                                     |
| SizeBorder       | Border     | Border width; unset takes the theme                                      |
| Shadow           | *BoxShadow | Box shadow of the field; nil draws none. The focus glow is drawn over it |
| Color            | Color      | Resting fill only; wins over Colors.Base                                 |
| Colors           | ColorSet   | Per-state colors: fill, hover, focus, border ...                         |
| TextStyle        | TextStyle  | Text styling; a Label uses it too                                        |
| PlaceholderStyle | TextStyle  | Unset: TextStyle's font, size and spacing; color below the table         |

An unset `PlaceholderStyle` keeps a text color of your own at the theme's
placeholder alpha. The theme's text color, or none, takes the theme's
placeholder color. A gradient or stroke on `TextStyle` is not carried over.

`Color`, `ColorSet`, `Padding`, `Radius`, `Border`, `Sizing` and `TextStyle` are
explained in Common Types, at the end of this page.

## Events

| Callback            | Signature                                     | Fired when                                  |
| ------------------- | --------------------------------------------- | ------------------------------------------- |
| OnTextChanged       | func(string, EventCtx)                        | Text changes                                |
| OnTextCommit        | func(string, InputCommitReason, EventCtx)     | Enter (single-line) or focus lost           |
| OnEnter             | func(EventCtx)                                | Enter pressed (single-line)                 |
| OnKeyDown           | func(EventCtx)                                | A key the field did not handle (and Escape) |
| OnKeyUp             | func(EventCtx)                                | A key is released while the field has focus |
| OnBlur              | func(EventCtx)                                | Focus lost                                  |
| PreTextChange       | func(current, proposed string) (string, bool) | Validate/transform before change            |
| PostCommitNormalize | func(text string, InputCommitReason) string   | Normalize text on commit                    |
| OnPasteRejected     | func(text string, EventCtx)                   | A paste is refused (whole text)             |

An edit that would take the text past `MaxLength` is refused whole, and a
refused paste reaches `OnPasteRejected`. Text the app sets past the budget shows
in full; the field then takes only edits that do not grow it. Large text costs
little: only the lines near the view stay laid out.

## Enter, commit and forms

When the user presses Enter in a single-line field, these steps occur in this
order:

1. `PostCommitNormalize` changes the text. If the text changes, `OnTextChanged`
   gets the new text.
2. `OnTextCommit` gets the text with `InputCommitEnter`.
3. `OnEnter` fires.
4. The field submits the `Form` around it. If `OnEnter` calls `ctx.Consume()`,
   the form is not submitted.

In `InputMultiline` mode, Enter puts in a newline. It does not commit and
`OnEnter` does not fire. A multiline field commits only when it loses focus.

When the field loses focus, `OnTextCommit` gets `InputCommitBlur`, then `OnBlur`
fires. These two calls run after the frame, out of the frame lock, so
`ctx.Layout` is nil in them. Use `ctx.Window` only.

`ReadOnly` and `Disabled` are different. A read-only field can take focus, the
user can select and copy its text, and assistive tech announces it as read-only.
Typing, paste, cut, undo and `PostCommitNormalize` are skipped. A disabled field
cannot take focus and does not get input.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
