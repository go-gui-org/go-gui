# Spec: in-window file browser fallback

Issue: #831. Status: **implemented** (unreleased).

## Problem

`NativeOpenDialog`, `NativeSaveDialog` and `NativeFolderDialog` had no fallback.
When there was no native picker, `OnDone` got a `DialogError` at once and the
user saw nothing. Three cases reach this:

- A nil `NativePlatform` (tests and headless use): `"unsupported"`.
- A build with `gui/backend/filedialog/dialog_other.go`: `"unsupported"`.
- Linux with no `zenity` or `kdialog` on `PATH`: `"no_dialog_tool"`.

Message, confirm and prompt already had in-window versions. The file dialogs did
not.

## Decision

The three file dialog impls in `gui/native_dialog.go` open an in-window file
browser (`gui/file_browser.go`) when the platform is nil, or when its result is
a `DialogError` with code `"unsupported"` or `"no_dialog_tool"`. The fallback is
always on. There is no opt-in flag.

`Window.InWindowOpenDialog`, `InWindowSaveDialog` and `InWindowFolderDialog`
open the same browser on purpose and skip the native picker. They take the
`Native*DialogCfg` types and check the `Cfg` the same way. They were added so
the showcase can show the browser on macOS, where the native picker always
exists. Their doc comments say that the paths have no macOS security-scoped
grant.

- **Chosen by default, in tests too.** A nil platform shows the browser, so
  dialog flows can be driven with `TestKey`/`TestClick` and recorded as goldens.
- **Not for real errors.** A bad `Cfg` (`"invalid_cfg"`) and any other platform
  error still go to `OnDone`.
- **A `DialogCustom` dialog.** Escape, the focus trap and the one dialog slot
  come from `gui/view_dialog.go`. The state is in `Window.fileBrowser`, because
  a window shows at most one dialog.
- **No I/O in the view.** The folder is read when it changes, in an event
  handler. The view reads the cached entries.
- **Same filter checks as the native path.** The browser uses
  `nativeExtensionsFromFilters` and `nativeFilterExtension`, so the two cannot
  drift. `"*"` and `"*.*"` take every file, as does a filter with no extensions,
  and `"*.pdf"` is `"pdf"` (#1690). The OS pickers get one list for all filters,
  so one filter that takes every file removes the limit there. Dropping only the
  wildcard would hide the files the app asked to show.
- **A filter that holds only `""` differs on purpose.** The browser lists every
  file for it, and the OS pickers skip it. Both did so before #1690, when `"*"`
  was an error and `""` was a way to get an "All files" choice in the browser.

## Behaviour

- Layout, top to bottom: places, the filter-or-path box, the toolbar, the entry
  list, the breadcrumbs, the name field (save only), a status line, and the
  OK/Cancel buttons. The dialog is 600 px wide.
- **Breadcrumbs.** A folder inside the home folder starts at `~`; any other
  starts at its root (`/`, `C:\`). The separator is `›`, because the root crumb
  is `/`. A trail of more than six crumbs keeps the first, a disabled `…` and
  the last four, because the trail does not wrap. A click on a crumb goes there.
  A Refresh button at the right end of the trail reads the folder again, and so
  does a click on the last crumb. The trail is under the list, as a status bar:
  it tells where the rows are, and the places at the top are the ways to go
  somewhere else. At the top, above the places, it read as a second folder
  picker.
- **Places.** Home, then Desktop, Downloads, Documents and Movies (macOS) or
  Videos (other OSes) inside it, then the volumes in `/Volumes` (macOS, links
  such as the boot volume skipped) or the drives (Windows, from
  `GetLogicalDrives`). Only the home folders are checked with `Stat`, and one
  that does not exist is left out. Drives and volumes are listed from the drive
  mask and the `/Volumes` listing without a `Stat`, because a dead network mount
  can stall one for seconds; a dead one shows its read error on click. The
  places are read once, when the dialog opens. The button for the current folder
  takes the accent fill (`ButtonPrimary`); the others are ghosts. Only Home has
  a translated label; the others show the folder name on disk, which is what the
  breadcrumbs then show.
- **Filter-or-path box.** Typed text filters the folder by name, without case;
  `..` stays only when it matches. The cursor goes to the first match. Text that
  starts with `~`, `/`, `./` or `../` is a path, not a filter, so the list stays
  whole while it is typed. On Windows, `\`, `.\`, `..\` and a drive (`C:\`) are
  paths too. On other OSes `\` is a plain character in a name, so text with it
  stays a filter. A bare `..` or `.git` stays a filter. Enter on a path goes to
  that folder; in open mode a path to a file accepts it. Enter on filter text
  acts on the cursor row, as Enter on the list does. Down moves focus to the
  list. A folder change clears the box.
- **Toolbar.** A row of pills: Name, Date, Size and Hidden. At the right end is
  the file type select: one option per filter the app gave, then "All files"
  when every filter limits extensions (an app filter that takes every file is
  that choice already). It shows when there is a choice: two or more filters, or
  one with extensions. It was a full-width row under the filter box, where it
  read as a second search field. Picking a filter again leaves "All files". The
  places, the toolbar and Refresh are all one pill helper over `Button`:
  `ButtonPrimary` when active, `ButtonGhost` with the secondary text role when
  not, so inactive pills read quieter than the file names. The active sort pill
  shows the direction arrow; a second click on it reverses the order. Folders
  always come before files. A new key takes its natural direction: names A to Z,
  dates newest first, sizes largest first. The sort and the toggles stay as the
  folder changes.
- **Rows.** The list has the theme's list fill and border, as the filter box
  has. Without them the rows ran into the toolbar and the crumbs. Neither alone
  is enough: the light theme's list fill is the dialog's white, and a borderless
  theme draws no border. A row has `PadSmall` above and below, taller than a
  listbox row, and holds an icon (folder, parent, movie, audio, image, archive,
  file), the name (a folder with a `/` after it on every OS, clipped when long),
  and the size and date in fixed right-aligned columns. The date is the time of
  day for today, the month and day for this year, else the full date. Sizes and
  dates are formatted when the folder is read, so a frame formats nothing.
- **Empty list.** The status line says why: "No matches" for a filter, "No
  folders" in folder mode when the folder holds only files, "No matching files"
  when the extension filter hides every file, else "Empty folder".
- **Keys.** Escape clears a typed filter; with no filter it closes the dialog.
  Cmd/Ctrl+Up goes to the parent folder (from the list; in the filter box on
  macOS, Cmd+Up stays the field's "go to start"). Cmd/Ctrl+Shift+. toggles
  dotfiles, as in the macOS picker.
- **Strings.** Every string the browser shows comes from `Locale` (`StrFileName`
  through `StrNotAFolder`). An app locale built before these fields has them
  empty; `SetLocale` fills each empty one with the en-US text (#1552).
- **Open.** The row under the cursor is the choice. A change that rebuilds the
  list (a sort, a filter, a toggle) ends a half-made double-click, because
  another entry may now be at that row. With `AllowMultiple`, Ctrl/Cmd-click
  marks files, and the marked files are the choice. A Ctrl/Cmd-click is never
  half of a double-click, so two quick ones unmark a file. Enter or a
  double-click opens a folder and accepts a file. OK is disabled until the
  choice is a file.
- **Save.** A click on a file copies its name to the name field. A name that is
  empty, `.`, `..`, or holds a path separator shows an error. On Windows so does
  a name with `<>:"|?*`, as in the native dialog: `a.txt:x` would write an NTFS
  alternate data stream inside `a.txt`. A name that is a folder opens that
  folder; this is checked before `DefaultExtension` is added to a name with no
  extension, so `sub` opens `sub` rather than saving `sub.txt`. If the file
  exists and `ConfirmOverwrite` is set, the browser asks. The second OK for the
  same path saves. A check that fails for a reason other than "no such file"
  shows the error and does not save. A folder name that cannot be opened keeps
  the typed name.
- **Folder.** OK returns the current folder. Enter or a double-click goes into a
  folder.
- **Start folder.** `StartDir` (after `safeStartDir`), then the working folder,
  then the home folder. The first readable one is used. If none can be read, the
  browser opens with the error shown, so the user can type a path. A folder that
  exists but may not be read shows the OS permission error, not "Not a folder".
  If a fallback opens, the start folder's error is still shown. Every folder is
  made absolute, so a relative `StartDir` gives absolute paths, as the native
  pickers do, and `..` can go above the working folder.
- **Result.** `DialogOK` with clean, joined paths and a zero `Grant`, or
  `DialogCancel`.
- **Exactly one report.** `Window.Dialog` and `Window.DialogDismiss` end an open
  browser with `DialogCancel`. So a browser that loses the dialog slot reports
  `DialogCancel`: Escape, Cancel, a second file dialog, an app dialog that
  replaces it, or an app `DialogDismiss`. Accept clears the state before it
  dismisses, so it does not also report a cancel. `Window.Dialog` reports the
  cancel after the new dialog holds the slot, so an `OnDone` that opens a dialog
  is not overwritten. If that dialog takes the slot from a browser that was
  opening, the new browser reports `DialogCancel` at once and keeps no state.
- **Path bar.** A typed path that starts at a root (a drive, a volume, or a
  leading separator) is used as given. Any other path is relative to the current
  folder. `filepath.IsAbs` alone is wrong on Windows, where `\proj` is not
  "absolute". Enter on an empty path bar does nothing.

## Rejected Approaches

- **An exported `FileBrowser` widget.** No consumer needs to embed one. Export
  would fix the Cfg shape and the state keying before anyone uses them. Revisit
  when a sibling asks. The `InWindow*Dialog` methods open the browser as a
  dialog only, and add no new `Cfg` type.
- **A new `FileBrowserCfg` for the `InWindow*Dialog` methods.** The
  `Native*DialogCfg` types already carry every field the browser reads. Reusing
  them makes a switch between the native and in-window calls a rename.
- **A `WindowCfg` mode (auto / native / in-window).** A forced in-window mode on
  macOS gives no security-scoped grant, so a sandboxed app would lose file
  access with no error.
- **Opt-in per window.** Apps that never set the flag would keep the dead end.
- **A second dialog for the overwrite question.** The window has one dialog
  slot, so it would replace the browser. The question is a line in the browser.
- **ListBox for the rows.** ListBox takes Enter as select and has no activate
  hook. Adding `OnActivate` to `ListBoxCfg` is new API for one internal user.
  The rows are a `VirtualList`.
- **Reading the folder in the view function.** That is disk I/O on every frame
  under the frame lock.
- **Hand-drawn pill buttons for the toolbar and the places**, as in the
  go-shirei browser this design follows. Call-site colors break the visual
  roles. The browser's pills are `Button` with the ghost and primary variants,
  so the theme gives their colors.
- **An "All files" toggle beside the type select.** Two controls for one choice
  (which files show). It is the select's last option.
- **`SegmentedControl` for the sort and `Toggle` switches for Hidden and All
  files.** Tried first. Three control styles in one row (a boxed segment, an
  icon button, two switches) looked busier than one row of pills.
- **Formatting the size and the date in the row view.** That is a `fmt` call per
  visible row per frame. They are formatted once, when the folder is read
  (`TestFileBrowserFrameAllocsFlatInFolderSize`).
- **Escape steps "clear selection" and "blur the filter box"** (go-shirei). The
  list always has a cursor row, so there is no selection to clear. Escape clears
  a filter and then closes.
- **A Choose button beside the breadcrumbs** (go-shirei). OK already accepts the
  current folder in folder mode. Two accept buttons compete.
- **A `Stat` of each drive letter on Windows.** A dead network drive can stall
  it for seconds. `GetLogicalDrives` reads a bit mask and touches no drive.
- **Translated labels for Desktop, Downloads and the others.** The breadcrumbs
  show the folder name on disk, so a translated place label would not match the
  trail.

## Open items

- The places row lists no Linux mounts (`/media`, `/mnt`, `/run/media`).
