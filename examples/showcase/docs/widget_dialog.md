Modal dialog overlay with message, confirm, prompt, and custom variants. Traps
focus, closes on Escape unless `EscapeDisabled` is set, and supports Ctrl+C
(Cmd+C on macOS) to copy body text.

## Usage

```go
w.Dialog(gui.DialogCfg{
    Title:      "Confirm",
    Body:       "Delete this item?",
    DialogType: gui.DialogConfirm,
    OnOkYes: func(w *gui.Window) {
        // confirmed
    },
    OnCancelNo: func(w *gui.Window) {
        // cancelled
    },
})
```

## Prompt Dialog

```go
w.Dialog(gui.DialogCfg{
    Title:      "Rename",
    Body:       "Enter a new name:",
    DialogType: gui.DialogPrompt,
    Reply:      "Untitled",
    OnReply: func(text string, w *gui.Window) {
        gui.State[App](w).Name = text
    },
})
```

## Custom Dialog

`CustomView` runs on every frame while the dialog shows. Read state inside it,
so the dialog shows changes.

```go
w.Dialog(gui.DialogCfg{
    Title:      "Progress",
    DialogType: gui.DialogCustom,
    CustomView: func(w *gui.Window) gui.View {
        return gui.Text(gui.TextCfg{Text: gui.State[App](w).Status})
    },
})
```

## Alert

`w.Alert` shows a modal alert: a severity icon beside the title, the body, one
OK button and a dimmed window behind it. It is a `DialogAlert` dialog, so the
one-dialog rule, Escape, focus trap and focus return are the dialog's own.

```go
w.Alert(gui.AlertCfg{
    Title: "Disk almost full",
    Body:  "Free space before you save.",
    Level: gui.AlertWarning,
    OnDismiss: func(w *gui.Window) {
        // OK or Escape closed it
    },
})
```

| Field        | Type             | Description                                           |
| ------------ | ---------------- | ----------------------------------------------------- |
| Title        | string           | Heading, drawn beside the icon                        |
| Body         | string           | Message text                                          |
| Level        | NativeAlertLevel | AlertInfo (default), AlertWarning or AlertCritical    |
| CurtainColor | Color            | Dims the window behind it. Unset takes the theme tone |
| OnDismiss    | func(\*Window)   | Runs after OK or Escape closes the alert              |

## Drawer

`w.Drawer` shows a modal panel that fills one window edge, with the window
dimmed behind it. It is a `DialogDrawer` dialog, so the one-dialog rule, Escape,
focus trap and focus return are the dialog's own. A click on the dimmed window
closes it. The panel slides in from its edge and slides out when it closes. It
keeps its size while it moves, so the content does not reflow. Content taller
than the panel scrolls inside it.

```go
w.Drawer(gui.DrawerCfg{
    Title: "Filters",
    Edge:  gui.DrawerEnd,
    Size:  320,
    Content: func(w *gui.Window) gui.View {
        return gui.Text(gui.TextCfg{Text: "Pick a filter"})
    },
    OnDismiss: func(r gui.DismissReason, w *gui.Window) {
        // gui.DismissEscape or gui.DismissOutside
    },
})
```

| Field                | Type                          | Description                                                                                                                 |
| -------------------- | ----------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| Edge                 | DrawerEdge                    | DrawerStart (default, left), DrawerEnd, DrawerTop, DrawerBottom                                                             |
| Size                 | float32                       | Panel width (left, right) or height (top, bottom). 360 when zero. Never above the window                                    |
| Title                | string                        | Heading                                                                                                                     |
| Content              | func(\*Window) View           | Body. Called on every frame, so it can read window state                                                                    |
| CurtainColor         | Color                         | Dims the window behind it. Unset takes the theme tone                                                                       |
| ClickOutsideDisabled | bool                          | A click on the dimmed window no longer closes it                                                                            |
| EscapeDisabled       | bool                          | Escape no longer closes it                                                                                                  |
| OnDismiss            | func(DismissReason, \*Window) | Runs when Escape (DismissEscape) or a click outside (DismissOutside) starts to close it. Not called for `w.DialogDismiss()` |

## Behaviour

- **One dialog.** `w.Dialog` replaces any dialog that is open. The window
  returns focus to what had it when the dialog closes.
- **Callbacks.** The dialog closes first, then the callback runs. A message
  dialog's OK and a confirm dialog's Yes call `OnOkYes`. A confirm dialog's No
  and a prompt's Cancel call `OnCancelNo`. A prompt's OK calls `OnReply` with
  the text, and is disabled while the text is empty.
- **Escape.** It calls `OnCancelNo` for every type, including a message dialog
  that has no cancel button. `EscapeDisabled` turns this off: Escape no longer
  closes the dialog. The dialog buttons and `w.DialogDismiss()` still do.
- **Focus.** A confirm dialog starts on No. `DefaultButton: gui.DialogButtonYes`
  starts on Yes. A prompt starts in the text field. For a custom dialog, set
  `FocusID` to a focusable widget in `CustomView`.
- **Size.** Zero `Width` sizes the dialog to its content, between `MinWidth` and
  `MaxWidth` (theme defaults). A set `Width` fixes it and ignores both.
- **Body.** `Body` is shown for every type but `DialogCustom`. Ctrl+C copies it
  for all types.

## API

| Method                   | Description                |
| ------------------------ | -------------------------- |
| w.Dialog(cfg)            | Show modal dialog          |
| w.Alert(cfg)             | Show modal alert           |
| w.Drawer(cfg)            | Show modal edge drawer     |
| w.DialogDismiss()        | Close current dialog       |
| w.DialogIsVisible() bool | Check if dialog is showing |

## Dialog Types

| Type          | Buttons                  |
| ------------- | ------------------------ |
| DialogMessage | OK                       |
| DialogConfirm | Yes / No                 |
| DialogPrompt  | Text input + OK / Cancel |
| DialogCustom  | User-provided CustomView |
| DialogAlert   | Icon + OK (`w.Alert`)    |
| DialogDrawer  | Edge panel (`w.Drawer`)  |

## Key Properties

| Property       | Type               | Description                                                     |
| -------------- | ------------------ | --------------------------------------------------------------- |
| Title          | string             | Dialog heading                                                  |
| Body           | string             | Message text                                                    |
| Reply          | string             | Pre-filled text (DialogPrompt)                                  |
| ID             | string             | Unique identifier                                               |
| DialogType     | DialogType         | Button configuration                                            |
| CustomView     | func(*Window) View | Custom body, rebuilt each frame (DialogCustom)                  |
| FocusID        | string             | Initial focus target; the control that closes a built-in dialog |
| DefaultButton  | DialogButton       | Confirm: which button starts focused (default No)               |
| Sound          | SoundCue           | Replaces the click cue of every button                          |
| SoundDisabled  | bool               | Mutes the buttons and the open cue                              |
| AlignButtons   | HorizontalAlign    | Button alignment                                                |
| Width          | float32            | Dialog width                                                    |
| Height         | float32            | Dialog height; content taller is not clipped                    |
| MinWidth       | Opt[float32]       | Minimum width (theme default); ignored with Width               |
| MinHeight      | float32            | Minimum height                                                  |
| MaxWidth       | Opt[float32]       | Maximum width (theme default); ignored with Width               |
| MaxHeight      | float32            | Maximum height                                                  |
| EscapeDisabled | bool               | Block Escape close (progress dialogs)                           |
| CurtainColor   | Color              | Dims the window behind the dialog. Unset paints none            |
| AlertLevel     | NativeAlertLevel   | Icon of a DialogAlert (default AlertInfo)                       |

## Appearance

| Property       | Type      | Description        |
| -------------- | --------- | ------------------ |
| Color          | Color     | Background color   |
| ColorBorder    | Color     | Border color       |
| Padding        | Padding   | Inner padding      |
| SizeBorder     | Border    | Border width       |
| Radius         | Radius    | Corner radius      |
| TitleTextStyle | TextStyle | Title text styling |
| TextStyle      | TextStyle | Body text styling  |

## Events

| Callback   | Signature             | Fired when                                                             |
| ---------- | --------------------- | ---------------------------------------------------------------------- |
| OnOkYes    | func(*Window)         | OK (message) or Yes (confirm), after the dialog closes                 |
| OnCancelNo | func(*Window)         | Cancel, No, or Escape (unless EscapeDisabled), after the dialog closes |
| OnReply    | func(string, *Window) | Prompt submitted                                                       |
