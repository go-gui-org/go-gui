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

## Button Labels

`OkYesLabel` names the confirm button and `CancelNoLabel` names the other one.
An empty label keeps the locale string. `OkYesVariant` styles the confirm
button. The button order does not change: the confirm button is first.

```go
w.Dialog(gui.DialogCfg{
    Title:         "Delete order",
    Body:          "You cannot undo this.",
    DialogType:    gui.DialogConfirm,
    OkYesLabel:    "Delete",
    CancelNoLabel: "Keep",
    OkYesVariant:  gui.ButtonDanger,
    OnOkYes: func(w *gui.Window) {
        // delete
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

## File Dialogs

A file dialog asks the user for a file or a folder. Go-Gui has two kinds:

- The **system dialog** is the normal file window of Windows, macOS or Linux.
  `w.NativeOpenDialog`, `w.NativeSaveDialog` and `w.NativeFolderDialog` open it.
- The **in-window browser** is Go-Gui's own file list, drawn inside your app's
  window. The calls above show it when there is no system dialog: on iOS, on
  Android, and on Linux without zenity and kdialog. `w.InWindowOpenDialog`,
  `w.InWindowSaveDialog` and `w.InWindowFolderDialog` show it on every system.

Each call returns at once. The answer comes later, in `OnDone`.

```go
// openDocument asks for a file and keeps its path.
func openDocument(w *gui.Window) {
	w.NativeOpenDialog(gui.NativeOpenDialogCfg{
		Title: "Open document",
		Filters: []gui.NativeFileFilter{
			{Name: "Documents", Extensions: []string{"pdf", "txt", "md"}},
		},
		OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
			app := gui.State[fileDialogApp](w)
			switch r.Status {
			case gui.DialogOK:
				app.Path = r.Paths[0].Path
			case gui.DialogError:
				app.Error = r.ErrorCode + ": " + r.ErrorMessage
			}
		},
	})
}
```

`Status` tells what happened:

| Status       | Meaning                                                      |
| ------------ | ------------------------------------------------------------ |
| DialogOK     | The user chose. `Paths` holds the paths, one or more         |
| DialogCancel | The user closed the dialog                                   |
| DialogError  | No dialog, or it failed. Read `ErrorCode` and `ErrorMessage` |

Always handle `DialogError`. If you write a filter wrong, no dialog opens, and
the error is the only sign of it.

### File Type Filters

`Filters` limits which files the dialog shows. Each filter has a name and a list
of extensions.

```go
// sourceFilters offers Go files, web files, or every file.
var sourceFilters = []gui.NativeFileFilter{
	{Name: "Go source", Extensions: []string{"go"}},
	{Name: "Web pages", Extensions: []string{"html", "css"}},
	{Name: "All files", Extensions: []string{"*"}},
}
```

To show every file, leave `Filters` empty. To offer every file beside other
types, add a filter with `"*"`, as above.

| You write                             | It shows                                   |
| ------------------------------------- | ------------------------------------------ |
| `"pdf"`, `".pdf"`, `"*.pdf"`, `"PDF"` | PDF files                                  |
| `"*"`, `"*.*"`                        | Every file                                 |
| No extensions in the filter           | Every file                                 |
| `"gz"`                                | Every `.gz` file, `.tar.gz` files included |
| `"tar.gz"`, `"p?f"`, `"a*b"`          | Error: no dialog opens                     |

An extension can hold the letters a to z, digits, `_`, `-` and `+`. For anything
else, `OnDone` gets `DialogError` with the code `invalid_cfg`, and the message
names the extension.

#### The two dialogs use filters differently

| Your filters                | System dialog                     | In-window browser                              |
| --------------------------- | --------------------------------- | ---------------------------------------------- |
| "Go source" and "Web pages" | Go, HTML and CSS files together   | The user picks one. It starts on the first one |
| The same and "All files"    | Every file. The others do nothing | The user picks one. It starts on the first one |
| One filter with only `""`   | That filter is ignored            | That filter shows every file                   |

The system dialog joins all filters into one. It does not show their names, and
the user cannot switch between them. So add an "All files" filter only if every
file is a fine choice.

The in-window browser adds its own "All files" to the end of the list when none
of your filters shows every file.

**Use `"*"` for "All files", not `""`.** `"*"` works in both dialogs. An empty
text beside other extensions, as in `{"pdf", ""}`, is skipped in both.

#### Good to know

- **Check the file in `OnDone`.** A filter helps the user to find a file. It
  does not guarantee the type of the file.
- **Upper and lower case.** `"PDF"` and `"pdf"` are the same filter. It shows
  `report.pdf` and `REPORT.PDF` on Windows, on macOS and in the in-window
  browser. The zenity dialog on Linux compares names exactly, so it hides
  `REPORT.PDF`.
- **Shortcuts on Windows.** When the user chooses a shortcut in the system
  dialog, your app gets the path of the file it points to, with and without
  `Filters`. In a save dialog, your app then overwrites that file, not the
  shortcut. The in-window browser gives the path of the shortcut itself, the
  `.lnk` file.

### Default Extension

`DefaultExtension` in a save dialog is added to a name that the user typed with
no extension. It is one extension, such as `"txt"` or `".txt"`. A wildcard
(`"*"`, `"*.txt"`) is an error here.

Not every dialog adds it. The system dialogs on Linux do not get it. The one on
macOS may not add it when a filter shows every file. So put the extension in
`DefaultName` too:

```go
// saveNotes asks where to save. The suggested name has the extension, so
// every dialog starts with it.
func saveNotes(w *gui.Window) {
	w.NativeSaveDialog(gui.NativeSaveDialogCfg{
		Title:            "Save notes",
		DefaultName:      "notes.txt",
		DefaultExtension: "txt",
		ConfirmOverwrite: true,
		OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
			if r.Status != gui.DialogOK {
				return
			}
			gui.State[fileDialogApp](w).Path = r.Paths[0].Path
		},
	})
}
```

The user can still delete the extension. If you then add it to the path in
`OnDone`, check first that no file has the new name: `ConfirmOverwrite` asked
only about the name the dialog returned. In a sandboxed macOS app, you may write
only to the path the dialog returned.

With no `Filters`, the system dialog shows only files with the default
extension. The in-window browser shows every file.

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
- **Click outside.** By default, a press outside the dialog does nothing. With
  `ClickOutsideDismiss`, a left click or a tap there closes the dialog and calls
  `OnCancelNo`. A press on a dropdown, a menu or a toast above the dialog is not
  outside.
- **Focus.** A confirm dialog starts on No. `DefaultButton: gui.DialogButtonYes`
  starts on Yes. A prompt starts in the text field. For a custom dialog, set
  `FocusID` to a focusable widget in `CustomView`.
- **Size.** Zero `Width` sizes the dialog to its content, between `MinWidth` and
  `MaxWidth` (theme defaults). A set `Width` fixes it and ignores both.
- **Body.** `Body` is shown for every type but `DialogCustom`. Ctrl+C copies it
  for all types.

## API

| Method                      | Description                    |
| --------------------------- | ------------------------------ |
| w.Dialog(cfg)               | Show modal dialog              |
| w.Alert(cfg)                | Show modal alert               |
| w.Drawer(cfg)               | Show modal edge drawer         |
| w.DialogDismiss()           | Close current dialog           |
| w.DialogIsVisible() bool    | Check if dialog is showing     |
| w.NativeOpenDialog(cfg)     | Ask for one or more files      |
| w.NativeSaveDialog(cfg)     | Ask where to save a file       |
| w.NativeFolderDialog(cfg)   | Ask for a folder               |
| w.InWindowOpenDialog(cfg)   | Same, in the in-window browser |
| w.InWindowSaveDialog(cfg)   | Same, in the in-window browser |
| w.InWindowFolderDialog(cfg) | Same, in the in-window browser |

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

| Property            | Type               | Description                                                     |
| ------------------- | ------------------ | --------------------------------------------------------------- |
| Title               | string             | Dialog heading                                                  |
| Body                | string             | Message text                                                    |
| Reply               | string             | Pre-filled text (DialogPrompt)                                  |
| ID                  | string             | Unique identifier                                               |
| DialogType          | DialogType         | Button configuration                                            |
| CustomView          | func(*Window) View | Custom body, rebuilt each frame (DialogCustom)                  |
| OkYesLabel          | string             | Confirm button label (locale OK or Yes)                         |
| CancelNoLabel       | string             | Other button label (locale No or Cancel)                        |
| OkYesVariant        | ButtonVariant      | Style of the confirm button (default plain)                     |
| FocusID             | string             | Initial focus target; the control that closes a built-in dialog |
| DefaultButton       | DialogButton       | Confirm: which button starts focused (default No)               |
| Sound               | SoundCue           | Replaces the click cue of every button                          |
| SoundDisabled       | bool               | Mutes the buttons and the open cue                              |
| AlignButtons        | HorizontalAlign    | Button alignment                                                |
| Width               | float32            | Dialog width                                                    |
| Height              | float32            | Dialog height; content taller is not clipped                    |
| MinWidth            | Opt[float32]       | Minimum width (theme default); ignored with Width               |
| MinHeight           | float32            | Minimum height                                                  |
| MaxWidth            | Opt[float32]       | Maximum width (theme default); ignored with Width               |
| MaxHeight           | float32            | Maximum height                                                  |
| EscapeDisabled      | bool               | Block Escape close (progress dialogs)                           |
| ClickOutsideDismiss | bool               | A click outside closes the dialog. Off by default               |
| CurtainColor        | Color              | Dims the window behind the dialog. Unset paints none            |
| AlertLevel          | NativeAlertLevel   | Icon of a DialogAlert (default AlertInfo)                       |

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
