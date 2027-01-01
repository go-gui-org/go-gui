# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- **BREAKING: `Opacity` on a container fades everything in it (#1724).** It used
  to fade only the container's own fill and border, so a fading toast or drag
  ghost kept opaque text. A nested `Opacity` multiplies with the ones around it.
  Custom shaders and rich text fade too. To fade only the fill or the border,
  use `Color.WithOpacity`. Code that walks a subtree to multiply `Shape.Opacity`
  must now set the root only, or the fade is applied twice.

### Added

- **A dialog can close on a click outside it (#1724).** Set
  `DialogCfg.ClickOutsideDismiss`. A left click or a tap outside the dialog then
  closes it and calls `OnCancelNo`, as Escape does. It is off by default, so a
  stray click cancels no prompt.
- **An app can read the reduced-motion setting (#1724).**
  `Window.PrefersReducedMotion` reports whether the system asks for reduced
  motion, so an app can skip or shorten its own animations. It is false with no
  backend, or with a backend that cannot read the setting.
- **A double-click on a custom title bar maximizes the window (#1753).** Set
  `OnMouseDown: gui.TitlebarPress` on the shape that stands in for the title
  bar. A left press moves the window, and a double-click maximizes or restores
  it, unless the window is `FixedSize` or fullscreen. `examples/frameless` and
  `examples/coffee_shop_demo` use it.

### Fixed

- **Floating containers honor `SizingFill` against their parent or viewport
  (#1776).** A container with `Float: true` and `Sizing: gui.FillFill` (such as
  a modal backdrop inside a `Stack` with `HAlignCenter`/`VAlignMiddle`) now
  fills its parent container's arranged box (or the window layout rect when
  top-level) and aligns its children across that full area instead of
  shrink-wrapping to its content at `(0, 0)`. Floating `Menubar` defaults to
  `FitFit` when `Sizing` is unset so centered floating bars keep their content
  width.
- **PDF export keeps a gradient's transparency (#1724).** A gradient fill was
  drawn opaque whatever the alpha of its stops. It now takes the mean alpha of
  its first and last stops.
- **The press that closes a modal stays with it (#1724).** A dialog button, the
  `Drawer` curtain, the `CommandPalette` backdrop or row and the date picker
  roller backdrop close on the press. The release, and a tap, a pan or a long
  press of the same finger, then went to the widgets under the modal.
- **PDF layout strikethrough now draws above the baseline (#1773).**
  `pdfRenderLayout` previously added `StrikethroughOffset` downward from the
  baseline instead of subtracting it per `go-glyph`'s upward offset convention,
  placing strikethrough lines below the text in exported PDFs.
- **`ThemeMaker` fills the defaults a partial `ThemeCfg` leaves out (#1775).** A
  custom literal that omits a control size (such as `SizeRadio`,
  `SizeSwitchWidth`, `SizeSlider`, `SizeScrollbar`, `SizeProgressBar` or
  `TextStyleDef.Size`) now gets the built-in value. Before, `Checkbox`,
  `Switch`, `Radio`, `Slider` and other controls collapsed to zero size. An
  omitted `ScrollMultiplier`, `ScrollDeltaLine` or `ScrollDeltaPage` also takes
  the default, where zero stopped all scrolling. An empty `MonoFontFamily` takes
  the platform mono font, so code text in a partial theme changes face. A
  negative scroll value is kept, so inverted scrolling works as before.
  `SizeBorder`, `Radius`, `Padding`, `Spacing` and `SizeFieldMinWidth` keep a
  zero value.
- **A popup panel now keeps the hover (#1724).** The pointer on the padding of a
  `Popover`, a `Select` or `Combobox` dropdown, the `ThemePicker` list, a date
  picker popup or roller, or the `datagrid` column chooser also hovered the
  widget under it. That widget now gets no hover, as under a menu. The same is
  true of the F12 inspector panel.
- **X11 sets `Event.KeyRepeat` when the server refuses detectable autorepeat
  (#1768).** Such a server sends each repeat of a held key as a release and a
  press with one timestamp. The backend now drops that release and reports the
  press as a repeat, so a held key sends no key up between its repeats.
- **A click on a `Combobox` or `CommandPalette` row calls the current callback
  (#1765).** Both widgets keep their rows from one frame to the next, and a row
  kept the `OnSelect`, `OnAction` or `OnDismiss` of the frame that built it. A
  form that was opened again with the same ID then wrote to the old form on a
  click. The rows now also rebuild when their hover color, highlight color or,
  on `Combobox`, padding changes.

## [v0.103.0] - 2026-12-31

### Added

- **Menu items can stay open and carry an icon (#1745).** `MenuItemCfg.KeepOpen`
  makes a pick run the actions and leave the menu open, so the user can set
  several ticks in one visit. `MenuItemCfg.Icon` draws a glyph or an SVG before
  the label with the stock padding; a menu with one gives its items a shared
  icon column, so the labels line up. Both work in `Menubar`, `MenuButton` and
  `ContextMenu`.

- **Custom tooltip cards and tooltip offsets (#1721).** `WithTooltipCfg.Card`
  builds the card content in place of `Text`, and runs only while the card is
  open. `Text` stays the accessible description. `OffsetX` and `OffsetY` move
  the card. A wrapper with neither `ID` nor `Text` takes a generated ID.

- **Quick tooltip re-show (#1721).** While one `WithTooltip` card is open, or
  for 300 ms after it closes, the next control opens its card at once. A move
  along a toolbar no longer waits the full delay at each button. RichText link
  tooltips do not change.

- **`Shadow` on the field frames (#1748).** `InputCfg`, `NumericInputCfg`,
  `InputDateCfg`, `SelectCfg`, `ComboboxCfg` and `InputGroupCfg` take a
  `Shadow *BoxShadow`, so a field can have the same shadow as the buttons beside
  it. The focus glow is drawn over it. Dropdowns and calendars keep the theme's
  popover shadow, and an `InputGroup` segment takes no shadow of its own. That
  includes `InputGroupButton`, which drew a `ButtonCfg.Shadow` cut off at the
  group edge.

- **Badge border (#1746).** `BadgeCfg.SizeBorder` draws a border on a badge or a
  dot, and `BadgeCfg.ColorBorder` sets its color. An unset color takes the label
  color at a low alpha, so the edge matches the variant with no color math at
  the call site. An unset width is no border, so existing badges do not change.

- **Tinted badge (#1719).** `BadgeCfg.Fill: gui.BadgeFillTinted` draws a pale,
  opaque fill with the label in the status color. A status variant takes the
  tint from the theme's `Color*Subtle` token, and `BadgeDefault` takes it from
  `Color`. Unless you set `TextStyle.Color`, the label is adjusted until it
  reads on the tint, so apps no longer draw their own pill for this. Solid
  badges do not change.

- **Semibold text (#1725).** `TextStyle.Semibold()` asks for weight 600. A
  family with no semibold face uses a variable face at 600, then its bold face,
  then its regular face. The default font on macOS draws a true semibold, and
  the default font on Linux draws it as bold. This needs `go-glyph` v1.32.0 or
  later.

- **`SelectOption.Detail` (#1725).** A hint at the far end of a `Select` or
  `Combobox` dropdown row. The closed field, type-ahead and the filter do not
  use it.

- **`examples/coffee_shop_demo` (#1726).** A small complete app with a finished
  look: a title bar of its own, a sidebar, cards, charts, tables and a dialog,
  in a light and a dark theme. It uses stock widgets and theme roles.

- **`TableCfg.ColumnFlex` (#1744).** `Table` columns can take the width the
  columns leave free, one weight per column in display order, as
  `GridColumnCfg.Flex` does in `DataGrid`. The measured width is the narrowest a
  flex column gets. The table reads its width from the last frame, so a resize
  settles one frame later.

- **`WindowCfg.TitlebarHeight` (#1580).** A `DecorationHiddenTitlebar` window
  can say how tall its header is, and `TitlebarArea` reports that height. On
  macOS the window buttons move to the middle of the header, where they stayed
  at the top of a header taller than the system's title bar before. They keep
  that place after a resize, a new title, fullscreen and a light or dark switch,
  and `LeadingInset` follows them. Zero keeps the platform's own height, so
  existing windows do not change. In a right-to-left app the buttons are on the
  right, and `TrailingInset` reserves their width in place of `LeadingInset`.
- **`gui.OpticalCenterLabelText` (#1749).** An `AmendLayout` hook that centers a
  container's texts on one band per font and size, so neighbors with and without
  a descender keep one baseline. `OpticalCenterText` measures each text, so they
  can differ. `Select`, tabs and menu items already use this rule.
- **Dialog button labels and confirm style (#1747).** `DialogCfg.OkYesLabel` and
  `DialogCfg.CancelNoLabel` name the buttons of the built-in dialog types, so a
  confirm dialog can say "Delete" and "Keep". An empty label keeps the locale
  string. `DialogCfg.OkYesVariant` styles the confirm button, for example
  `ButtonDanger`. Button order and initial focus do not change.

- **`TextCfg.Ellipsis` (#1722).** A single-line text can end in an ellipsis when
  the layout narrows it below its content, the way the tab strip already cuts
  its labels. The flag sets the box to fill and drops its minimum width so a
  parent can shrink it; the cut is grapheme-aware and the full text is kept for
  the next frame. Wrap and multiline modes and `IsPassword` ignore the flag, and
  a running typewriter reveal defers the cut until it completes, so an app no
  longer has to truncate the string itself. A copy from a cut, focusable text
  reads the full text: a selection that includes the ellipsis takes the hidden
  tail. A `Fade` or `Replace` content transition on the text is clipped to the
  old and current boxes, except when the style rotates or transforms the text. A
  `Numeric` roll is always clipped to its box.
- **`Event.PressSeq` (#1708).** Every pointer press gets the window's next
  number. A handler that remembers a press knows that the next one came directly
  after it when the numbers differ by 1, which `ClickCount` alone does not say.
- **`Event.ClickCount` (#1708).** A pointer press says where it is in a run of
  quick presses: 1, 2 for a double-click, 3 for a triple-click, and so on. A run
  is one button, at most 500 ms between presses and at most 4 px of travel (30
  px for a touch). macOS and web report the system's own count. It is 0 on other
  events and on keyboard or assistive activation. It belongs to a position, not
  to a widget, so a handler with several targets also compares the target.
- **`ImageCfg.Radius` (#1707).** An image can round its own corners, with no
  clipping container around it. The `BgColor` fill follows the same corners.
  Unset is square, so existing images do not change. The radius is limited to
  half of the shorter side. A remote SVG ignores it, and PDF print draws square
  corners.
- **`ToggleButtonCfg.Padding`, `SizeBorder` and `Radius` (#1707).** A toggle
  button can match the size and shape of the buttons beside it, as in a compact
  toolbar. Unset values take what `Button` takes.
- **`backend.RunE`, `backend.RunAppE` and `backend.ErrNoGPUContext` (#1706).**
  They restore the error-returning entry points that were made private in #230.
  A startup failure comes back as a wrapped error, with no exit or panic, so an
  app can log it, test it with `errors.Is` and exit in its own way. `Run` and
  `RunApp` do not change. On web, `web.RunE` no longer opens an alert before it
  returns the error; `Run` still alerts. On iOS, `UIApplicationMain` never
  returns, and a renderer failure still panics.

- **`InteractionState.FocusVisible` (#1720).** True while the widget has focus
  and the focus cue shows: the last input was a key, not a press. A Ctrl, Alt or
  Super chord does not count as a key here, except with the navigation keys. A
  custom look, or a slider `Look`, draws its focus ring from it. It is for
  non-text controls.

- **The showcase catalog selection glides (#1728).** A pick in the catalog moves
  the selected fill to the new row in place of a jump. With reduced motion it
  moves at once. `examples/showcase/catalog_glide.go` shows how to draw a moving
  mark behind a `VirtualList`. A clicked row keeps its hover fill until the
  selected fill arrives.

- **A theme can state the text color of links and status lines (#1716).**
  `ThemeCfg.ColorTextLink`, `ColorTextError`, `ColorTextWarning` and
  `ColorTextSuccess` color the text only; the fills `ColorSelect`, `ColorError`,
  `ColorWarning` and `ColorSuccess` stay. Unset, the text follows the fill as
  before, made lighter or darker until it is readable. A stated color is used
  exactly as it is. Before, an app had to write `theme.TextStyleLink.Color` on
  the finished theme.

- **Wayland lists the monitors (#1417).** `Window.Screen()` and
  `Window.Screens()` now answer on Wayland, and `EventScreensChanged` is sent.
  `Bounds` is the monitor's place in the compositor's logical space and
  `DesktopScale` is 1. Wayland has no work area or primary monitor, so
  `WorkArea` is empty and `Primary` is false: check `WorkArea.Empty()` before
  you place something in it. `Model` and `Serial` are empty, and `FrameInsets()`
  still reports `ok` false. A compositor without xdg-output gives no monitors.

- **An app can show which monitor is which (#1417).** `gui.Screen` has five new
  string fields: `Name`, `Connector` (for example `DP-2`), `Maker` (for example
  `DEL`), `Model` and `Serial`. An empty field means that no value is available:
  macOS has no `Connector`, and a virtual X11 display has only a `Connector`.
  The fields are not an identity, because two monitors can have equal values.
  `EventScreensChanged` now also reports a monitor that is swapped for another
  of the same size. Windows, macOS, X11 and Wayland answer.

- **An app can disable a menu item (#1705).** `MenuItemCfg.Disabled` greys the
  item and takes its input away: mouse, keyboard and assistive technology. Its
  submenu cannot be used. Before, only an item bound to a command could be
  disabled. `Disabled` and the command's `CanExecute` combine with OR.

- **An app can list the monitors and learn when they change (#1417).**
  `Window.Screens()` gives every monitor, with the same fields as
  `Window.Screen()`. `EventScreensChanged` reaches `Window.OnEvent` when a
  monitor is added, removed, moved or rescaled, or a work area changes, also
  while the window has no focus. A window that moves to another monitor sends
  nothing. So an app can check that a saved window position is still on a
  screen. Windows, macOS, X11 and Wayland answer. Web, iOS and Android report
  `nil` and send no event.

- **An app can read the monitor around a window and the window's frame
  (#1417).** `Window.Screen()` gives the bounds of the monitor, its work area
  (without the taskbar, menu bar, Dock or panels), `DesktopScale` (desktop units
  per logical pixel) and `Primary`. `Window.FrameInsets()` gives the width of
  the frame on each side. Both use the desktop units of `Window.Position`, so an
  app can put a second window beside the first. Before, an app had to guess the
  scale and the frame. Windows, macOS and X11 answer. Web, iOS and Android
  report `ok` false, and Wayland gives the monitor but no frame.
  `examples/multi_window` now opens its new window beside the main one.

- **A packaged macOS app can list its languages (#1589).** Set
  `languages = "en;de"` in `appinfo.toml` (`appinfo.Info.Languages`), or give
  `buildapp -languages "en;de"`. buildapp writes `CFBundleLocalizations`, and
  the entries that macOS adds to menus, such as Undo and Writing Tools, then
  show in the user's language. The first code is the fallback. Without the list,
  nothing changes: macOS shows those entries in English.

- **An app can make a data grid load its page again (#1672).** The new
  `datagrid.ReloadSource(w, gridID)` is for data that changed outside the grid:
  after a rollback, after SQL the app ran itself, or for a Refresh button. The
  grid stays on its page, and the selection and unsaved changes stay. Before, an
  app had to give the grid another `DataSource`, which started it over on the
  first page and dropped both; `RetrySource` works only after a load error. The
  Data Source guide has a section on it. When a page arrives while a cell is
  edited, Escape now puts back what the source holds, not the value from before.
  While a save runs, the grid loads nothing; a reload, another page or a search
  waits for its end.

### Changed

- **BREAKING: `Theme.With` is the one way to change a theme (#1716).** It now
  takes a function instead of patches. It copies the settings of a theme, lets
  the function change them, and builds a new theme:

  ```go
  big := gui.ThemeDark.With(func(c *gui.ThemeCfg) {
  	c.SizeBorder = 0
  	c.TextStyleDef.Size = 16
  })
  ```

  Settings that the function does not change stay as they are. Before, a recolor
  was partly lost when a theme changed again later, and a second patch of one
  widget class kept values of the first (#1703). Migration:

  | Before                            | Now, inside `Theme.With`                                                                                                     |
  | --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
  | `WithBorders(false)`              | `c.SizeBorder = 0`                                                                                                           |
  | `WithBorders(true)`               | `c.SizeBorder = 1`, already the default                                                                                      |
  | `WithPadding(false)`              | `c.Padding = PaddingNone`, `c.SizeBorder = 0`; for buttons and corners also `c.Button.Padding = PaddingNone`, `c.Radius = 0` |
  | `WithPadding(true)`               | use the theme from before                                                                                                    |
  | `AdjustFontSize(delta, min, max)` | `c.TextStyleDef.Size += delta`, with your own limits                                                                         |
  | `WithColors(ColorOverrides{…})`   | `c.ColorAccent = …`, `c.ColorBorder = …`                                                                                     |
  | `With(ButtonPatch{…})`            | `c.Button = WidgetShape{…}`, also `Input`, `Select`, `Dialog`, `Container`                                                   |
  | `With(MenuPatch{…})`              | `c.Menu = MenuShape{…}`                                                                                                      |

- **BREAKING: a theme states one value per size (#1716).** `ThemeCfg.Padding`,
  `Radius`, `Spacing` and `TextStyleDef.Size` are the medium step. The smaller
  and larger steps are calculated from them, so one change moves them all. A
  theme that wants other proportions sets the steps. The built-in themes look
  the same. The command palette, the theme picker, the date roller, the list of
  a Select, the rows of the file browser and the column chooser of the data grid
  now follow the padding of the theme. The fields of `Theme`, such as
  `Theme.PaddingSmall`, stay. Migration for `ThemeCfg`:

  | Removed                                                         | Now                               |
  | --------------------------------------------------------------- | --------------------------------- |
  | `PaddingSmall`, `PaddingMedium`, `PaddingLarge`                 | `Padding`, `PaddingSteps`         |
  | `RadiusSmall`, `RadiusMedium`, `RadiusLarge`                    | `Radius`, `RadiusSteps`           |
  | `SpacingTight`, `SpacingSmall`, `SpacingMedium`, `SpacingLarge` | `Spacing`, `SpacingSteps`         |
  | `SizeTextTiny` … `SizeTextXLarge`                               | `TextStyleDef.Size`, `TextSteps`  |
  | `PaddingButton`, `PaddingField`                                 | `Button.Padding`, `Input.Padding` |
  | `FillBorder`                                                    | nothing: no code read it          |

- **BREAKING: an app can no longer write the current widget styles (#1716).**
  `DefaultTextStyle`, `DefaultScrollbarStyle`, `DefaultDialogStyle` and
  `DefaultDataGridStyle` are now private, and so is the type `DialogStyle`. A
  value written there was lost at the next theme change. Change a theme with
  `Theme.With`, or one widget with its `Cfg`. To read:

  | Before                         | Now                             |
  | ------------------------------ | ------------------------------- |
  | `DefaultTextStyle`             | `CurrentTheme().TextStyleDef`   |
  | `DefaultScrollbarStyle`        | `CurrentTheme().ScrollbarStyle` |
  | `DefaultDialogStyle.TextStyle` | `CurrentTheme().TextStyleDef`   |
  | `DefaultDataGridStyle`         | `CurrentDataGridStyle()`        |

- **An app that does not import `gui/highlight` no longer links chroma
  (#1710).** Package `gui` imported `gui/highlight` for two types, so every app
  carried all of chroma's lexers and registered them at start. The types moved
  to the new `gui/highlight/token` package, and `gui/highlight` keeps aliases,
  so no code changes. In `examples/get_started`, built on macOS arm64 with
  `-ldflags="-s -w"`, the binary goes from 18.3 MB to 14.7 MB, and about 32,000
  allocations at start are gone. An import of `gui/highlight` still links
  chroma, even if the app names only `highlight.Token` or
  `highlight.Highlighter`: for those types alone, import `gui/highlight/token`.

- **BREAKING: `NativePlatform` has a new method (#1417).** A backend outside
  this repo must add `WindowScreens() []gui.Screen`. Return `nil` where the OS
  does not list the monitors. Apps need no change.
- **Windows file dialogs with no `Filters` resolve shortcuts (#1690).** When the
  user chooses a shortcut, `OnDone` now gets the path of the file it points to.
  Before, a dialog with no `Filters` gave the path of the `.lnk` file itself. A
  dialog with filters already gave the file, so both now do the same. This also
  holds for a save dialog with no `Filters` and no `DefaultExtension`: if the
  user picks an existing shortcut there, the app overwrites the file it points
  to, not the shortcut. An app that needs the path of the `.lnk` file can no
  longer get it from the Windows dialog; `InWindowOpenDialog` still gives it.
  The dialog also shows "All files" as its file type, where the box was empty.

- **The default font on macOS is the system font, SF.** It was an empty family,
  which go-glyph resolves to Helvetica. Text widths change in every app that
  uses the default font. PDF output still uses Helvetica.
- **Small color emoji on macOS are larger.** `go-glyph` is now v1.33.0, which
  draws Apple Color Emoji at the size CoreText draws it. A 13 pt emoji takes 17
  pt, not 13 pt.
- **Tooltips have a gap by default (#1721).** The default card overlapped its
  control by 3 px and sat 3 px to the left. It is now 4 px away from the control
  and not shifted, for `WithTooltip` and `Tooltip`. For the old position, set
  `OffsetX` and `OffsetY` to `gui.SomeF(-3)`.

- **The focus ring shows for keyboard use only (#1720).** After a mouse click or
  a touch tap, a button, toggle, list or other non-text control shows no focus
  glow, outline, focus border or focus fill. A key press brings the cue back. A
  Ctrl, Alt or Super chord does not, except with the navigation keys. A text
  field (`Input`, `NumericInput`, `InputDate`, `Combobox`) shows its cue in both
  cases. Focus itself does not change: tab order, key dispatch and accessibility
  work as before. A custom look that draws its own ring from
  `InteractionState.Focused` keeps the old behavior until it reads
  `FocusVisible`. A custom look around a text field stays on `Focused`.

### Fixed

- **X11 reports a held key as other platforms do (#1745).** The backend now asks
  the server for detectable autorepeat, so a held key sends no key up between
  its repeats, and each repeated key down has `Event.KeyRepeat` set. A held
  Space no longer clicks a button on every repeat or restarts a hold button, and
  a held Enter or Space flips a `KeepOpen` menu item once.

- **A `ContextMenu` stays open on a submenu item (#1745).** A click or Enter on
  an item with a submenu closed the whole menu, against the documented rule. The
  menu now stays open, as `Menubar` and `MenuButton` do.

- **A focused `Button` with a `Shadow` shows the focus glow (#1748).** The
  button's own shadow took the place of the glow. Both are now drawn.

- **A disabled weekend day in `DatePicker` draws as any disabled day (#1725).**
  It kept the weekend color, faded to the disabled strength.

- **An open `CommandPalette` or `Combobox` follows a theme change (#1725).**
  Their rows were cached by theme name, which `Theme.With` keeps, so a changed
  color did not show until the list changed. They are cached by theme identity,
  and by text style, so a changed `TextStyle` also shows at once.

- **Quiet text takes the theme's own role colors (#1725).** A theme that sets
  `ColorTextSecondary`, `ColorTextLabel` or `ColorTextDisabled` to a separate
  hue now gets it in menu shortcut hints, date picker weekdays and other quiet
  days, disabled segments, field labels and `DataGrid` sort and filter marks.
  Text in a color of your own keeps its hue, as before.

- **Bold in variable fonts, and SVG weight 600 (#1725).** A family that ships
  only as a variable font, such as SF on macOS, drew bold text as regular. It
  now draws bold, so the text changes its look and its width. SVG text with
  `font-weight: 600` was drawn as regular on native builds and is now semibold.

- **A frameless window is no longer drawn shifted on old Intel drivers on
  Windows.** With Intel's 9.x and 10.x drivers (seen on HD Graphics 4000), the
  content of a resizable `DecorationNone` window sat below and right of its
  place, with a black band at the top and left, until it was maximized. Such a
  window now opens without the sizing-border style on those drivers. It has no
  Aero snap or drop shadow there. Other drivers do not change. Drivers outside
  these two lines that do the same can use `GOGUI_RENDERER=soft`.

- **A frameless window no longer flashes a border on focus change on Windows
  (#1742).** A `DecorationNone` window showed a frame inside its edges for a
  moment when it lost or got focus. Windows painted the sizing frame, which the
  window keeps for resize, snap and shadow, over the content. The window now
  asks Windows not to repaint it.

- **Large `GridColumnCfg.Flex` weights keep their ratio (#1744).** `DataGrid`
  capped a weight at 1e6, so weights of 1e6 and 2e6 shared the free width
  equally. They now share it 1 to 2.

- **macOS: the header no longer draws under the window buttons on leaving
  fullscreen (#1580).** `Window.TitlebarArea` stayed zero until the exit
  animation ended, about half a second after the buttons came back.
  `Window.IsFullscreen` now turns false when the window returns to its size.

- **Showcase loading page.** The page no longer shows a percentage or a size
  while it downloads. The count went past 100% because the server sends the file
  compressed. The spinner and the label stay.
- **DataGrid no longer reads two slow clicks as a double-click (#1708).** It
  timed clicks in frames, and an idle window draws few frames, so two clicks
  seconds apart could start a cell edit or auto-fit a column. It now reads
  `Event.ClickCount`, and `Event.PressSeq` to check that no other press came
  between the two.
- **Two quick clicks on different words no longer select the second word
  (#1708).** `Text`, `Input`, `RTF`, `Markdown` and the file browser timed
  presses on their own, without looking at where they were. They now use
  `Event.ClickCount` and `Event.PressSeq`, so a double-click has one rule
  everywhere: 500 ms instead of 400 ms in text and 300 ms in the file browser,
  or the system's own setting on macOS and web. Two assistive activations in a
  row no longer count as a double-click. A Ctrl or Cmd click in the file browser
  no longer pairs with a plain click that follows it, which opened that file
  alone and dropped the other marks.
- **A rounded image with a `BgColor` no longer shows square corners (#1707).**
  Inside a rounded `Clip` container, every screen backend filled the background
  as a square behind the rounded image.
- **A later window that fails to open now closes the earlier ones in full
  (#1706).** On X11, Win32 and Metal, `OnInit` had run for those windows, but
  `WindowCleanup` did not, so `w.Ctx()` stayed live and animations kept running.
  Metal did not destroy them either.
- **A close of the main window now closes the other windows in full (#1706).**
  On X11 and Win32, `RunApp` returned with the other windows still open and
  registered.

- **iOS: no `traitCollectionDidChange:` deprecation warning (#1696).** An app
  built for iOS 17 or later now learns of light/dark changes through
  `registerForTraitChanges:`. iOS 15 and 16 keep the old override. On all
  versions, a trait change that is not light/dark (a size class change on
  rotation, for example) no longer sends an appearance change.
- **Derived colors stay visible on themes that mix light and dark surfaces
  (#1718).** A theme with, for example, a white background and a black panel
  could get a control edge or a status text color that was the same as one of
  its surfaces. The derivation now also tries the other lightness direction.
  Preset colors do not change.
- **X11: the screen change event follows the monitor that owns the window scale
  (#1692).** A move into the area where two monitors overlap could change the
  result of `Screens` without an `EventScreensChanged`. That event is now sent.
  A window with its corner off every monitor also no longer reads the monitor
  list again on each move.
- **The scrollbar thumb is visible on light themes (#1718).** The default thumb
  took the pressed-surface color `ColorActive`, which was 1.27:1 on a light
  panel. The thumb now takes the hue of `ColorBorder` and is at least 3:1 on the
  background, panel and interior colors, in each preset. It is darker on light
  themes and lighter on dark themes. `ScrollbarCfg.ColorThumb` still sets the
  color of one scrollbar.

- **A finished theme no longer changes through the app's own objects (#1716).**
  A theme now keeps a copy of the gradient, transform and font features of
  `ThemeCfg.TextStyleDef`, as it already did for the shadows. Before, an app
  that changed such an object later also changed the theme.

- **Typing in a closed Select shows the match in a `Themed` part too (#1716).**
  The list opened at a position calculated with the theme of the window. With
  thicker borders in the `Themed` part, the match could be outside the visible
  part of the list. The position now uses the theme that draws the Select.

- **The scrollbar no longer covers the rows of a Combobox with no padding
  (#1716).** The list keeps room for the bar on its end side, also for a wider
  bar (`ThemeCfg.SizeScrollbar`).

- **A DataGrid's filter row has the input border of the theme (#1507).** Before,
  a theme that changed the border of all inputs did not change the inputs of the
  filter row, but it did change the quick filter of the toolbar. The border is
  now `ThemeCfg.Input.SizeBorder` for both, unless the grid sets
  `SizeBorderFilter`. The toolbar's minimum line height counts that border too,
  so the text still fits.

- **A toast is now drawn above an open dialog (#1688).** Before, a dialog, alert
  or drawer dimmed or hid a toast, its buttons got no events, and hover did not
  pause its timer. Now a toast is visible and usable over them, and hover over
  its body (not over a button) pauses the timer. A click on a toast over a
  drawer's dimmed window does not close the drawer, and Tab reaches the toast's
  buttons. A toast can cover a dialog button in its corner until the toast goes
  away.

- **A submenu item under a disabled parent does not run (#1705).** When a parent
  item became disabled with its submenu open, Enter still ran the selected
  child. The selection now moves to an item that can be used.

- **A password is no longer in the accessibility tree.** The text of an `Input`
  with `IsPassword` was the accessible name of its text shape, unmasked, so a
  screen reader or any other program that reads the tree got the password. The
  name is now the bullets that are on screen. A placeholder is still read.

- **X11 window properties are written little-endian (#1700).** `_NET_WM_ICON`,
  `_NET_WM_WINDOW_OPACITY` and `_MOTIF_WM_HINTS` were built from host memory
  through `unsafe`, but xgb always declares LSBFirst, so on a big-endian host
  the 32-bit values would arrive byte-swapped. They are now encoded with
  `binary.LittleEndian`, and a test pins the wire bytes.

- **X11 windows now publish `_NET_WM_PID` and `WM_CLIENT_MACHINE` (#1689).** The
  Linux X11 backend did not set either property on created windows, so tools
  such as `wmctrl -lp` reported PID `0` and window managers could not match a
  window to its owning process. Both properties are now written during window
  creation when the host name and PID are available.

- **macOS window managers can restore a window's frame (#1697).** An assistive
  app can set `AXEnhancedUserInterface` on an app. AppKit then animated each
  accessibility move and resize, and the two requests overwrote each other, so
  Display Maid and similar tools left the window with the wrong position and
  size. Go-Gui now ignores that attribute.

- **The web save dialog no longer doubles the file extension (#1693).** The
  browser backend added `DefaultExtension` to the suggested name even when
  `DefaultName` already ended in it. So an app that follows the documented
  pattern, `DefaultName: "notes.txt"` with `DefaultExtension: "txt"`, offered
  `notes.txt.txt`. The extension is now appended only when the name does not end
  in it, ignoring case. This holds for the browser save picker and for the
  fallback that answers when the browser has no picker.
- **A freeze of the window no longer loses a visibility change (#1417).**
  `Window.Freeze` from another goroutine, just as the window was hidden or
  shown, could drop `EventVisibilityChanged` for good. The event is now sent.

- **File dialog filters take `"*"`, `"*.*"` and `"*.pdf"` (#1690).** An "All
  files" filter with `"*"` opened no dialog, and `OnDone` got `invalid_cfg`. Now
  `"*"` and `"*.*"` show every file, and `"*.pdf"` means `"pdf"`. The dialog of
  the operating system joins all filters into one, so one filter that shows
  every file makes it show every file. That now also holds for a filter with no
  extensions, which that dialog ignored when another filter had some. The
  in-window browser keeps the filters apart, and adds its own "All files" only
  when no filter of the app shows every file. `"tar.gz"`, `"a*b"` and a wildcard
  in `DefaultExtension` are still errors. The Dialog guide has a new section on
  file dialogs, filters and the default extension.

- **A placeholder follows the field's `TextStyle` (#1525).** An empty `Input`,
  `NumericInput`, `Select`, `Combobox` or `InputDate` with its own `TextStyle`
  and no `PlaceholderStyle` drew its placeholder at the theme's text size, so
  the field changed height at the first typed character. The default now takes
  the font, size and spacing of `TextStyle`. A text color of your own shows
  dimmed; the theme's text color, or none, gives the theme's placeholder color.
  `InputDate` now also uses a theme's `ColorTextPlaceholder`.

- **`SuppressSystemEditItems` removes the macOS entries in every language
  (#1589).** It found AutoFill, Writing Tools and Start Dictation by their
  English titles, so they stayed in an app that lists its languages. It now
  finds them by their AppKit identifier or action. It also cleans an app's own
  Edit menu that has a translated title, such as "Bearbeiten".
- **The input method candidate window opens at the caret when there is no
  preedit (#1679).** A focused editable field now reports its caret position on
  every rendered frame, before the first composition key. Before, Go-Gui
  reported it only while it drew a preedit. Sogou on fcitx 4 draws its own
  pinyin and sends no preedit, so its candidate window opened at the top-left
  corner of the screen. On X11 the position also follows a moved window.
- **Screen readers on Linux now see Go-Gui apps (#1677).** The AT-SPI bridge
  never registered, because the registry rejected its call, so Orca and other
  clients found no application. It now registers and answers as `at-spi2-core`
  defines: the tree has the window as a frame with its title and active state,
  widgets have the right roles, names and direct children, a button with only a
  text child takes its name from it, and focus, value, name and child changes
  and announcements are signaled. Screen coordinates (mouse review) and the
  AT-SPI Text interface (reading, caret movement and selection) are not yet
  supported.
- **Chinese input starts with a fcitx 4 that has no `fcitx-ipcportal` module
  (#1661).** Some systems, such as Kylin V10 (juniper), ship fcitx 4 without it,
  and Go-Gui found no input method there. On X11, Go-Gui now also speaks fcitx's
  classic D-Bus interface, and tries it last.
- **A D-Bus session bus that hangs no longer blocks startup on Linux (#1664).**
  A bus that accepted a connection and never answered left the window blank, or
  stopped it from opening at all. Accessibility and input-method setup now run
  off the main thread, and every D-Bus connect and setup call has a deadline, so
  a bad bus costs accessibility or the input method and never the window. A key
  typed before the input method has connected is typed as plain text. The system
  tray, secret storage and keep-awake calls have deadlines too. None of them,
  nor the input method or accessibility, starts a session bus with `dbus-launch`
  any more when none is running.
- **A window no longer keeps its old background on Windows with an Intel driver
  (#1675).** When a frame drew nothing but its background, the next frame's new
  background could be lost, for example after a theme change. Each frame called
  `wglMakeCurrent` also when the context was current already, and the clear
  right after it sometimes had no effect. The call is now left out then.
- **A translucent custom shader is no longer too bright on the web (#1669).**
  Translucent pixels and anti-aliased edges of a `Shader` covered too little of
  the page behind them.
- **Translucent backgrounds, shadows and text are correct on a non-opaque window
  on macOS and iOS (#1669).** On a `Transparent` window or a window with
  vibrancy, a translucent background was too bright, and the desktop showed
  through drop shadows, anti-aliased edges and text, even inside an opaque
  panel. A translucent background with vibrancy now looks darker than before,
  which is the correct result. The pixels now match the GL renderer. Opaque
  windows do not change.
- **A translucent background of a `Transparent` window is no longer too bright
  on OpenGL (#1663).** On Linux and Windows, the clear wrote straight alpha, and
  the compositor reads premultiplied alpha. So `RGBA(255, 255, 255, 128)` added
  white to the desktop instead of covering half of it. The GL renderer now
  matches the soft renderer. Opaque windows do not change.
- **A `Transparent` window no longer shows the desktop through shadows and text
  on OpenGL (#1662).** On Linux and Windows, each translucent draw over an
  opaque pixel lowered the alpha of the window there. So the desktop showed
  through drop shadows, anti-aliased edges and text, even inside an opaque
  panel. The alpha now stays at 1 over an opaque pixel. Opaque windows do not
  change.

## [v0.102.0] - 2026-12-22

### Added

- **`Locale` names for icon-only buttons (#1657).** New fields: `StrPrevMonth`,
  `StrNextMonth`, `StrPrevPage`, `StrNextPage`, `StrIncrease`, `StrDecrease`,
  `StrMoreItems`, `StrMoveColumnLeft`, `StrMoveColumnRight`, `StrPinColumnLeft`,
  `StrPinColumnRight`, `StrUnpinColumn`, `StrCollapse`, `StrExpand`,
  `StrFirstPane` and `StrSecondPane`. The bundled locales have all of them. A
  locale of your own that leaves one out uses the English text.
- **Input with fcitx 4 on X11 (#1646).** Some systems, such as Kylin V10 and UOS
  20, have only fcitx 4. It does not serve the IBus protocol, so Chinese input
  did not start there. When no IBus service is on the bus, Go-Gui now uses the
  fcitx D-Bus interface (`org.freedesktop.portal.Fcitx`). Systems that have
  IBus, or fcitx 5 with its IBus frontend, do not change.

- **`DecorationHiddenTitlebar` on every desktop backend (#1580).** The content
  now runs the full window height on Windows, X11 and Wayland, as it did on
  macOS. `Window.TitlebarArea()` reports the strip height, the inset to keep
  clear of the macOS traffic lights, and whether the OS draws the controls. The
  new `gui.WindowControls` draws minimize, maximize/restore and close where the
  OS cannot, and nothing on macOS. On X11 and Wayland, gui resizes from the
  window edges itself.
- **`Grid` and `UniformGrid`: rows and columns that line up (#1579).**
  `gui.Grid(gui.GridCfg{Columns, Rows, ...})` lays views in rows and columns.
  Each column and row is a track: `TrackFixed(px)`, `TrackFit()` (the largest
  cell in it) or `TrackFill()` (a share of the free space, equalized like Fill
  children of a Row). A Fit grid is the sum of its tracks, so it works inside a
  Fit `Column`, and a Fit track works for any view, not only text. Children flow
  row by row into the next free cell. `gui.GridCell` chooses a cell (`Row` and
  `Column`, both `Opt[int]` because 0 is a cell) or spans more than one
  (`RowSpan`, `ColSpan`), and adds no layout node. `Spacing` is the column gap
  and, unless `RowSpacing` is set, the row gap. A Fill or Fixed grid that is too
  small shrinks Fill tracks to their minimum sizes, then Fit tracks, then
  overflows. RTL mirrors the columns. `gui.UniformGrid` gives every cell the
  size of the largest child (`Columns`, `Rows`, `FirstColumn`), like WPF's
  `UniformGrid`. `gui.Debug` (category `DebugSizing`) reports a grid the layout
  repairs silently: `Wrap` or `Overflow` set, a cell outside the grid or over
  another, a `GridCell` in a `UniformGrid`, a child past the last cell. See
  `examples/grid/` and `docs/specs/grid-layout.md`.

- **`Window.Show` brings a window to the front on Wayland (#1592).** It did
  nothing there, because a Wayland client cannot raise its own window. It now
  asks the compositor through `xdg_activation_v1`, naming the last input event
  and the focused window, so `Show` called from a click in one window brings
  another window of the app to the front. The compositor decides whether to
  grant it. Without the protocol (weston, older compositors) `Show` still does
  nothing.

- **`ListboxCfg.ItemView`: custom row content (#1583).**
  `ItemView func(opt ListboxOption, state ListboxRowState) View` builds the
  content of each selectable row, so a row can hold an icon, a title and a
  second line of text instead of one line of `Name`. `ListboxRowState` gives
  `Selected`, `Focused` and `Index` (the position in `Data`, subheadings
  counted). The list still paints the fill, hover and focus ring, and still
  handles click, drag, keys and accessibility. You do not set a row height: with
  `ItemView` the list measures each built row, so rows may differ in height and
  wrapped text works. The first frame uses an estimate, and the list corrects
  the scroll position without a visible jump. Subheadings never call `ItemView`.
  Keep the content non-interactive: a child that consumes a click stops the row
  from selecting. `VirtualList` gets no selection; use this when you need it.
  See `examples/showcase` (Listbox page).

- **Showcase `-component NAME` flag (#1634).** The showcase opens at the named
  component's demo. With `-screenshot FILE` it renders that demo to a PNG and
  exits, so a coding agent can check a widget change. `-h` lists every valid
  name by group. An unknown name prints the list, grouped, and exits with
  status 2. The catalog list scrolls to the chosen entry.

- **`Window.Drawer` (#1575).**
  `w.Drawer(DrawerCfg{Edge, Size, Title, Content, CurtainColor, ClickOutsideDisabled, EscapeDisabled, OnDismiss})`
  shows a modal panel that fills one window edge (`DrawerStart`, `DrawerEnd`,
  `DrawerTop`, `DrawerBottom`) with the window dimmed behind it. It uses the
  dialog slot (`DialogDrawer`), so the one-dialog rule, Escape, focus trap and
  focus return are the dialog's own. A click on the dimmed window closes it and
  runs `OnDismiss(DismissOutside)`; Escape runs `OnDismiss(DismissEscape)`.
  `ClickOutsideDisabled` keeps it open on a click. `Content` is called on every
  frame, so it can read window state. `Size` is the panel width (left, right) or
  height (top, bottom), 360 when zero, and never above the window. The panel
  slides in from its edge and out again on Escape or a click outside, over 200
  ms, while the curtain fades. The panel keeps its size during the slide, so the
  content does not reflow. Content taller than the panel scrolls inside it.
  `w.DialogDismiss()` closes it at once, and a window that asks for reduced
  motion gets no slide. Additive, no migration.
- **Dialog curtain and `Window.Alert` (#1575).** `DialogCfg.CurtainColor` dims
  the window behind a dialog. It is unset by default, so no existing dialog
  changes. The curtain only paints: clicks outside the dialog stay blocked.
  `w.Alert(AlertCfg{Title, Body, Level, CurtainColor, OnDismiss})` shows a new
  `DialogAlert` dialog: a severity icon (`AlertInfo`, `AlertWarning` or
  `AlertCritical`, the `NativeAlertLevel` values the native message dialog
  already uses) beside the title, the body, one OK button and the theme backdrop
  as curtain. Escape and OK both run `OnDismiss`. `DialogCfg.AlertLevel` picks
  the icon for a `DialogAlert`. Additive, no migration. ||||||| 69a8fee8
- **An app can read what a data grid has not saved yet (#1629).** The new
  `datagrid.GetCRUDStats(w, gridID)` returns `Saving`, `SaveError` and the
  counts of `New`, `Changed` and `Deleted` rows, for a grid with the CRUD
  toolbar, with `Rows` or a `DataSource`. Before, an app learned of a failed
  save only from `OnCRUDError` and kept a copy of the text. Cancel calls no app
  callback, so a banner showing that copy stayed after Cancel had thrown the
  changes away. A view that reads `SaveError` while it builds shows the text
  until Cancel, the next change or a save, and the counts tell whether to ask
  before the window closes. The Data Source guide's banner example now reads it,
  and the guide has a "State of the save" table.

- **An app's own page bar can show the rows on the screen (#1623).**
  `SourceStats` has the numbers of the grid's page bar: `FirstRow` and `LastRow`
  by position (`Rows 176-225/300`, with `RowCount` as the total), and `Page` and
  `PageCount` by cursor (`Page 2/8`). An app that hides the bar with
  `ShowPager: new(false)` can now show where the user is in its own words.
  Working it out from `PageIndex` gave wrong numbers after a new page size or a
  page that failed to load. A total below the rows on the screen, from a source
  that counts in a second query while rows are deleted, no longer turns the
  range around: the bar showed `Rows 251-240/240` and now shows
  `Rows 251-300/240`.

- **A data grid tells the app when a page fails to load (#1619).** The new
  `DataGridCfg.OnLoadError(text, ctx)` runs once for each fetch of the
  `DataSource` that fails, beside `OnCRUDError` for a failed save. Before, an
  app had to compare `GetSourceStats(...).LoadError()` between frames to log a
  failure or show a notice, and a retry that failed again with the same text
  looked like no new failure. A retry that fails again now runs it again; a
  fetch that a newer one replaced does not. A source that pages neither by
  position nor by cursor runs it once with that message.

- **`Popover` and the shared `OverlayCfg` (#1575).** A new widget shows
  arbitrary content in a floating panel next to a trigger. `OverlayCfg` is the
  shape later overlays embed: `Placement` (twelve side and alignment values,
  default `PlacementBottomStart`), `OffsetX`/`OffsetY`, `EscapeDisabled`,
  `OutsideDisabled`, `OnDismiss(DismissReason, *Window)` and `FloatZIndex`.
  `Trigger` is a `func(toggle func(EventCtx)) View`: wire `toggle` into the
  `OnClick` of your own button, because a control that handles its own press
  never lets it reach a wrapper. Opening moves focus into the panel. Escape
  closes it and returns focus to the control that had it before. Moving focus
  out of the panel, by a press on another focusable control or by Tab, closes it
  with `DismissOutside` and leaves focus where the user sent it. `PopoverShow`,
  `PopoverDismiss` and `PopoverIsOpen` take the effective ID. Closing the window
  does not close a popover. Additive, no migration.
- **Check and radio menu items (#1575).** `MenuItemCfg` gains `Check`
  (`MenuCheckNone`, `MenuCheckCheckbox`, `MenuCheckRadio`) and `Checked`, with
  the constructors `MenuItemCheck(id, text, checked)` and
  `MenuItemRadio(id, text, checked)`. A submenu, `MenuButton` or `ContextMenu`
  that holds one gives every item a gutter, so labels line up, and draws a check
  mark or a dot on a checked item. The app owns `Checked`: toggle a checkbox in
  `Action`, and for a radio set the chosen item and clear the others, then build
  the items from that state. A pick closes the menu, as for any leaf. A
  top-level menubar item ignores `Check`. The item keeps the menu item role and
  sets `AccessStateChecked`. The web backend exposes it as `aria-checked` and
  Windows as the Toggle pattern, so Narrator says "checked" (#1622). The macOS
  backend does not map it yet. An unchecked item reads as a plain item. The
  native macOS menubar does not show the mark yet. Additive, no migration.
- **`MenuButton` (#1575).** A button that opens a menu of `MenuItemCfg` items. A
  click, Enter, Space or the Down key opens it with the first item selected.
  Choosing an item closes the menu and returns focus to the button, as Escape
  does. `MenuButtonCfg` embeds `OverlayCfg`, so `Placement`, `OffsetX/OffsetY`,
  `EscapeDisabled`, `OutsideDisabled` and `OnDismiss` work as on `Popover`.
  `DismissReason` gains `DismissSelect`, which `OnDismiss` gets after an item is
  chosen. `Action` runs with the item ID. `MenuButtonShow`, `MenuButtonDismiss`
  and `MenuButtonIsOpen` take the effective ID. Additive: a new `DismissReason`
  value only reaches code that opts in with a `MenuButton`.
- **`NumericCurrencyModeCfg` is documented (#1534).** The Currency Mode section
  of the Numeric Input guide now shows `CurrencyCfg` with a symbol and a side,
  and says that only an all-zero struct takes the default `$` (and `%` for
  `PercentCfg`), so a `Position` with no `Symbol` shows none. No behaviour
  change.
- **A Native Menubar guide in the showcase (#1534).** `NativeMenubarCfg` had no
  guide. The new page, Native Menubar in the App group, says that only macOS has
  a native menubar, how a click reaches a command or `OnAction`, which menus the
  framework adds, and what each item field does. It also records that
  `NativeMenuItemCfg.CommandID` is not read: a click looks up the item's `ID` in
  the command registry. The `App.SetNativeMenubar` comment said it resolved
  `CommandID`; it now says what it does. No behaviour change.
- **A Mouse Lock guide in the showcase (#1534).** `MouseLock` had no guide. The
  new page, Mouse Lock in the App group, covers the callbacks, that nothing
  unlocks for you, window coordinates in a lock callback, which button owns the
  lock, and `Cancel` and `MouseCancel`. `MouseLockCfg.CursorPos` is documented
  as not read. No behaviour change.
- **A Color Fields guide in the showcase (#1534).** `ColorFields` had no guide.
  The new page, Color Fields in the Entry group, says how the hex, RGBA and HSL
  inputs commit (on every keystroke that parses), that the app owns `Value`, how
  a gray keeps its hue, and what each layout option shows. The showcase shows
  guides with no demo as doc pages. No behaviour change.
- **An app can follow and change the page of a data grid with a `DataSource`
  (#1603).** The grid tells the app each page it goes to, whether by ▶, Jump,
  the page keys, a search or another source: `OnPageChange` gets the page by
  position, and the new `OnCursorChange` gets the cursor by cursor. The app
  stores it and gives it back in `PageIndex` or `Cursor`; a value it changes
  moves the grid, the value the grid told it does not. Before, the app could not
  know the page, and setting `PageIndex` again after the user had moved on did
  nothing. Ctrl+Page Up/Down and Alt+Home/End now page a source grid too; by
  cursor, Alt+End does nothing, as the grid has no cursor of the last page.
- **A data grid's page bar can be hidden, for an app with its own page buttons
  (#1603).** `ShowPager: new(false)` hides it, with `Rows` or a `DataSource`;
  the grid still pages, and the rows get the bar's height. The app shows the
  state from `GetSourceStats`; the new `SourceNextPage` and `SourcePrevPage`
  step the grid as ▶ and ◀ do, from the rows shown, and `RetrySource` asks again
  for a page that failed, as the bar's Retry does. The new `SourceStats.CanNext`
  and `CanPrev` say whether a step would move the grid now. Before, the bar
  always showed, so such an app had two sets of buttons.
- **A Data Grid Paging page in the showcase (#1578).** It shows the two ways to
  show a data grid's rows in pages: from a `DataSource`, which the grid asks for
  one page at a time, and from `Rows` the app holds. Switches try out pages by
  position and by cursor, the page size, a total that is not known, a slow
  source and a page that fails to load. The guide below it explains the page bar
  and says what an app can and cannot do with it. Its code blocks, and those of
  the Data Source guide, are now compiled and run by tests.

||||||| parent of c7c8576 (docs(colorfields): add the ColorFields guide and
complete ColorFieldsCfg comments (#1534))

- **Slider thumb styling, focus ring on the thumb (#1577).** `SliderCfg` grows
  `ColorThumbBorder`, `SizeBorderThumb` and `RadiusThumb`: the thumb's border
  color, border width and corner radius. The border color and width fall back to
  the slider's own; the radius falls back to half the thumb size, which renders
  the circle the thumb has always drawn — and a set radius can square its
  corners. The keyboard-focus ring now draws around the thumb instead of around
  the whole control, so the glow follows the handle the arrow keys move. The
  thumb renders as a rounded rect whose default radius (half the thumb size)
  draws the same circle as before.

- **The text cursor over selectable `Text` (#1581).** `Text` with `Focusable`
  and a non-empty `ID` is selectable: a click places the caret, a drag selects a
  range, a double-click selects a word, and Shift with the arrow keys,
  Cmd/Ctrl+A and Cmd/Ctrl+C work from the keyboard. The pointer showed nothing
  over such a text, so a reader could not see that it can be selected. The
  I-beam now shows over every selectable `Text`, as over an `Input` field, and a
  move that stays inside the text keeps it without asking for a frame. A `Label`
  stays the plain form; a caller that wants selection writes the text as `Text`.

- **The text cursor over selectable `RTF` and `Markdown` (#1588).** The rich
  text views already select — an `RTF` block takes `Focusable`, a `Markdown`
  document selects across its text blocks when it is focusable, and both got the
  non-left-press guard in #1587 — but the pointer showed nothing over them, so
  the affordance `Text` got in #1581 stopped at plain text. The I-beam now shows
  over both: everywhere on a selectable `RTF` block, and over the selectable
  blocks of a focusable document. The block claims the hover walk the way `Text`
  does (#1581), so an ancestor's hover cursor — a drag-to-scroll container's
  grab hand over an overflowing strip — cannot paint over the affordance. A link
  still wins the pointing hand and a run with a tooltip keeps the plain arrow:
  the move handler arms those at event time, and the hover hook re-derives the
  same decision from the current runs, so a rebuild that puts a link or a
  tooltip under a parked pointer still shows the right cursor. Fenced code,
  tables and the other non-selectable kinds stay plain, as do disabled and
  unnamed views: the cursor never promises a selection the click handler would
  refuse. The selection highlight also grows a little beyond the text it covers,
  with more room above the letters than below — the ascender ink reaches nearly
  to the box top, while the descent holds slack — so both edges read as far off
  the text as a browser's selection. Selectable `Text` grows the same way. An
  `Input` clips the highlight to its content box: a field sized to its text
  scissors the growth back, while a taller fixed-height field shows it. The
  caret keeps the exact text height.

- **Type-ahead in `Select` (#1582).** With a select focused, typing the first
  letters of an option moves the highlight to it. The match ignores case (the
  same folding as `Combobox`, #1542) and skips subheadings. While the list is
  open, letters typed within a second of each other build a longer prefix; a
  pause or a close starts a new search. The same letter typed again steps to the
  next option that starts with it, and the search wraps. A closed select opens
  on a match and ignores a letter that matches nothing. Type-ahead moves the
  highlight only: it does not filter the list or change the selection, so Enter
  or a click still makes the choice. A long list can now be used from the
  keyboard without arrowing through it. The Select and Combobox docs now say
  when to use each: Select to pick one or many values from a fixed list with
  optional subheadings, Combobox to pick one value by typing to filter.

- **A Common Types page in the showcase and in `docs/common-types.md` (#1536).**
  The widget guides name types such as `Padding`, `Color`, `Sizing`,
  `TextStyle`, `ColorSet` and `Opt[T]` in their property tables, but did not
  tell what they are or how to make one. The new page tells this once, for each
  type. In the showcase, each widget guide now ends with this page, so a reader
  does not leave the widget to look up a type. A type that only one widget — or
  one pair of widgets — uses is explained in that widget's guide: the Select and
  Combobox guides now have a `SelectOption` table, and the Menus guide has a
  table of the item helpers (`MenuItemText`, `MenuSeparator`, `MenuSubtitle`,
  `MenuSubmenu`) and the `CommandID` field.

- **`NoMinWidthFloor` on `SelectCfg` and `InputDateCfg` (#1493).** As on
  `InputCfg`, it keeps the theme's field minimum width
  (`Theme.SizeFieldMinWidth`, 160 px by default) off a field with no `MinWidth`,
  so the field can fit a box narrower than that, such as a data grid cell.

- **`Window.TextDir` for widget code (#1515).** It returns the text direction of
  the widget that is being generated: the nearest container's `TextDir`, else
  the locale's. A widget that selects a glyph by direction calls it from
  `GenerateLayout`, so that a `TextDir` set on a container also changes the
  glyph. Outside generation it returns the locale's direction.

- **`SidePanelCfg.Side` for a panel at the end of its row (#1513).** Set
  `Side: gui.PanelSideEnd` on a `SidePanel` placed last in a `Row`. While the
  panel slides, its content now stays at the outer edge and is cut on the inner
  edge, so the panel slides in from the window edge. Before, the content stayed
  at the panel's left edge, so a right-hand panel was cut on the wrong side and
  looked like a wipe. The side is logical, as `HAlignStart` and `HAlignEnd` are:
  under right-to-left text the end is the left side. The default,
  `PanelSideStart`, keeps the old behavior. The panel does not move itself; its
  parent places it.

- **`OnKeyDown` on `CheckboxCfg`, `SelectCfg` and `InputDateCfg`, and
  `InputDateCfg.OnEnter` (#1490).** Each `OnKeyDown` gets the keys the widget
  does not use itself, as `InputCfg.OnKeyDown` does. A checkbox keeps Space. A
  select keeps Space and Enter, which open its list and pick from it, and the
  first Escape, which closes an open list. A date field keeps Down and the first
  Escape, which open and close its calendar; its `OnKeyDown` runs in its text
  field. Enter in that text field goes to `OnEnter`, after a typed date is
  committed through `OnSelect`. The data grid uses these hooks for Escape and
  Enter in its editors.

- **Weekend colors and a per-day style hook on `DatePicker` and `InputDate`
  (#1497).** Saturdays and Sundays now draw their day numbers in the theme's
  weekend color, taken from the secondary text role, so weekdays and weekends
  read apart at a glance. A selected weekend day keeps the text-on-select color,
  unless DayStyle sets Text for it. The new
  `DayStyle func(time.Time, DatePickerDayState) DatePickerDayStyle` restyles
  single days, such as holidays or a booked range. It gets the state the picker
  computed (`Today`, `Selected`, `Weekend`, `Disabled`) and returns `Fill`,
  `Text` and `Border` colors. An unset color keeps the default, so a style that
  sets only `Fill` changes nothing else. A disabled day's text still dims, and
  the focus ring still wins over `Border`.

- **Date bounds and a disabled-day predicate on `DatePicker` and `InputDate`
  (#1497).** `MinDate` and `MaxDate` limit the days that can be picked. Both are
  inclusive, compare the calendar day only, and a zero value leaves that side
  open, so `MinDate: time.Now()` disables every past day. The prev and next
  arrows disable at a bound, and the month/year roller and the arrow keys stop
  there. A picker that would open outside the bounds opens on the nearest
  allowed month. `DateDisabled func(time.Time) bool` disables each day for which
  it returns true, for holidays or booked days. A day is disabled when any rule
  disables it: the `Allowed*` lists, the bounds or the predicate. An
  adjacent-month day now obeys these rules too, so a click there can no longer
  pick a disabled day. `InputDate` refuses typed text that names a disabled day,
  as it refuses a malformed date. This includes days the `Allowed*` lists
  exclude, which typed text could reach before.

- **`ExpandPanelCfg.PaddingHeader` and `PaddingContent` (#1494).** The header
  row and the body now have their own insets, apart from `Padding`, which is the
  outer frame. `PaddingHeader` gives the header's hover and press tint room
  around the head view and the arrow. `PaddingContent` insets the body, so the
  app does not have to pad the body view itself. Unset fields take the theme
  default. The names match `TabControlCfg`.

- **`TabBar`, a tab strip with no content area (#1472).** The app places the bar
  where it wants it and builds the content for the selected tab. It takes
  `[]TabBarItem` and has the reorder, keyboard and sound behaviour of
  `TabControl`. It takes the same theme colors. The tab strip is one tab stop,
  with focus on by default (`FocusDisabled` turns it off). `Variant` selects the
  look: `TabUnderline` (the default) draws labels on a baseline with an accent
  line under the selected tab, `TabLifted` draws a folder tab that opens into
  the content below, and `TabBoxed` draws the filled boxes of `TabControl`.
  `TabWidth` sets the tab widths: `TabWidthContent` (the default) fits each
  label, `TabWidthEqual` gives every tab the width of the widest one, and
  `TabWidthStretch` shares the strip between the tabs. `Overflow` sets what
  happens when the tabs do not fit: `TabScroll` (the default) scrolls the strip
  and shows a newly selected tab, `TabMenu` moves tabs to a menu and keeps the
  selected one, and `TabShrink` narrows the tabs down to `MinTabWidth`, with an
  ellipsis on a label that no longer fits. With `TabMenu`, Alt+Down opens the
  menu and Escape closes it, and a selected tab that is wider than the strip is
  cut with an ellipsis. `Leading` and `Trailing` put views of the app at the two
  ends of the bar, such as a "new tab" button. They stay in place when the tabs
  scroll or overflow. A focusable side view is a tab stop of its own.

- **`IconCfg` and `Icon`: one icon type for glyphs, custom icon fonts and SVG
  (#1476).** `IconCfg` names a `Glyph` (in the theme icon font, or in `Family`
  for a custom font registered with `RegisterAppFontBytes`), or an inline
  `SvgData`, with an optional `Size` and `Color`. `Icon(IconCfg)` draws one on
  its own. A glyph drawn this way is centred on its own ink, also in a custom
  family, which a hand-built `TextStyle` could not do. Widgets take an `IconCfg`
  in place of their default icon: `ThemePickerCfg.Icon`, `SelectOption.Icon`
  (drawn in Combobox and Select dropdown rows), `TreeCfg.DisclosureOpen` /
  `DisclosureClosed` / `DisclosureHidden`, and `ExpandPanelCfg.DisclosureOpen` /
  `DisclosureClosed`. The zero value keeps the widget's default icon, so
  existing code is unchanged. The new `examples/icons/` shows each one, and the
  showcase adds a theme switcher built from a Combobox and an accordion built
  from ExpandPanels.

- **`ToggleButton` and `ButtonCfg.Icon` (#1483).** `ToggleButton` is a button
  that stays pressed while `Selected` is true, for toolbar toggles such as Bold
  and Italic where each button keeps its own state. The app owns the state, as
  with `Checkbox` and `Switch`. A selected toggle button paints
  `Colors.Selected` (unset takes the theme's `ColorAccentSubtle`) and plays the
  theme's `ToggleOn` / `ToggleOff` cue in place of `Click`. It reports the new
  `AccessRoleToggleButton`, with `AccessStateChecked` while pressed, and each
  backend maps that role to its native toggle button: `role=button` with
  `aria-pressed` on the web, a Button with the Toggle pattern on Windows, a
  checkbox with the toggle subrole on macOS, and `ROLE_TOGGLE_BUTTON` on Linux.
  An off toggle button is therefore not read as a plain button. `ButtonCfg.Icon`
  and `ToggleButtonCfg.Icon` draw an `IconCfg` before the label (and before a
  button's `Content`). By default the icon takes the label's size, and a glyph
  icon also takes the label's color, so it follows a filled variant;
  `IconCfg.Size` and `IconCfg.Color` override those defaults, and an SVG keeps
  its own colors unless `IconCfg.Color` is set. The icon is hidden from
  assistive technology, so it does not join the button's name. With no `Label`
  (and, on a `Button`, no `Content`) the button is icon-only; set `A11YLabel` on
  it. The new `examples/toggle_button/` shows a format toolbar, and the showcase
  adds a Toggle Button page.

- **`ToggleGroup`: one selection state for a set of options (#1483).**
  `ToggleGroupRow` and `ToggleGroupColumn` take a `ToggleGroupCfg` and draw each
  option as the control `Kind` names: `ToggleGroupRadio` (the zero value),
  `ToggleGroupCheckbox`, `ToggleGroupSwitch` or `ToggleGroupButton`. The group
  owns the option IDs (`ScopeIDN(groupID, "opt", i)` from the resolved group
  ID), the a11y group role (`AccessRoleRadioGroup` for radios, `AccessRoleGroup`
  otherwise) and each option's selected state, so a set of switches or a toolbar
  of toggle buttons no longer needs that wiring at every call site. `OnSelect`
  reports the clicked value. With `Multiple` the group reads `Values`, and the
  app adds or removes the clicked value; a radio group stays single-select.
  `ToggleOption` adds an `Icon` (Button kind), an `A11YCfg` and a per-option
  `Disabled`. `Layout` arranges the option views (a grid, a wrapping row) inside
  the group box, which keeps the group's ID scope, title and role.
  `RadioButtonGroupRow` and `RadioButtonGroupColumn` keep their API and output,
  and are now a `ToggleGroup` of kind `ToggleGroupRadio`. The group's container
  now carries its `ID`, so `FindByID` and `ResolveID` find a radio group, which
  they did not before. The new `examples/toggle_group/` shows an alignment
  toolbar, a switch group and a checkbox group, and the showcase adds a Toggle
  Group page.

- **The showcase catalog footer shows the build version (#1573).** The catalog
  now ends with `Version <gui.Version>` under the locale and theme controls, in
  both the inline panel and the narrow-window drawer, so a WebAssembly tester
  can tell whether the deployed build is recent. The window title already
  carried the version, but a browser tab hides it. A local build reports
  `Version dev`.

- **A data grid column can grow into the width the columns leave free (#1457).**
  Before, a grid wider than its columns showed empty space after the last one,
  with the vertical scrollbar and the end of the toolbar far from the table. Now
  a column with `GridColumnCfg.Flex` above 0 takes a share of that width, in
  proportion to its `Flex`. `Width` is the narrowest it gets, so the grid still
  scrolls sideways when the widths do not fit, and a flex column has no upper
  limit unless `MaxWidth` sets one (a double-click auto-fit still stops at 600,
  as for other columns). When the user resizes a flex column by hand, it keeps
  that width and stops growing. A grid with no flex column is unchanged. A grid
  sized to its content (`Fit` width), or inside a container that is, shares the
  width its toolbar, a pager, `MinWidth` or a wider neighbour give it past its
  columns; the shares do not make it any wider, so the grid shrinks again when
  that width goes.
- **`ContainerCfg.FitWidth` sets the width a container counts as when its parent
  measures it (#1457).** When above 0, the parent measures the container at that
  width instead of the width of its content, so a parent of `Fit` width sizes to
  it. The container itself still takes the width its `Sizing` gives it and
  shares a row with its `Fill` siblings as before. It is meant for a container
  that scrolls or clips its content. The data grid sets it on its body and
  frozen bands, so the width its flex columns grow to does not widen a `Fit`
  parent.
- **`DataGridCfg.SizeBorderFilter` sets the border of the filter row's inputs
  (#1451).** It defaults to `DataGridStyle.SizeBorderFilter`, which `ThemeMaker`
  sets to the theme's border width. `gui.NoBorder` shows the inputs as plain
  cells, as before.
- **`DataGridCfg.ColumnChooserMaxHeight` caps the column chooser popup
  (#1451).** The popup grows to this height and scrolls past it, so a grid with
  many columns keeps it on screen. 0 takes 320 px.
- **`ListHeights.Overlap` for lists whose rows share a line (#1450).** A widget
  whose rows overlap, so that the line between two rows is one line thick, sets
  `Overlap` to that width when it calls `RegisterListHeights`. The index scroll
  APIs then count the part of a row that reaches over the next one, so a row
  scrolled to the bottom of the view shows its bottom line. The data grid sets
  it; a list that leaves it 0 scrolls as before.
- **`MenuPatch` restyles every menu from the theme (#1445).** Before, the
  built-in Input Cut/Copy/Paste menu could not be restyled at all, and every
  other menu needed style fields at each call site. Now
  `theme.With(gui.MenuPatch{...})` sets pane padding, item padding, border
  width, pane radius, item radius and item spacing for the menubar dropdowns,
  `ContextMenu`, the Input menu and the overflow panel. A `MenubarCfg` or
  `ContextMenuCfg` field still wins for one instance. Colors stay with
  `WithColors`.
- **`Theme` has resolved fields for focus border, separator and status colors
  (#1432).** The new fields are `ColorBorderFocus`, `ColorSeparator`,
  `ColorSuccess`, `ColorWarning` and `ColorError`. Before, an app had to read
  them from `Theme.Cfg`, where a slot that the theme does not state is unset,
  and write its own fallback. Now each field holds the theme-wide color that
  `ThemeMaker` gives the widgets, and `WithColors` updates it. A theme that
  states no separator and no border now has a transparent separator color
  instead of an unset one.

- **A group-box title can sit in any corner (#1409).** Before,
  `ContainerCfg.Title` was always on the top border at the leading edge. The new
  field `ContainerCfg.TitleCorner` takes `TitleTopStart` (the default),
  `TitleTopEnd`, `TitleBottomStart` or `TitleBottomEnd`. Start and end swap
  sides in a right-to-left box. For a bottom corner the box reserves the room at
  its bottom, and a horizontal scrollbar stays above the label.

- **The index scroll APIs work on a data grid (#1404).** Before, a call such as
  `ScrollToIndex` on the scroll body of a grid did nothing.
  `datagrid.ScrollRowIntoView` and `datagrid.ScrollToRowAt` take a data row
  index, and return `false` for a row on another page or a frozen row.
  `datagrid.ScrollID` gives the ID of the scroll body for the `Window` APIs,
  which count display rows. A widget outside `gui` can register its own rows
  with `gui.RegisterListHeights` and `gui.ListHeights`.

- **The solitaire example shows when a game is lost.** A solver searches each
  new position in the background. When it proves that the game can no longer be
  won, a "YOU LOSE" overlay covers the board, even if moves remain. It never
  reports a loss for a search that it did not finish.

### Changed

- **BREAKING: `ibus.Client.ProcessKey` and `ProcessKeyRelease` take the event
  time (#1646).** Pass the key event's time in milliseconds as the new last
  argument. fcitx 4 tells a Shift tap from a hold by it. Only code that imports
  `gui/backend/ibus` directly must change.
- **BREAKING: `DecorationHiddenTitlebar` no longer degrades to the standard
  frame on Windows, X11 and Wayland (#1580).** The value was macOS-only;
  elsewhere it fell back to `DecorationDefault`, and code could set it
  unconditionally. Now every desktop backend takes the title bar away, and with
  it the window controls the OS drew. An app that sets it must draw
  `gui.WindowControls` in its own header and wire `Window.StartWindowDrag` into
  that header — on Windows the caption that moved the window is gone, and on X11
  and Wayland the whole frame is. Apps that never set the value, or that run it
  on macOS, see no change.

- **`SidePanel` keeps its content at the open width while it slides.** The
  content used to sit in a box that grew from 0, so Fill-width children and
  wrapped text were laid out again on every frame of the slide. The content is
  now laid out once, at the open width, inside a clipped box, and the animated
  panel only reveals it. Nothing reflows during the slide. At rest the layout is
  the same as before, and `Side` still decides which edge the content stays at.
  A neighbour in the `Row` still moves as the panel grows. The panel's shape now
  has one child that holds the content, so code that walks a panel's layout by
  index sees that extra level. The width is always `Width`; a Fit or Fill width
  is not supported, and the docs now say so. A floating child anchors to the
  open-width box, so it is placed as if the panel were open.
- **BREAKING: without a total, a data grid's ▶ follows the source's `HasMore`
  alone (#1617).** By position, a source that sent no total (`RowCount: -1`)
  kept ▶ on after every full page, even when it said `HasMore: false`. On a full
  last page, ▶ then loaded an empty page, `Rows 0/?`. Only the source knows
  whether rows follow, so the grid no longer guesses: ▶ is on while `HasMore` is
  true, from the first page on. A source that sends no total and never sets
  `HasMore` now stops at the first page. Set `HasMore` to true whenever a next
  page exists, as the Data Source guide already asked, or return the total.
  Paging by cursor is unchanged: ▶ follows `NextCursor`.
- **A data grid with a `DataSource` ignores `DataGridCfg.RowCount` (#1617).**
  The field said it gave the total for a source that sends none, but the page
  bar never used it; only the search band's match count and the screen-reader
  text did. The total now comes from the source alone, so two places can no
  longer disagree. `RowCount` stays for a grid with `Rows` that holds only part
  of them. To show a total the source does not send, return it in
  `GridDataResult.RowCount`.
- **BREAKING: `OnHover` and `OnMouseLeave` coordinates are shape-local
  (#1602).** `Event.MouseX` and `MouseY` were window coordinates in these two
  callbacks, and shape-local in the other shape-dispatched pointer callbacks.
  They now match `OnClick`. `MouseLock` callbacks still get window coordinates.
  Delete any `- ctx.Layout.Shape.X` and `- ctx.Layout.Shape.Y` in a hover or
  leave handler, or the point lands off by the shape origin. A handler that
  needs the window point must not add `Shape.X/Y` back: under a transformed
  parent that gives the wrong point. Call `Window.LocalToWindow(id, x, y)`. It
  maps through the transforms of the last laid-out frame, and returns
  `ok == false` when no widget has that effective ID, when `x` or `y` is not
  finite, or when the point has no place on screen.
- **`InputCfg` size and theme-default fields are documented (#1534).** Doc
  comments and guide rows say that `Padding`, `Radius` and `SizeBorder` take the
  theme when unset, that an unset `MinWidth` with no `Width` takes
  `Theme.SizeFieldMinWidth`, and what `NoMinWidthFloor` does. `TableCfg`
  `TextStyleHead` has its own comment. No behaviour change.
- **`RTFCfg`, `SvgCfg.OnClick` and `ThinkingOrbLabelCfg` fields are documented
  (#1534).** Doc comments say what `BaseTextStyle`, `Mode`, `Focusable`, `Clip`
  and `FocusSkip` do on `RTF`, and how `ThinkingOrbLabel` takes its label,
  design, speed and pause. The RTF guide said `Invisible` keeps the view in the
  layout; it takes no space. No behaviour change.
- **`DockPanelCfg`, `NativeSaveDialogCfg` and `WindowCfg` fields are documented
  (#1534).** Doc comments say that the app owns the dock `Root` and the dock
  never selects or closes a tab itself, that `OnLayoutChange` also runs for a
  split-bar drag, that a close button needs `Closable` and `OnPanelClose`, and
  how `DefaultExtension`, `ConfirmOverwrite`, `State`, `OnInit` and `OnEvent`
  behave. The Dock Panel guide listed `*Window` callback signatures; they take
  `EventCtx`. No behaviour change.
- **`ScrollbarCfg`, `ThemePickerCfg` and `ColorPickerCfg` fields are documented
  (#1534).** Doc comments and guide rows say what each field does. They record
  that `ScrollbarCfg.Radius` is not drawn (use `RadiusThumb`), that the
  container sets `Orientation`, how each `Overflow` mode behaves, that
  `ThemePicker.OnSelect` runs after the theme is set, and that `ColorPicker`
  reads `ShowHSL` (`ShowHSV` is the deprecated alias). The Color Picker guide no
  longer calls the picker HSV. No behaviour change.
- **The `SegmentedControlCfg` doc comments and guide are complete (#1534).** The
  comments say that the control keeps no selection (`OnSelect` reports the
  picked value, the app sets `Value`), that a `Value` no segment holds marks
  none, and that `Disabled` covers the whole control. The guide gains a short
  selection note. No behaviour change.
- **The `SeparatorCfg` doc comments are complete (#1534).** Each field now says
  what it does and what its zero value takes. No behaviour change.
- **The `PulsarCfg` doc comments and guide are complete (#1534).** The comments
  say that the two texts swap at once on the input cursor's blink clock, that
  every pulsar in a window blinks together, and what an unset `Text1`, `Text2`,
  `Width`, `Color` and `Size` take. The wiki said that Pulsar fades between two
  glyphs; it does not. No behaviour change.
- **The `BadgeCfg` doc comments and guide are complete (#1534).** The comments
  say that `Max` only caps a label made of digits, that `Color` applies to
  `BadgeDefault` only (the other variants use their theme color), and that an
  unset label color is picked to read on the fill. The guide listed a `Radius`
  field that `BadgeCfg` does not have; it is removed. No behaviour change.
- **The `ToggleGroupCfg` and `ToggleOption` doc comments and guide are complete
  (#1534).** The comments say that option values must be unique in the group,
  what an unset `Padding` and `SizeBorder` take, and what `Disabled` covers. The
  guide gains the `Sizing`, `MinWidth` and `MinHeight` rows. No behaviour
  change.
- **The `RadioCfg` doc comments and guide are complete (#1534).** The
  `ColorUnselect` comment said it paints the ring while off; it is the fill of
  the circle while off. The comments also say that the radio does not select
  itself (`OnClick` runs on a click and Space, the app changes `Selected`), that
  hover, press and focus show on the border of the circle, and what an unset
  `Size`, `SizeBorder` and `Padding` take. The guide gains the `FocusDisabled`,
  `Sound` and `SoundDisabled` rows. No behaviour change.
- **The `SidePanelCfg` doc comments and guide are complete (#1534).** The
  comments and the guide said that a zero `TweenDuration` selects the spring. It
  does not, unless `TweenEasing` is set too: a zero `TweenDuration` with no
  `TweenEasing` takes a 300 ms tween. The guide's Spring example now sets
  `TweenEasing`. The comments also give what an unset `Width`, `Sizing`, `Color`
  and `Padding` take, and that `Open` sets the first-frame state. No behaviour
  change.
- **The `ImageCfg` doc comments and guide are complete (#1534).** The comments
  say that `Width` and `Height` of 0 or less are 100, that `OnHover` reports
  window coordinates, that the image takes no focus, and what `Opacity` and
  `Invisible` do. The guide gains the `Surface`, `Filter`, `Opacity`, `Sound`
  and `SoundDisabled` rows. No behaviour change.
- **The `TextCfg` doc comments and guide are complete (#1534).** The comments
  say what an unset `TextStyle`, `Sizing` and `Opacity` take, that `Focusable`
  and the animations need an `ID`, and what `Clip`, `FocusSkip`, `Disabled` and
  `IsPassword` do. The guide typed `Opacity` as `float32` (it is
  `Opt[float32]`), described `Invisible` as keeping its space, and lacked the
  `Transition` row. No behaviour change.
- **The `SvgSpinnerCfg` doc comments and guide are complete (#1534).** The
  comments say that `MinWidth`, `MaxWidth`, `MinHeight` and `MaxHeight` are not
  read (the spinner does not pass them to `Svg`; use `Width`, `Height` and
  `Sizing`), that an out-of-range `Kind` is the first, and what an unset `Color`
  and size take. The guide marks the four fields as not read, and gives
  `OnClick` its real type. No behaviour change.
- **The `VirtualListCfg` doc comments and guide are complete (#1534).** The
  comments say what an unset `Padding`, `Radius` and `SizeBorder` take (the
  Listbox theme defaults), that `MaxWidth` also sets the list's width, and what
  `Disabled` and `Invisible` do. No behaviour change.
- **The `SwitchCfg` doc comments and guide are complete (#1534).** The
  `ColorUnselect` comment said it paints the track while off; it is the thumb
  color while off, like `ColorSelect` while on. The comments also say that the
  switch does not flip itself (`OnClick` runs on a click and Space, the app
  changes `Selected`) and that without `OnClick` it ignores input. The guide no
  longer says the thumb is animated, and gains the `FocusDisabled`, `Sound` and
  `SoundDisabled` rows. No behaviour change.
- **The `RadioButtonGroupCfg` and `RadioOption` doc comments and guide are
  complete (#1534).** The comments say that the group keeps no selection
  (`OnSelect` reports the clicked value, also when it is already selected, and
  the app sets `Value`), that `Items` wins over `Options`, and what the layout
  and border fields do. The guide's Items example gave `OnSelect` the signature
  `func(string, *Window)`; it is `func(string, EventCtx)`. The guide gains the
  `Disabled`, `FocusDisabled` and sound rows. No behaviour change.
- **The `OverflowPanelCfg` and `OverflowItem` doc comments and guide are
  complete (#1534).** The comments say that items hide from the end, that a
  hidden item's dropdown row shows `Text` or else `ID`, that `Action` only runs
  from the dropdown, and what the unset trigger, spacing and float anchor are.
  The guide typed `Spacing` as `float32`; it is `Spacing`. No behaviour change.
- **The `ComboboxCfg` doc comments and guide are complete (#1534).** The
  comments say that the combobox keeps no value (`OnSelect` reports it, the app
  sets `Value`), that without `OnSelect` Enter does nothing and a click only
  closes the list, and what `Placeholder` and the width bounds do. The guide
  gains a Selection and Keys section and the `Label`, `FocusDisabled`, `Sound`,
  `SoundDisabled` and `ColorHighlightSubtle` rows. `ComboboxCfg` moves to
  `view_combobox_cfg.go` to keep `view_combobox.go` under the 800-line gate. No
  behaviour change.
- **The `TooltipCfg` and `WithTooltipCfg` doc comments and guide are complete
  (#1534).** The comments say that the card hangs below the widget by default
  (`Anchor` bottom centre, `TieOff` top centre; the wiki said above), that `ID`
  defaults to `Text`, and that `Tooltip` alone only builds the card, so
  `TooltipCfg.Delay` and `TextStyle` are not read there. The guide gains the
  `TieOff` rows and the default offsets. No behaviour change.
- **The `SkeletonCfg` doc comments and guide are complete (#1534).** The
  comments say what an unset color, radius and size take, that an empty skeleton
  needs a size or a Fill sizing, and that `Disabled` does not stop the shimmer.
  The guide's `Disabled` row said it disables the shimmer, and its `Invisible`
  row said the skeleton keeps its space; neither is so. No behaviour change.
- **The `MarkdownCfg` doc comments and guide are complete (#1534).** The
  comments say that math and mermaid need `SetMarkdownExternalAPIsEnabled(true)`
  as well as an unset `DisableExternalAPIs`, that `Focusable` focuses on click
  and stays out of the Tab order, and that `MinWidth`, `Clip`, `FocusSkip` and
  `Disabled` go to each text block, not to the document. The guide gains
  Selection and Focus and Math and Mermaid sections and the fetcher and
  `RenderBlock` rows. Its `SizeBorder` and `Radius` rows had the type `float32`;
  they are `Border` and `Radius`. Its `Invisible` row said the document keeps
  its space; it takes none. No behaviour change.
- **The `ExpandPanelCfg` doc comments and guide are complete (#1534).** The
  comments say that the panel does not flip itself (`OnToggle` runs on a header
  click, Space or Enter, and the app changes `Open`), that without `OnToggle`
  the header does nothing, and that `Sizing` defaults to `FillFit`. The guide
  listed Space only as a toggle key; Enter works too. It gains the
  `FocusDisabled`, `Sound`, `SoundDisabled` and `Disclosure*` rows. No behaviour
  change.
- **The `CommandPaletteCfg` doc comments and guide are complete (#1534).** The
  comments say when `OnAction` and `OnDismiss` run (choice, then close, then
  `OnDismiss`; Escape and the backdrop run `OnDismiss` only; the app's
  `CommandPaletteDismiss` runs neither), that a disabled item cannot be chosen,
  and what `Width` and `MaxHeight` default to. The guide gains a Choosing and
  Closing section and no longer says the widget binds Ctrl+K. No behaviour
  change.
- **The `ThinkingOrbCfg` doc comments and guide are complete (#1534).** The
  comments give the defaults (`Design` Working, `Speed` 1 for 0, negative or
  NaN, `Sizing` FixedFixed, no `Padding`), say that `Width` and `Height` replace
  the side length and do not scale the drawing, and that `OnClick` does not give
  the orb focus. The guide gains the `Padding` and `OnClick` rows. No behaviour
  change.
- **The `DatePickerRollerCfg` doc comments and guide are complete (#1534).** The
  comments say that the roller keeps no date (`OnChange` reports it, the app
  sets `SelectedDate`), that the `OnChange` context has no Layout and a nil
  Event, that an even `VisibleItems` is raised by one, and that the keys need
  `Focusable`. The guide gave `OnChange` the signature
  `func(time.Time, *Window)`; it is `func(time.Time, EventCtx)`. Its Keyboard
  section listed Up and Down as month and Alt as day, and an Escape key; Up and
  Down change the day, Alt changes the month, and the roller has no Escape
  handling. No behaviour change.
- **The `ContextMenuCfg` doc comments and guide are complete (#1534).** The
  comments say that `OnAnyClick` runs first and a consumed event keeps the menu
  from opening, that `Padding`, `Width` and `Height` shape the wrapper and not
  the menu, that `Action` runs after the item's own, and that item IDs must be
  unique. The guide gains an Opening and Closing section and the
  `ColorTextOnSelect` row. No behaviour change.
- **The `CheckboxCfg` doc comments and guide are complete (#1534).** The
  comments say that the checkbox does not flip itself (`OnClick` runs on a left
  click and on Space, the app changes `Selected`), that without `OnClick` it
  shows no hover and ignores input, that `ColorSelect` is the box fill while
  selected, and that an empty `TextUnselect` draws nothing. The guide gains the
  `Size`, `FocusDisabled`, `Sound` and `SoundDisabled` rows and fixes the
  `Invisible` row. No behaviour change.
- **The `SliderCfg` doc comments and guide are complete (#1534).** The comments
  say that the slider keeps no value (`OnChange` reports it, the app sets
  `Value`), that `Min` and `Max` at 0 mean 0 to 100, that `Step` moves the value
  for keys and the wheel only (a drag is not snapped), and what `RoundValue`
  rounds. The guide gains a Value, Range and Keys section, a Custom Look
  section, and the `Look`, `Label`, `FocusDisabled` and `SoundDisabled` rows.
  Its `Invisible` row said "hide without removing from layout"; the slider takes
  no space. No behaviour change.
- **The `ProgressBarCfg` doc comments and guide are complete (#1534).** The
  comments say that `Text` is not drawn (it is the accessible label), that
  `TextShow` adds a readout after the bar and not an overlay, that `Percent` is
  clamped and not animated, that `Indefinite` ignores `Percent` and `TextShow`,
  and that a progress bar takes no input. The guide said `Text` was "custom
  overlay text", typed `Radius` as `float32`, and said `Invisible` keeps its
  layout space; all three are fixed. No behaviour change.
- **The `SelectCfg` doc comments and guide are complete (#1534).** The comments
  say that the select keeps no selection (`OnSelect` reports the new values, the
  app passes them back as `Selected`), that a single select closes the list and
  a multi-select keeps it open, that `ColorSelect` fills the highlighted row,
  and that the `NoWrap` comment's "chips" were never drawn: a multi-select shows
  its labels joined with commas. The guide gains a Selection section, the
  `ColorSelectSubtle`, `NoMinWidthFloor`, `FocusDisabled`, `Label`, `Sound` and
  `SoundDisabled` rows, and a fixed `Invisible` row. No behaviour change.
- **The `MathSpinnerCfg` doc comments and guide are complete (#1534).** The
  comments say that `Speed` sets the orbit time to 5/`Speed` seconds, that
  `Speed` and `Rotate` are read when the spinner first shows (use another ID to
  change them), that `Size` is the square side that `Width` and `Height`
  override, and that `Sizing` is `FixedFixed` unless set. The guide gains a note
  on the read-once fields. No behaviour change.
- **The `BreadcrumbCfg` and `BreadcrumbItemCfg` doc comments and guide are
  complete (#1534).** The comments say that `Selected` holds the crumb ID and
  the control keeps no state, that an unknown or disabled `Selected` selects the
  last enabled crumb, that `OnSelect` runs for keys as well as clicks, and that
  the keys need `Focusable` and an `ID`. The wiki said the last crumb is
  "rendered non-clickably"; every enabled crumb takes clicks. The guide gains a
  Selection section and fixes the `Invisible` row. No behaviour change.
- **The `RectangleCfg` doc comments and guide are complete (#1534).** The
  comments say what the names don't: `Width` and `Height` also set the minimum
  size, and `MinWidth`, `MinHeight` and `MaxHeight` are not read. The guide
  listed those three as working properties; they now say so. The guide's
  `Invisible` row said "hide without removing from layout"; the rectangle takes
  no space. No behaviour change.
- **The `ListboxCfg` doc comments and guide are complete (#1534).** The comments
  say that the list keeps no selection (`OnSelect` reports the new ID list, the
  app passes it back as `SelectedIDs`), that without `OnSelect` rows ignore
  clicks and keys, that `ListboxOption.Value` is not read, and that a subheading
  cannot be selected. The guide gains a Selection and Keys section and fixes the
  `Invisible` row. No behaviour change.
- **The `DialogCfg` doc comments and guide are complete (#1534).** The comments
  say which button runs which callback, that the dialog closes before the
  callback runs, that Escape calls `OnCancelNo` for every dialog type (a message
  dialog included), that a prompt's OK is disabled while the text is empty, and
  that Ctrl+C copies `Body` for every type. The guide drops a `RadiusBorder` row
  (the field does not exist), types `MinWidth` and `MaxWidth` as `Opt[float32]`,
  and gains a Behaviour section and the `DefaultButton`, `Sound` and
  `SoundDisabled` rows. No behaviour change.
- **The `DatePickerCfg` doc comments and guide are complete (#1534).** The
  comments say that the picker keeps no selection (`OnSelect` reports it, the
  app passes it back as `Dates`), that the reported slice can share memory with
  `Dates`, that the `Allowed*` lists each limit the days when not empty, and
  that the calendar first shows the month of `Dates[0]`. The guide's Keyboard
  section said Left and Right change the month; they move the focused day (the
  header arrows change the month). It gains a Selection section and fixes the
  `Invisible` row. No behaviour change.
- **The `TableCfg`, `TableRowCfg` and `TableCellCfg` doc comments and guide are
  complete (#1534).** The comments say what the names don't: `Selected` is
  app-owned and holds indices of `Data`, the header row included; `OnSelect`
  reports a new map, and a click on a selected row clears it; `SizeBorder` has
  no theme default, so `BorderStyle` draws nothing until it is above 0; column
  widths come from `Value` and `RichText`, not `Content`. The guide gains
  Selection and Cells sections. No behaviour change.
- **The `TabControlCfg` and `TabItemCfg` doc comments are complete (#1534).**
  `TabControl` is deprecated, so it gets comments and a wiki note, not a guide.
  The comments say that `Selected` holds the tab ID and the control keeps no
  state, that an unknown or disabled `Selected` shows the first enabled tab,
  that `OnSelect` runs for arrow keys and Home/End as well as clicks, and that
  the keys need `Focusable` and an `ID`. No behaviour change.
- **The `TreeCfg` and `TreeNodeCfg` doc comments and guide are complete
  (#1534).** The comments say what the names don't: `OnSelect` runs on a click
  and on Enter or Space, not on arrow keys, and a click on a parent also toggles
  it; the tree keeps no selected node, and every node starts closed;
  `OnLazyLoad` fires when a `Lazy` node with no `Nodes` opens; `OnReorder` gives
  the moved ID and the ID it goes before, among siblings only; a `Height` or
  `MaxHeight` turns on virtualization. The guide gains a Behaviour section and
  fixes the `Invisible` row, which said "hide without removing from layout". No
  behaviour change.
- **The `MenubarCfg` and `MenuItemCfg` doc comments and guide are complete
  (#1534).** The comments say what the names don't: `Action` on the item runs
  before `Action` on the bar and both run for an item that opens a submenu; item
  IDs must be unique across the tree or `Menubar` panics; `Radius` is not read
  (use `RadiusBorder` and `RadiusSubmenu`); an item has no `Disabled` field and
  a `CommandID` item is disabled by `CanExecute`. The guide described a
  `gui.Menu` factory that does not exist; that section now points to
  `ContextMenu`. It gains a Behaviour section and the `Action`,
  `ColorTextOnSelect`, `Sound` and `SoundDisabled` rows. No behaviour change.
- **The `SplitterCfg` doc comments and guide are complete (#1534).** The
  comments say what the names don't: `Ratio` is the first pane's share of the
  space beside the handle; `SplitterHorizontal` puts the panes side by side;
  `OnChange` runs on each pointer move of a drag and the splitter keeps no
  state, so the app must pass `Ratio` and `Collapsed` back; `DragStep` is a
  ratio fraction. `SplitterPaneCfg.CollapsedSize` zero collapses a pane fully:
  the comment said it "takes a small default", which it never did. The guide
  lists the real color fields (`ColorsHandle`, `ColorsButton`) in place of five
  that do not exist, and gains a Behaviour section and the `Focusable`, `Sound`
  and `SoundDisabled` rows. Its `Invisible` row said "hide without removing from
  layout"; the splitter takes no space. No behaviour change.
- **The `NumericInputCfg` doc comments and guide are complete (#1534).** The
  comments say what the names don't: the field is controlled by `Text`, not
  `Value`; `OnValueCommit` runs on Enter, focus loss and every step, with the
  value clamped to `Min`/`Max` and rounded to `Decimals`; a step starts from
  `Value`, a commit falls back to it; `Decimals` 0 refuses the decimal
  separator; in `NumericPercent` the value is a fraction (0.25 shows as `25%`);
  `StepCfg.Step` is in shown units and zero is 1. The guide gains Percent Mode
  and Commit and Stepping sections and the missing rows (`Label`, `ReadOnly`,
  `FocusDisabled`, `SoundDisabled`, `CurrencyCfg`, `PercentCfg`), and its
  `Invisible` row no longer says the field keeps its place. No behaviour change.

- **The `ButtonCfg` doc comments and guide are complete (#1534).** The comments
  now say what the names don't: `OnHover` runs only on an enabled button with
  `OnClick` (or `Loading`) and has no leave side, `BlurRadius` is a backdrop
  blur and not the shadow's blur (the old comment said "0 = no shadow"),
  `Invisible` takes no space, and `HAlign`/`VAlign` are `Opt` because unset
  centers. The old `OnHover` comment named a `HoverEntered` event field that
  does not exist. The guide gains the `Variant`, float, `FocusDisabled`, `Sound`
  and `SoundDisabled` rows and an `AmendLayout` event row, and its `Invisible`
  row no longer says the button keeps its place. No behaviour change.

- **`OnHover` docs say when it runs and in which coordinates (#1534).** The
  `ContainerCfg`, `DrawCanvasCfg` and guide text said `OnHover` runs once when
  the pointer enters and gets shape-local coordinates. It runs in each layout
  pass while the pointer is over the shape, so a move inside the shape runs it
  again, and its `MouseX`/`MouseY` are window coordinates. `OnClick` stays
  shape-local. No behaviour change.

- **The `InputDateCfg` doc comments and guide are complete (#1534).** The
  comments say what the names don't: `Dates` wins over `Date` and the field is
  controlled (`OnSelect` reports, the app passes back, a clear clears), the
  `Allowed*` lists restrict only when non-empty and must all match, and
  `SelectMultiple` shows a count instead of date text. The guide gains the
  missing rows (`Label`, `Dates`, `ReadOnly`, `FocusDisabled`,
  `NoMinWidthFloor`, `ColorTextOnSelect`) and guards its example against an
  empty selection. No behaviour change.

- **The `ContainerCfg` layout fields are documented (#1534).** The effect
  pointers (`Shadow`, `Gradient`, `BorderGradient`, `Shader`, `ColorFilter`) and
  the flags whose zero is not the whole story now carry comments: `Wrap` wins
  over `Overflow` (#380), `Clip` clips to the rounded bounds where
  `ClipContents` clips inside the border, `OverDraw` paints past its own bounds
  under its parent's clip, `Hero` marks a layout-transition element, and
  `Focusable` still needs an ID. The event callbacks and the float fields are
  commented too: `OnClick` is press-only and left-only where `OnAnyClick` takes
  every button, and `FloatAnchor`/`FloatTieOff` name the two points a float ties
  between. The wiki's events table said `OnClick` fires on release; it fires on
  press, and the table says so now. No behaviour change.

- **The `ThemeCfg` color fields are documented (#1534).** The surface and state
  colors gained comments where the name stops: `ColorInterior` is the inset
  fill, `ColorActive` the pressed fill at the end of the interior-to-active
  progression, `ColorBorderFocus` and `ColorSeparator` resolve from
  `ColorSelect` and `ColorBorder` when unset (#1432), and the status colors are
  fills — status text takes the derived text roles. `Name` says it is
  display-only. The sizing ladders are commented too: padding, radius, spacing
  and control sizes take the preset's seeded values, size rungs derive from
  `TextStyleDef.Size`, and `TitlebarDark` asks the platform for a dark titlebar.
  `docs/theme-tokens.md` and the wiki now state the fallbacks, which they
  contradicted. No behaviour change.

- **The `DataGridCfg` doc comments are complete (#1534).** 66 of 81 fields had
  none. The comments now say what was unstated: `Selection`, `Query`,
  `PageIndex`, `ColumnOrder` and the hidden/expanded ID sets are controlled
  state the app passes back from the change callbacks; `DataSource` takes
  precedence over `RowsData` and `Rows`; `PageLimit` sizes source fetches while
  `PageSize` pages a `Rows` grid; `OnRowsChange` fires only after a toolbar save
  commits, `OnCRUDError` when it fails, and `OnCopyRows` returning false copies
  tab-separated values. The remaining `GridColumnCfg` fields are commented too
  (capability bools opt-in, widths default 120 within 60–600), the guide lists
  the fields it missed and drops a `Scrollable` row for a field the grid does
  not have, and its `OnRowActivate` row now says Enter, the only activation the
  grid raises. No behaviour change.

- **The DrawCanvas guide and `DrawCanvasCfg` doc comments are complete
  (#1534).** The guide's property and events tables listed 10 of 27 fields and
  none of the move, up, leave, gesture or file-drop callbacks; both tables now
  name every field. The caching section says what was unstated: `VersionFn` and
  `AlwaysRedraw` cover render-only refreshes that a generation-time `Version`
  bump cannot reach, an empty `ID` skips the cache, and a panic in `OnDraw`
  drops the canvas until the version moves. The comments on `OnDraw`, `Version`,
  `Focusable`, `Clip` and the event callbacks match. The usage example used a
  raw `Padding` literal through `gui.Some`, which reads as unset; it uses
  `gui.PadAll` now. No behaviour change.
- **Paging a data grid with a `DataSource` (#1603).** `OnPageChange` is now
  called for such a grid too; before, it was called only with `Rows`.
  `PageIndex` works without `PageSize`: it counts in pages of `PageLimit`, where
  before the grid ignored it. A search, a filter, a sort or another
  `PaginationKind` takes a grid that pages by cursor to its first page, as by
  position; before, it went back to the app's `Cursor`.
- **The data grid's Jump field goes to a row on Enter (#1608).** Before, it
  jumped while the user typed: typing `120` selected row 1, then row 12, then
  row 120, and called `OnSelectionChange` each time. A grid with a `DataSource`
  could also ask for a page per digit. With the CRUD toolbar, a user who stopped
  at `12` and pressed Delete deleted row 12. Now typing only fills the field,
  and Enter goes to the row and selects it, in both kinds of grid. An app has
  nothing to change; its users press Enter.

- **A data grid notices another `DataSource` (#1604).** Before, a grid that got
  a new source under the same `ID` kept the rows, the page and the total of the
  old one, asked the new source from its next page on, and kept the old source's
  answer to `Capabilities`. The guide said to change the grid's `ID` as well,
  which also reset the column widths and the scroll position. Now the grid
  starts over with the new source: it asks what the source can do, loads its
  first page, and drops the old rows at once, so they never stay beside an error
  of the new source. Changes the user has not saved go too, as a Save would send
  them to the new source, and the grid clears the selection through
  `OnSelectionChange`. A save still running ends in the old source. The grid
  compares the new source with the old one, and Go cannot compare a struct that
  holds a function or a map: such a source counts as unchanged, as before. Keep
  a source as a pointer.

- **BREAKING: a data source must say how it pages (#1604).** A source whose
  `Capabilities` set neither `SupportsOffsetPagination` nor
  `SupportsCursorPagination` still got requests by position, while the page bar
  counted as if it paged by cursor: `Rows: 120` instead of `Rows 1-50/120`. The
  guide only said to set one of them. Now such a source gets no request, the
  grid shows `Error`, and `GetSourceStats(...).LoadError()` names the two
  fields. To migrate, set `SupportsOffsetPagination`, which is what the grid
  asked of your source before; in an `InMemoryDataSource` of your own, set
  `SupportsOffset`. A source without pages can return all rows for each request:
  the guide has a new section, "A source that does not page".

- **BREAKING: `SupportsNumberedPages` and `SupportsBatchDelete` are removed
  (#1604).** The grid never read these two fields of `GridDataCapabilities`.
  Numbered pages is what `SupportsOffsetPagination` already says, and since
  #1578 every Save is one batch. To migrate, delete the two lines from your
  `Capabilities`.

- **BREAKING: `GridOrmDataSource` has one function per way to page (#1578).**
  The app now says how its query finds a page: by position with
  `FetchByPosition`, by cursor with `FetchByCursor`, or both. Before, `FetchFn`
  received an offset and a cursor together, and the source took a cursor of
  digits for an offset. With a row ID such as `640` as the cursor, the query
  skipped 640 rows and the page was empty. Now each function receives only what
  belongs to its way, and cursors go back to the app as it made them. To
  migrate:
  - Queries with `LIMIT` and `OFFSET`: move `FetchFn` to `FetchByPosition`. It
    receives a `GridOrmPositionSpec` and returns a `GridOrmPositionPage`.
  - Queries with a cursor: move `FetchFn` to `FetchByCursor`. It receives a
    `GridOrmCursorSpec` and returns a `GridOrmCursorPage`. Set `NextCursor` and
    `PrevCursor` yourself: the source no longer makes any.
  - `SupportsOffset` is gone; setting `FetchByPosition` says it.
  - `BuildSQL` takes `spec.Query` and returns only the search, filters and
    sorting. Write `LIMIT ? OFFSET ?` yourself and append the values to
    `Params`, which is now `[]any`.

- **BREAKING: one `MutateData` call per Save (#1578).** When the user pressed
  Save, the grid called the source up to three times: for new rows, for changed
  cells and for deleted rows. If a later call failed, the earlier ones were
  already in the database. The grid now sends everything in one call, so a
  source can save it in one transaction. To migrate a source: read
  `GridMutationRequest.NewRows`, `Edits`, `EditedRows` and `DeletedIDs` in place
  of `Kind`, `Rows` and `RowIDs`, and save all of it or return an error.
  `GridMutationResult` keeps only `Created`. `Updated`, `DeletedIDs` and
  `Errors` are gone: the grid never read them, so a source that reported a
  problem only in `Errors` looked saved. `RowCount` is gone too, as the grid
  loads the page again after a save. In `GridOrmDataSource`, one function `Save`
  with the signature of `MutateData` replaces `CreateFn`, `UpdateFn`, `DeleteFn`
  and `DeleteManyFn`. Set `SupportsCreate`, `SupportsUpdate` and
  `SupportsDelete` to what it can save.

- **Unsaved changes in a data grid stay when the page changes or a save fails
  (#1578).** This is about grids with a `DataSource` and the CRUD toolbar. When
  the user went to another page, searched or sorted with unsaved changes, the
  page bar moved on but the old rows stayed on the screen. The new rows now show
  up, and the grid puts the changes back when their row is on the screen again.
  It finds it by its `ID`. Save sends the changes of all pages. After a failed
  save, the grid threw all changes away. They now stay, so the user can correct
  them and press Save again.

- **A data grid's user can change only what the source can save (#1578).** With
  the CRUD toolbar and a source without `SupportsUpdate`, the cells still opened
  for editing, and the user learned only after Save that nothing was saved. They
  no longer open, except in a new row. The Insert and Delete keys now obey
  `AllowCreate`, `AllowDelete` and the source, as the buttons do. With a source
  that cannot delete, Delete still drops a new row that is not saved yet. A row
  the source gave no `ID` can no longer be edited or deleted: no source could
  know which row was meant. IDs that begin with `__draft_` or `__src_` are the
  grid's own, for new rows and for rows without an ID. The docs now say not to
  use them for your rows.

- **BREAKING: `InMemoryDataSource` reads only its own cursors (#1578).** To open
  a grid at position 50 with the grid's `Cursor`, write `i:50`. `50` worked too,
  and any other text showed the first page. Both are now an error.

- **Data grid pages by cursor show the page number (#1578).** The page bar shows
  `Page 2/3`, or `Page 2` when the total is not known. It tried to read a row
  position from the source's cursor before. A cursor that was a row ID, such as
  `640`, gave `Rows 641-7/7`, and any other cursor gave `Rows 3/7`, which reads
  as row 3 of 7. The grid now counts the pages itself and leaves the cursor
  alone. When it is not sure of the page, for example after rows were deleted,
  it shows only the total (`Rows: 7`) until the user is back on the first page.
  `InMemoryDataSource` shows the page number too when it pages by cursor. Pages
  by position keep `Rows 4-6/7`. ||||||| parent of 41bff198 (docs(drawcanvas):
  complete DrawCanvasCfg comments and guide (#1534))

- **The slider thumb stays inside the control (#1593).** At `Min` and `Max`, the
  center of the thumb was on the end of the track. Half of the thumb and of its
  focus ring was outside the slider, and a parent that clips cut it. The center
  now travels the track less half a thumb at each end, as the handle of a `Look`
  does. A press maps to a value over the same span, so a press on the center of
  the thumb gives the value that the thumb shows. The travel is one thumb size
  shorter than before, so the same press position can give a slightly different
  value. The filled part ends at the center of the thumb. In a right-to-left
  layout it starts at the left end of the track, where before it started in the
  wrong place. If the track is not longer than the thumb or the `Look` handle,
  it has no travel and a press maps over the whole slider. A track that is
  shorter than the thumb cannot hold it: the thumb sits at the track's start and
  overhangs the far end. A track of equal length holds it exactly. There is no
  API change.

- **System menus and dialogs follow the locale (#1567).** On macOS, the menus
  that go-gui adds to the menu bar (the app menu with About and Quit, Edit, and
  Window) and the buttons of alerts were English in every locale. On Linux, some
  buttons were English and others in the system's language. All of them have the
  texts of the app's locale now, and `SetLocale` changes the titles of an
  installed macOS menu bar in place. Eleven new `Str…` fields of `Locale` hold
  the texts, such as `StrQuitApp` (`Quit %s`) and `StrDontSave`, translated for
  every bundled locale, so an app can also use its own words. The app's own
  menus are not translated: after a change of locale, call
  `App.SetNativeMenubar` again with the new texts. macOS itself names Undo, Redo
  and the items it adds, in the language it picked for the app at the start. On
  macOS, the Window menu now also goes before a Help menu whose title is the
  locale's word for it, such as `Hilfe`. On Linux, the third button of
  `NativeSaveDiscardDialog` reads `Don't Save` instead of `Discard`, as on
  macOS. Windows writes the buttons of its message boxes in its own language,
  and a message box of kdialog does the same.

- **BREAKING: `gui.ASCIILower` is removed (#1542).** go-gui no longer uses it,
  and a comparison built on it misses every letter outside A–Z. Use
  `strings.EqualFold` or `unicode.ToLower` instead.

- **BREAKING: an app has one locale, read with `CurrentLocale` and set with
  `SetLocale` (#1552).** `SetLocale` now redraws every open window; before, only
  `(*Window).SetLocale` redrew, and only its own window, so a second window kept
  the old language. A `Locale` is now a plain value. `CurrentLocale` no longer
  copies the app's translations, so a view can call it every frame: a data grid
  in an app with 1,000 translations used 2.3 MB more per frame than one without
  any, and now uses the same (#1545). A `Locale` built by hand no longer shows
  blank labels or month names: `SetLocale` and `LocaleRegister` take each unset
  label, name, date pattern, number symbol and group size from English. The ID
  and the currency stay as given. To migrate:
  - `w.SetLocale(l)` and `w.SetLocaleID(id)` become `gui.SetLocale(l)` and
    `gui.SetLocaleID(id)`.
  - The variable `ActiveLocale` is gone: use `CurrentLocale()` and
    `SetLocale(l)`.
  - The field `Locale.Translations` is gone. Set texts with
    `l.WithTranslations(m)`, which adds them to those `l` has, and read one with
    `l.T(key)`.
  - `NumberFormat.GroupSizes` is a `[2]int`: `[]int{3}` becomes `[2]int{3}`, and
    `[]int{3, 2}` becomes `[2]int{3, 2}`. A JSON locale with more than two
    `group_sizes` is now an error.

- **BREAKING: formatting is a method of `Locale` (#1552).** The functions that
  formatted with the app's locale are gone. The methods work on any locale, so
  an English app can write a German invoice with
  `gui.LocaleDeDE.FormatCurrency(v)`. New are `FormatInt`, and a smallest number
  of decimals for `FormatNumber`: `FormatNumber(v, 0, 4)` shows up to four and
  drops trailing zeros. A locale with the same decimal and group separator, such
  as a JSON file that sets only `decimal_sep` to `,`, now drops the grouping of
  whole numbers too: the grid's row count showed `12,345` next to `12345,50`. To
  migrate, take `loc := gui.CurrentLocale()` and write:
  - `loc.FormatDate(t, pattern)` for `LocaleFormatDate(t, pattern)`.
  - `loc.FormatNumber(v, 2, 2)` for `LocaleFormatNumber(v, 2)`.
  - `loc.FormatCurrency(v)` for `LocaleFormatCurrency(v)`.
  - `loc.T(key)` for `LocaleT(key)`.
  - `LocaleRowsFmt`, `LocalePageFmt` and `LocaleMatchesFmt` have no replacement.
    Build the text from the label and the numbers:
    `loc.StrPage + " " + loc.FormatInt(page) + "/" + loc.FormatInt(pages)`.

- **BREAKING: `NumericInput`, `DatePicker` and `InputDate` follow the locale
  (#1552).** In a German app, a `NumericInput` now reads and writes `1.234,50`,
  and a calendar's week starts on Monday. Before, both were English unless each
  field was set up by hand. An app that stays in English sees no change. When
  the locale changes, a field that is in the window converts its text, so
  `1,500` becomes `1.500` and the number stays. The currency symbol does not
  follow the locale.
  - `NumericInputCfg.Locale` is now `Number`, a `NumberFormat`, and the type
    `NumericLocaleCfg` is gone. `Locale: gui.NumericLocaleCfg{DecimalSep: ','}`
    becomes `Number: gui.NumberFormat{DecimalSep: ','}`, and
    `GroupSizes: []int{3, 2}` becomes `[2]int{3, 2}`. An app that copied the
    locale's symbols into `Locale` can drop that.
  - `MondayFirstDayOfWeek: true` becomes `FirstDayOfWeek: gui.Some(time.Monday)`
    on `DatePickerCfg` and `InputDateCfg`. Every weekday works, such as Saturday
    in the Arabic locale.
  - `DateFormat.FirstDayOfWeek` is a `time.Weekday`. `FirstDayOfWeek: 1` still
    compiles.
  - **No compile error tells you about these two**, in an app that sets another
    locale than English. An app that writes a number into `Text` itself must
    write it with `gui.CurrentLocale().FormatNumber`: in German, `1234.5` is not
    a number, and `1.500` is 1500. `Number: gui.LocaleEnUS.Number` keeps the
    English format. `FirstDayOfWeek: gui.Some(time.Sunday)` keeps the week's
    start.

- **All widget texts follow the locale (#1553).** Many texts stayed English in
  every language: the text field menu (`Cut`, `Copy`, `Paste`, `Select All`),
  the link menu, the placeholder of the command palette, `Retry` in a data grid,
  and the default names for screen readers, such as `Date Picker` or
  `Select row`. They are `Str…` fields of `Locale` now, 33 of them new, and all
  bundled locales translate them. A text the app sets still wins. An app with a
  locale file of its own gets the English texts until it adds the new keys. Some
  English texts change:
  - A date field with several dates reads `Dates selected: 3`, not
    `3 dates selected`. The new order needs no plural forms.
  - The pager of a data grid with a data source no longer shows `Cursor` or
    `Offset` between its arrows. `Loading...` and `Error` show beside the arrows
    now, so the arrows stay in place while a page loads.
  - A data grid total with no `Label` is named after the column's title, such as
    `sum Price`, and not after its ID.
  - Scrollbars now have a name for screen readers, and a `Skeleton` is named
    `Loading...`.

  The label before a data grid's row number box reads `Springen zu` in German,
  not `Springen`, and `Prejsť na` in Slovak, not `Preskočiť`.

- **All counts and totals of a data grid follow the locale (#1543, #1544).** In
  German, a grid with a data source showed `Zeilen 1001-1050/12345`, the quick
  filter `Treffer 12345`, and a group total `1234.5`. They now show
  `Zeilen 1.001-1.050/12.345`, `Treffer 12.345` and `1.234,5`. The same goes for
  the row count of a group and for the toolbar's counts of selected, new,
  changed and deleted rows. Totals are grouped in English too, `1,234.5`, so the
  lowest value of a year column shows as `2,019`. A total that rounds to zero no
  longer shows `-0`. Cells still show the text the app supplies.

- **A data grid date column shows, filters and sorts its values as dates
  (#1522).** The date editor of a column with `Editor: GridCellEditorDate`
  writes `M/D/YYYY`, but the cells showed that text while the editor showed the
  locale's date, the filter did not find what either one showed, and the sort
  put `10/1/2025` before `2/5/2026`. Now the cells, group headers and the
  double-click auto-fit show the locale's short date (`4.3.2023` in German), and
  rows group by day, so `3/4/2023` and `2023-03-04` are one group. With an
  `InMemoryDataSource`, the filter row and the quick filter also match the shown
  date, with or without leading zeros; an `equals` filter that holds a shown
  date finds that day only. The sort orders the column by day, with values that
  are not dates after all dates. The grid never changes the stored value:
  `CellFormat`, copy and export see it as stored. A grid given plain `Rows`
  still leaves filtering and sorting to the app. `GridColumnCfg` now documents
  its editor fields, and the showcase guide has an Editors section.

- **BREAKING: a data grid's `RowHeight` and `HeaderHeight` are a minimum
  (#1456).** A height the app set used to be used as it is, so with larger text
  the text ran into the lines or was cut off. Now a set height grows, as an
  unset one does, when it is too short for one line of its text with its padding
  and border. To migrate: for compact rows, set `RowHeight` and `HeaderHeight`
  together with a text size that fits them: `TextStyle` for rows,
  `TextStyleHeader` for the header, and with a filter row `TextStyleFilter`.

- **BREAKING: `OverflowPanel` drops its unused `*Window` argument (#1508).**
  `OverflowPanel` now takes only its Cfg, like every other layout container. The
  argument was ignored. To migrate, write
  `gui.OverflowPanel(gui.OverflowPanelCfg{…})` in place of
  `gui.OverflowPanel(w, gui.OverflowPanelCfg{…})`.

- **Escape in a data grid takes back only the cell being edited (#1490).** In a
  cell's editor (text, select, date or checkbox), Escape puts back the value the
  cell had when the row's edit started, ends the edit and gives the focus to the
  grid. The row's other cells keep their changes, and a row that is back to what
  it was no longer counts as changed. A cell whose editor wrote nothing sends
  nothing to `OnCellEdit`. An open list or calendar closes on the first Escape,
  and the edit stays. Before, Escape in an editor did nothing, and Escape on the
  grid itself threw away every unsaved CRUD change without asking. Now Escape on
  the grid discards nothing: the Cancel button drops all unsaved changes. Enter
  now ends the edit in a date or checkbox cell, as it does in a text cell, and
  keeps what was entered.

- **Escape in an `InputDate` drops a date typed but not yet committed (#1490).**
  With the calendar closed, Escape puts the field's own date back in its text
  field, then goes on to the app. Before, the typed text stayed and was
  committed when the field lost focus.

- **The date picker's year/month confirm is an OK button (#1497).** When the
  year/month roller is open, the header now shows a filled primary button with
  the locale's OK text (`Locale.StrOK`) where the prev/next arrows were. Before,
  it was a small check icon with no fill, and it looked like decoration and not
  like a control. The button keeps its ID (`<picker>:done`) and its action: it
  closes the roller and keeps the month that it shows.

- **Expand panel default insets (#1494).** Before, the header tint touched the
  head text (1 px), and the arrow had a 14 px right inset that the head did not
  match. Now the outer frame is `PaddingSmall` (was `PaddingMedium`), widened
  where the theme's `RadiusMedium` needs it so the tint stays inside rounded
  corners, the header is inset `PaddingSmall` on all sides, and the body is
  inset `PaddingSmall` on the left, right and bottom. The head text and the
  arrow are the same distance from the tint edges, and the body lines up with
  the head text. A body view that sets its own padding keeps it, and the body
  inset is added to it. To remove the inset, set `PaddingContent` to
  `gui.NoPadding`.

- **A data grid's column resize handle sits on the border it moves, and shows
  only as a cursor (#1474).** Before, the handle was a 6 px strip inside the
  column's padding, a few pixels left of the border, and it was there only while
  that column was hovered. It painted a strip, and the strip stayed after a
  drag: the drag focused the header cell, and a focused header cell keeps its
  controls shown. Now the handle covers the border and 4 px on each side of it,
  so the pointer finds it from either column and on the line itself. Where
  pinned columns meet the scrolled ones, it sits only on the side of the column
  it resizes. The 4 px take the place of the header padding there: wider padding
  stays where it was while the column has room for it, and on a side with a
  handle the label keeps at least 4 px from the border, also with a smaller
  `PaddingHeader`. The theme leaves `ColorsResize` transparent, and a resize
  leaves the focus where it was. To keep a visible strip, set
  `DataGridCfg.ColorsResize`: it shows on the column's side of the border while
  the pointer is on the handle or the column is being resized.

- **An open data grid detail row ends where the data rows end (#1457).** Its
  content is as wide as a data row less the detail padding, in every grid.
  Before, without pinned columns, the content was as wide as the columns, so the
  row reached past the data rows by its padding and, with the row-delete button,
  did not span that button. A grid whose columns fill it, as flex columns do,
  then scrolled sideways as soon as a detail row opened.
- **BREAKING: a single-line `Text` shows a line break as a space (#1452).**
  Before, a `Text` in its default mode (`TextModeSingleLine`) with `\n` in its
  text drew each line under the one before, but its box stayed one line high, so
  the later lines ran over whatever sat below it, such as the next data grid
  row. Now it shows the whole text on one line, with each CR and LF as a space,
  as `Input` already does. Select and copy still give the text with its line
  breaks. Every single-line text works this way, including data grid cells, list
  rows, menu items and a content transition. Table columns, data grid auto-fit
  and a combobox's list width are measured from the line shown, so it fits. To
  keep the line breaks, set `Mode: gui.TextModeMultiline`. A group-box title
  with a line break is still drawn on several lines.
- **BREAKING: `DataGridCfg.FreezeHeader` is a `*bool`, and a grid's header is
  fixed by default (#1451).** Before, `FreezeHeader` was a `bool` that was off
  unless set, so the header and the filter row scrolled away with the rows. Now
  an unset `FreezeHeader` keeps the header in place, and the filter row stays
  with it. To migrate: drop `FreezeHeader: true`, and write
  `FreezeHeader: new(false)` where the header should scroll with the rows.
  `TableCfg.FreezeHeader` is unchanged.
- **The data grid has one toolbar, and its column chooser is a popup (#1451).**
  Before, the quick filter, the column chooser and the CRUD buttons each took a
  band of their own, the chooser opened as a row of switches inside the rows,
  and the toolbar buttons were bare text. Now the quick filter, its Clear
  button, a Columns button and the CRUD group share one toolbar line above the
  header. When they do not fit, the CRUD group moves to a second line, and a
  line scrolls sideways in a grid narrower than its controls. The search input
  grows to 240 px and shrinks to 40 px. Columns opens a popup with one switch
  per column, in the theme's popover look (`ColorPanel`, `ColorBorder`,
  `RadiusMedium`, `ShadowPopover`), so a `ThemeMaker` theme restyles it. It
  stops at `ColumnChooserMaxHeight`, and at the room the window has, and scrolls
  past that; it is never wider than the window. Up and Down move in it, Space
  and Enter flip a switch, Escape or a click outside closes it, and Tab closes
  it and moves on from the Columns button. The toolbar buttons are theme
  buttons. A click on the toolbar's empty room focuses the grid, not the search
  input. A wheel over the toolbar no longer scrolls the rows. The filter row's
  inputs have a border; in a short row they give up the gap around them first,
  then the border. `ColorQuickFilter` fills the search input, hovered too.
  `examples/data_grid_toolbar/` shows a toolbar the app builds itself.
- **Web shadows blur at the same size as the desktop backends (#1421).** Canvas
  `shadowBlur` is in bitmap pixels and ignores the canvas transform. The web
  backend passed `BlurRadius` unscaled, so at dpi 2 the blur was half size, and
  under a view zoom it did not scale with the shape. Now the blur is scaled by
  `dpiScale` and the view zoom, as the soft and Metal backends do.
- **A data grid detail row is as high as its content (#1403).** Before, an
  expanded detail row was always one `RowHeight` high, and a taller
  `DetailRowView` was cut. Now the row takes the height of the view, and
  `RowHeight` at least. Scrolling, row virtualization, jump to row, and frozen
  top rows use the measured height. To keep a set height, give the detail view a
  fixed `Height`. A detail row that was never on screen counts as one
  `RowHeight` until the grid builds it.

### Deprecated

- **`TabControl` and `TabControlCfg` (#1472).** `TabControl` was an earlier
  design and is not recommended. It is kept for compatibility and behaves as
  before, except for the Alt+arrow fix below. Use `TabBar` instead: write each
  `TabItemCfg` as a `TabBarItem`, and put its `Content` in a view after the bar.

- **`Toggle`, `ToggleCfg` and `LabeledToggle` are now `Checkbox`, `CheckboxCfg`
  and `LabeledCheckbox` (#1483).** The widget draws a checkbox, and most
  toolkits use "toggle" for a switch or a toggle button. The old names are
  deprecated aliases and build the same widget. They will be removed in the next
  minor release. To migrate, rename `gui.Toggle(gui.ToggleCfg{…})` to
  `gui.Checkbox(gui.CheckboxCfg{…})` and `gui.LabeledToggle` to
  `gui.LabeledCheckbox`. No field changes. Generated IDs keep the `~toggle`
  prefix, so focus and test lookups do not move.

- **`RotatedBox`, `DockLayout` and `w.Sidebar` are now `RotatePanel`,
  `DockPanel` and `SidePanel` (#1508).** Layout containers now follow one naming
  rule. A container that adds behavior around its content is named
  `<Word>Panel`, as `ExpandPanel`, `FlipPanel` and `OverflowPanel` already were.
  The layout primitives (`Row`, `Column`, `Stack`, `Wrap`, `Canvas`) keep bare
  names, and `Splitter` keeps the name every toolkit uses. `SidePanel` is a
  plain function that takes only its Cfg: the `Window` receiver of `w.Sidebar`
  was never used. `DockPanel` is IDE-style docking (splits and tab groups), not
  a WPF edge-docking panel. The old names, and the `RotatedBoxCfg`,
  `DockLayoutCfg` and `SidebarCfg` types, are deprecated aliases that build the
  same widget. They will be removed in the next minor release. To migrate,
  rename `gui.RotatedBox(gui.RotatedBoxCfg{…})` to
  `gui.RotatePanel(gui.RotatePanelCfg{…})`,
  `gui.DockLayout(gui.DockLayoutCfg{…})` to `gui.DockPanel(gui.DockPanelCfg{…})`
  and `w.Sidebar(gui.SidebarCfg{…})` to `gui.SidePanel(gui.SidePanelCfg{…})`. No
  field changes. The showcase lists them as Rotate Panel, Dock Panel and Side
  Panel, and lists Wrap Panel as Wrap, so a search for "panel" no longer lists
  Wrap.

- **`ListBox` is now `Listbox`, and `AccessRoleComboBox` is now
  `AccessRoleCombobox` (#1510).** Every "-box" compound in the API is now one
  word, the WAI-ARIA spelling: `Checkbox`, `Combobox`, `Listbox`. Before, two of
  the three were one word and `ListBox` was two. The old names (`ListBox`,
  `ListBoxCfg`, `ListBoxOption`, `NewListBoxOption`, `NewListBoxSubheading`,
  `DebugListBoxNoHeight`, `AccessRoleComboBox`) are deprecated aliases that
  build the same widget and hold the same values. They will be removed in the
  next minor release. To migrate, rename `ListBox` to `Listbox` in each
  `ListBox` name, and `AccessRoleComboBox` to `AccessRoleCombobox`. No field
  changes. Generated IDs keep the `~listbox` prefix, so focus and test lookups
  do not move. The showcase lists the widget as Listbox. `DataGrid` keeps its
  name: "data grid" is two words.

### Fixed

- **Built-in icon-only buttons have a name for screen readers (#1657).** The
  month arrows, calendar button, step buttons, dock tab close, toast dismiss,
  overflow trigger, splitter collapse buttons and the data grid's glyph buttons
  were read as "button" with no name, or as the glyph. Each now says what a
  press does, in the app's language. The blank cells of a `DatePicker` month are
  no longer reported as buttons.
- **Markdown copy buttons stay inside their scroll view (#1655).** In a scrolled
  container, the copy buttons of a `Markdown` view drew over the content above
  and below, and could be clicked there. They are now clipped and stacked with
  the document. The top of each icon is also level with the top of the first
  line of text beside it; it sat too low before. A long level-1 heading at the
  top of a document now wraps before the button instead of running under it. A
  click on a button no longer moves focus; Tab still reaches the buttons, and
  Enter or Space presses them.
- **A transparent X11 window no longer opens opaque when EGL has no alpha visual
  (#1645).** Some EGL drivers have no GL config with a depth-32 visual, although
  the X screen has one. When `GOGUI_RENDERER` is not set and a compositing
  manager runs, the window now draws with the CPU renderer, and one log line
  says so. The CPU renderer draws no custom shader fill. `GOGUI_RENDERER=gl`
  keeps the previous behavior.

- **A turned `RotatePanel` is sized before the layout around it (#1641,
  #1643).** A `RotatePanel` turned by a quarter swaps its width and height. The
  swap ran after the sizing passes, so the nodes around a turned panel were
  sized for the un-turned panel. A Fill panel beside a turned label left an
  empty strip, a Fill child of a Fit column stayed narrower than the column, a
  `Grid` cell could overlap the next column, and a `Wrap` or `Overflow` row
  broke its rows for the old width. A first fix dealt the Fill sizes a second
  time, and left a `Wrap` or `Overflow` row, a Fit parent or Fit grid track that
  should shrink, and a Fill sibling of a row that grew taller still wrong. Now
  the content of a turned panel is sized first, as a frame of its own, and the
  panel is swapped. The layout around it is then sized once, with the turned
  size, so each sizing pass runs once. A turned panel takes no Fill space and no
  grid track shrinks it. Text and rows inside it are laid out once, at the width
  the panel keeps.

- **A screen reader could not run a menu item (#1622).** Invoke and Toggle on a
  leaf menu item sent a press that only highlighted the item, because the item
  runs on the mouse release and an assistive press has none. The press now runs
  the item. A physical press still waits for the release.
- **A dialog took its styles from the wrong window's theme (#1624).** `w.Dialog`
  filled the fill, border, padding and text styles from `DefaultDialogStyle`,
  which holds the theme of whichever window installed last. With two windows on
  different themes, a dialog opened for one could keep the other's colors. It
  now reads the target window's own theme. ||||||| 69a8fee8
- **"Save failed" no longer hides a data grid's unsaved changes (#1630).** After
  a failed save the grid keeps every change, but its toolbar showed only
  `Save failed` in place of the counts, so the changes looked lost until the
  next edit. It now shows both, for example
  `Save failed | Draft 0 Dirty 1 Delete 0`. A failed save with nothing left to
  save still shows `Save failed` alone.
- **An app sees at once that a data grid's page loads (#1603).** A view that
  reads `GetSourceStats` before the grid, for example to show its own loading
  text or to grey out its own page buttons, read `Loading` before the grid had
  asked for the page. Nothing built another frame, so the app showed the load
  only once the page had arrived, unless the pointer moved. The grid now asks
  for one more frame when a page starts to load.
- **Jump in a data source that returns all rows at once (#1607).** A source
  without pages returns all rows for every request, as the Data Source guide
  shows. Jump to row 120 asked for rows 101-150, got all 300 rows back, and
  counted them from row 101: the bar said `Rows 101-300/300`, and row 20 was
  selected, so the CRUD toolbar's Delete would have deleted row 20. An app's
  `PageIndex` showed the same wrong bar, also when all rows fit in one page
  (`Rows 101-50/50`). Now a page with more rows than asked for, or with as many
  rows as its total, counts from the first row, and Jump selects a row on the
  screen without loading again.

- **A data source that returns all rows at once (#1604).** With pages by
  position and no total, a page with more rows than the grid asked for left ▶
  on, and ▶ loaded the same rows again. Now such a page counts as all the rows,
  and ▶ is greyed out.

- **A data grid's page bar after a page fails to load (#1604).** In a grid with
  a `DataSource` that pages by position, the rows of the page before stay when
  the next page cannot be loaded, but the bar already showed the numbers of the
  page that failed. With rows 1-50 of 120 on the screen, it said
  `Rows 51-100/120`, and after a second ▶ `Rows 101-120/120` with ▶ greyed out.
  Now the bar shows the rows on the screen, ◀ and ▶ count from them, and `Retry`
  loads the page that failed, as in grids that page by cursor. While a page
  loads, the bar also shows the rows on the screen until the new page is there.

- **`InMemoryDataSource`: going back from a short last page (#1578).** With
  pages by cursor, ◀ on a last page that was not full showed the wrong rows.
  With 7 rows and 3 per page, it went from row 7 to rows 6-7 instead of rows
  4-6. It now always goes back one full page.

- **Deleting selected rows on several pages (#1578).** In a data grid with a
  `DataSource`, the user could select a row on one page and another on the next,
  and the toolbar said `Selected 2`. Delete took only the row on the page shown.
  The other one stayed and lost its selection. Delete now takes all selected
  rows, as in a grid with plain `Rows`. After Cancel, the new rows it dropped no
  longer count as selected. An ID with spaces around it now means exactly that
  row: with `" 1"` selected, Delete took row `1`.

- **The data source guide and examples (#1578).** The guide named a function
  that does not exist (`w.DataGridSourceStats`; it is
  `datagrid.GetSourceStats`), and its ORM example never reached a second page.
  It now covers writing your own source, for pages by position and by cursor,
  saving the user's changes, and `BuildSQL`. In
  `examples/data_grid_data_source`, the offset switch changed only the label,
  and the latency switch dropped the rows the user had saved; both work now. The
  counters on the showcase's Data Source page no longer stay at zero.

- **A remote image is no longer downloaded again while its first download still
  runs (#1599).** Two things made a window forget a running download. A view
  with more than 200 images that were not cached yet dropped the record of some
  of them, and each new frame then started those downloads again. `SetView`
  dropped all records, so a return to a page whose image still loaded started a
  second download. A window now keeps the record until the download ends, and
  has at most one running download for each URL. The diagram cache of `Markdown`
  had the same defect: 50 newer diagrams could push out one that still loaded,
  and its fetch then started again. It now drops only finished diagrams.

- **A late async result no longer lands on state created after its own was
  dropped (#1597).** A window keeps the state of 50 forms and 50 data grids, and
  a form drops a field that a frame does not register. When the same form, field
  or grid came back while its old async validator, fetch or save still ran, the
  late result counted as the result of the new run. A form then took the new
  value as checked, and a waiting submit sent it. A data grid showed the rows of
  the old fetch, or committed or rolled back edits whose own save still ran. The
  late result is now dropped.

- **An invisible `Form` or `VirtualList` hides its content (#1534).** With
  `Invisible` set, a `Form` still drew its fields and slots, and a `VirtualList`
  drew all of itself except the scrollbars. Both now draw nothing and take no
  space. The fields of a hidden form keep their state, and a submit or reset
  requested while it is hidden runs when it shows again. A hidden `VirtualList`
  without an ID keeps its generated ID count, so the next list does not lose its
  scroll position.

- **The Form guide and the form doc comments are complete (#1534).** The
  showcase guide listed 10 of the 28 `FormCfg` fields and had no table for
  `FormFieldAdapterCfg`. It lists all of both now, with the defaults of unset
  fields. It also says what was written nowhere: a field that a frame does not
  register loses its state, a later change of `InitialValue` has no effect, a
  disabled form drops submit and reset requests, which sounds a submit plays,
  and how to focus a field of the form.

- **A slider drag reports the value it started from, and uses its own track
  (#1593).** If a drag left the value at the press and came back to it,
  `OnChange` did not run, so the app kept the last other value. It runs now. If
  two sliders had the same leaf ID in different scopes, a drag on the second one
  used the track of the first one. The drag now finds its slider by the
  effective ID.

- **A right or middle press on selectable text no longer disturbs the selection
  (#1581).** Before, on a selectable `Text` such a press collapsed the selection
  to the point under the pointer and armed the selection drag — so a right or
  middle drag moved the selection ends, and the lock a right press took dropped
  the next left press, which made the following drag select from the wrong
  place. Right-click is a menu gesture on every platform, and a middle press
  pastes the primary selection on X11; `RTF` and `Markdown` already reserved
  right-click, and all three widgets now decline middle the same way, as `Input`
  always has. A right press on a selectable text now does nothing at all: no
  focus change, no selection change, and the event stays free for a context
  menu. A middle press selects nothing: it focuses whatever a middle press on
  any control focuses — a selectable `Text`, an `RTF` block, the markdown
  document — and the selection stays as it was.

- **"Don't Save" was taken for "Cancel" on Linux with zenity (#1567).**
  `NativeSaveDiscardDialog` reported `DialogCancel` when the user chose the
  button to discard the changes, because zenity ends with the same exit code for
  both. An app then stayed open with the changes unsaved. It reports
  `DialogDiscard` now.

- **Typing on a focused, closed `Combobox` opens it (#1584).** Before, a typed
  letter did nothing until the list was open: from the keyboard, only Space,
  Enter and the arrow keys opened it. Now the letter opens the list and becomes
  the filter, so a keyboard user can tab to the field and type. This matches the
  type-ahead `Select` got in #1582, and both widgets use one check for what
  counts as typing: a Cmd or Ctrl shortcut does not open the list or add to the
  filter, and AltGr (Ctrl+Alt) still types. An IME commit of several characters
  becomes the whole filter, not only its first character. Opening a list also
  resets its scroll position, so the highlighted first match is visible. Space
  opens the list without adding a space to the empty filter. In both `Combobox`
  and `Select`, the space character that follows the Space key is now consumed
  by the open list, so an app's own Space handler no longer fires as well.

- **A search ignores case for every alphabet, not only for A–Z (#1542).** With
  an `InMemoryDataSource`, the quick filter and the filter row of a data grid
  did not find `Äpfel` by `äp`, nor `МОСКВА` by `москва`. `Combobox` and
  `CommandPalette` had the same fault, and compared bytes instead of letters, so
  a search could in rare cases list an entry without the typed letter. All of
  them and the in-window file browser use one matcher now. Accents still count:
  `ap` does not find `Äpfel`.

- **A wedged input method no longer freezes the X11 window (#1561).** The IBus
  client used to write each D-Bus message on the main thread, so a daemon that
  stopped reading its socket filled the kernel send buffer until the next write
  blocked the frame forever. Now one writer goroutine owns the input context's
  writes, fed by a bounded queue, and no input-context call runs on the main
  thread: a press is enqueued and waits for its reply with the usual 200 ms
  timeout, while releases, caret moves and focus changes are enqueued without
  waiting and dropped when the queue is full. A press that cannot be queued
  counts as a failed press and feeds the existing backoff. A caret rect that
  cannot be queued is held for the end of the backoff rather than lost, since
  the caller only sends a rect when it changes. Presses and releases share the
  queue, so a release never overtakes its press, and a late reply is never read
  as the answer to a later press. `Close` still offers `Destroy` with the same
  bounded wait, then closes the connection when that send proved the writer idle
  (or no writer ever started) and joins it with a bounded wait. On a wedged
  daemon it detaches instead of hanging, and a cleanup closes the detached
  session once the stuck writer drains.

- **IBus and fcitx5 input comes back after the daemon restarts (#1560).** On
  X11, a lost connection to the input method (`ibus restart`, `fcitx5 -r`, a
  crash, a switch of IM framework) turned the IBus client off until the app
  restarted, so every open window typed plain Latin letters from then on. Now
  the next `FocusIn` or key press connects again in the background, so the frame
  never waits on the dial, and the next key after that goes to the new engine.
  The new daemon is told which field has focus and where the caret is, so the
  candidate window opens in the right place. A composition the old engine held
  is cleared when the connection is lost. While the daemon stays down, the
  client tries again after 1 second, then doubles the wait up to 30 seconds, so
  moving focus does not dial every time. A daemon that is still starting when
  the app opens is retried the same way, where before the app gave up on it. Set
  `GOGUI_IBUS_DEBUG=1` to log each attempt.

- **An invisible field hides its label too (#1549).** `Input`, `NumericInput`,
  `Slider`, `DatePicker` and `InputDate` with `Invisible` and a `Label` hid the
  field but still drew the label above an empty slot. A `Slider` with a `Look`
  ignored `Invisible` completely. These widgets now return the invisible
  placeholder before the label wrap, as `Select` already did (#691), so nothing
  draws and nothing takes space or focus. A hidden field with no `ID` still
  takes its generated ID count (except `Input`/`NumericInput` with
  `FocusDisabled`, which take none either way), so hiding it keeps its own
  count. A hidden ID-less `NumericInput` with `FocusDisabled` also keeps the
  count of its text-format record, so the next one still converts its text on a
  locale switch. `Select` did not keep its count, so hiding an ID-less `Select`
  moved the saved state and focus of every later ID-less `Select`; that is fixed
  too. A hidden ID-less `Scrollable` or `Overflow` container had the same fault:
  the next one took its ID, and with it its scroll offset or overflow state. It
  now keeps its count as well. One limit stays: a hidden `Slider` does not run
  its `Look`, so an ID-less widget that the `Look` builds takes no count, and
  later ID-less widgets of that kind renumber. Give such widgets an `ID`.

- **IBus and fcitx5 input keeps working after a slow call (#1556).** On X11, a
  single input-method call over 100 ms turned the IBus client off until the app
  restarted. After that, keys were typed as plain Latin letters, the engine's
  late commit was dropped, and its candidate window stayed open. rime often
  answers in 70 ms, so a short stall was enough. Now only a lost connection
  turns the client off. A timeout is retried on the next key, and the limit is
  200 ms. A timed-out key during a composition counts as consumed, so no stray
  letter lands in the preedit. A timed-out key with no composition is typed
  as-is and the engine is reset, so a late composition does not repeat it. If
  three key presses in a row time out, the client skips the input method for one
  second, then tries one key. Each failed try doubles the pause, up to 30
  seconds. A hung daemon therefore stalls three keys, then one key per pause,
  never every key. When a pause starts, the engine is reset and any open
  composition is dropped, so raw keys do not land in it. A `FocusIn` retries at
  once. Key releases, caret moves and focus changes no longer wait for a reply,
  and during a pause only leaving a text field and the reset are sent, so a
  daemon that has stopped reading cannot fill the socket and freeze the UI, and
  the input method still learns when no text field has focus. The last caret
  position is sent when the pause ends, and late composition updates are ignored
  until then, so the dropped composition is not drawn again. `Destroy` is now
  sent on close; before, it was never sent. `GOGUI_IBUS_DEBUG=1` logs each
  failed call with its timing.

- **Ten widget guides list only real color fields (#1550).** The Combobox,
  Expand Panel, Listbox, Numeric Input, Select, Slider, Tree, Menus and Context
  Menu guides listed `ColorHover`, `ColorFocus`, `ColorClick`, `ColorBorder` or
  `ColorBorderFocus`. These fields were removed in v0.78 (#721), so a copied row
  did not compile. The guides now list `Colors` (a `ColorSet`) for the per-state
  colors, and say that `Color` sets only the resting fill and wins over
  `Colors.Base`. The Color Picker guide listed six `ColorPickerStyle` fields
  that the type does not export; it now lists `TextStyle`, `SizeBorder`,
  `Radius` and `Colors`.

- **The Input guide and `InputCfg` doc comments match the code (#1534).** The
  showcase guide listed `ColorHover`, `ColorBorder` and `ColorBorderFocus`,
  which no Cfg has; the per-state colors are `Colors` (a `ColorSet`), and
  `Color` sets only the resting fill. The `Mode` comment named a search mode
  that does not exist, `MaskPreset` named a date preset that does not exist, and
  `OnTextCommit` said it fires when an IME composition ends; it fires only on
  single-line Enter and on blur. The guide now lists every caller-facing field,
  adds `OnKeyUp`, and has a section on what happens on Enter: normalize, then
  `OnTextCommit`, then `OnEnter`, then the form is submitted unless `OnEnter`
  consumed the key. The showcase Input page adds a field with a built-in `Label`
  that shows each commit and its reason, and a `ReadOnly` field.

- **A data grid checkbox column with its own `EditorTrueValue` can be unchecked
  (#1533).** The checkbox editor wrote `EditorTrueValue` and `EditorFalseValue`,
  but decided whether to show a check from a fixed list (`1`, `true`, `yes`,
  `y`, `on`). With `EditorTrueValue: "ja"` a click wrote `ja`, the box still
  showed unchecked, and every later click wrote `ja` again. Now the column's own
  true and false values are read first, ignoring case and surrounding spaces.
  Any other value still falls back to the list, so cells that hold `true` or `1`
  keep working.

- **The cells of an edited data grid row look like the other cells (#1493).**
  Before, the editors had no padding, so the text moved to the cell's edge when
  editing started. They drew in the theme's input text, not in the grid's or the
  column's `TextStyle`, so an editor could be taller than its row. They kept the
  theme's 160 px field minimum width, so in a narrow column an editor ran over
  the next cell. The checkbox and date editors sat at the top of the row, and
  the date editor kept its rounded border. Now each editor uses the font and
  size of the cell's text and `PaddingCell`, fits its column and sits in the
  middle of the row. Its text keeps the theme's field color, because the editor
  keeps the theme's field background. The date editor is square and borderless
  like the others, and its calendar opens square too, as the list of a `Select`
  editor does. A checkbox editor is one line of the cell's text high and no
  wider than its cell, and its check scales with the box. A right-aligned column
  (`Align: HAlignEnd`) is still edited from the left.

- **A date field taller than its line shows the date in the middle (#1493).**
  Before, an `InputDate` with a `Height`, or one that fills a taller box, showed
  its date and calendar button at the top. An `Input` already centered its text.

- **Labels in rows with icons line up in `CommandPalette`, `Combobox` and
  `Select` (#1520).** Each icon glyph has its own advance width, so before, each
  label started at a different x. Now every icon takes the width of the widest
  icon in the list, and a row with no icon keeps that space empty. All item
  labels start at the same x. The `Combobox` dropdown width includes this icon
  column.

- **`TextDir` on a container now applies to its whole subtree (#1515).** A
  `Row`, `Column`, `Stack` or `Wrap` with `TextDir` set now gives that direction
  to every container and widget inside it, at any depth, as the HTML `dir`
  attribute does. A container with no `TextDir` uses the nearest ancestor's,
  else the locale's. Before, only the container's direct children used it, and a
  nested container used the locale. So an RTL `Row` in an LTR app put the
  content of a nested `Column` at the left, and an end-side `SidePanel` in it
  cut its content on the wrong side. Tree disclosure arrows, data grid pager,
  reorder and pin arrows, and the arrow keys of a tab strip or segmented control
  now also follow the container's direction, not only the locale's.

- **Data grid rows and header grow with large text (#1456).** A grid kept 30 and
  34 px rows and header, or the heights the app set, whatever the text size, so
  text of a large theme ran into the lines or was cut off, and so did the filter
  row, which takes the header's height. Now the rows and the header are at least
  one line of their text with its padding and border high, rounded up to whole
  pixels. Rows also fit a column's own `TextStyle` and the row delete button's
  ×, which shows the filter text; with `GroupBy`, they fit the header text that
  group rows show, and with a filter row the header also fits a line of the
  filter text with the input's border. An unset height stays 30 or 34 px where
  that is enough, so grids at the default text size keep their heights. The
  toolbar, the pager and a source grid's loading or error band are never shorter
  than their content: before, a short `HeaderHeight` cut off the search field's
  border. The placeholders of the filter row and of the pager's jump field now
  take the grid's text size, as the quick filter's did; before, they took the
  theme's. A header title no longer loses 2 px of its line to a border its
  wrapper took from the theme, and it now lines up with the cell text below.

- **A macOS window stays in front after a Space switch (#1502).** A go-gui
  window that was focused when you switched to another Space now gets focus back
  when you return, and stays above the other windows there. Before, macOS
  activated the app that had been active before, whose window then covered the
  go-gui window. The cause was the `MoveToActiveSpace` collection behavior the
  backend set on every window; windows now keep AppKit's default, as native apps
  do. This also changes Cmd-Tab and the Dock: switching to a go-gui app whose
  window is on another Space now takes you to that Space, where before the
  window moved to the Space you were on.

- **Clicking into a data grid date cell no longer marks its row as changed
  (#1490).** Leaving a date editor without typing committed the same date back,
  and a CRUD grid counted the row as changed. Now the same day writes nothing,
  however the cell spells it (`1/2/2024`, `2024-01-02`).

- **Data grid keys work while a mouse button is held (#1490).** On Linux, the
  X11 and Wayland backends report a held mouse button as a modifier on key
  events, so F2, Insert, Delete, Escape, the arrow keys and Alt+Home/End did
  nothing while a button was down. Only keyboard modifiers count now, also for
  Down in an `InputDate`, which opens its calendar.

- **Two quick Spaces in a data grid checkbox cell toggle it back (#1490).** Keys
  that arrive before the next frame now see what the keys before them wrote.
  Before, each toggle started from the value the frame showed, so a double press
  left the cell on.

- **An `InputDate` whose date the app clears clears its text (#1490).** Before,
  the text field kept showing the old date, and a blur committed it again. A
  field whose date was never set still keeps what is typed into it.

- **The date picker keeps the day where a clock change skips midnight (#1497).**
  In a zone whose clocks jump forward at 00:00, such as America/Santiago on 8
  September 2024, local midnight does not exist and Go answers 23:00 the day
  before. The picker built each day at local midnight, so on such a day a
  weekday rule and the today mark read the day before, and a month starting on
  such a day drew its grid one column off. Each day is now built at the first
  hour that exists, so its year, month and day survive. A day a zone skipped
  whole, such as Pacific/Apia on 30 December 2011, is disabled, and the arrow
  keys step over it.

- **Errors keep their cause, and none ends in `%!w(<nil>)`.** Seventeen errors
  built with `fmt.Errorf` copied the cause as text with `%v`. They now wrap it
  with `%w`, so `errors.Is` and `errors.As` find it: the single-instance
  forward, the tray's D-Bus name request, the X11 shared-memory attach, the
  Wayland, libdecor and xkbcommon symbol loads, and each tool step of
  `cmd/buildapp`. Where a check had two causes, one with no error, the two now
  give separate messages. A secondary instance that got a wrong reply from the
  primary reported `no acknowledgement: <nil>`; it now names the byte it got. A
  tray icon whose bus name is taken now says so, where before it reported a nil
  error.

- **A data grid row leaves edit mode when the focus leaves it (#1489).** Before,
  only a click on another row or Enter in a text cell ended it: after a click
  outside the grid, on the header, on the grid's empty space or on another
  control, or Tab out of the row, the editors stayed open. Now the edit ends as
  soon as the focus is not in one of the row's editors, an editor's popup
  included. What was typed stays: each change is written as it is made, and a
  date typed into a date cell is written as the focus leaves it, so nothing is
  undone when the edit ends. The CRUD Add button and the Insert key now put the
  cursor in the new row's first editable cell, so the new row stays open. On a
  later page of a grid without `OnPageChange`, which cannot show the new row,
  they leave the cursor on the grid. A date cell now gets the cursor in its text
  field when editing starts; before, the keys typed into it were lost. Escape in
  an editor takes back that cell (#1490).
- **A double-click on a data grid cell puts the cursor in that cell (#1488).**
  Before, it started editing the row with the cursor always in the first
  editable column: a double-click on an Email cell put it in the Name cell. Now
  the cursor goes to the editor of the cell that was clicked, also with pinned
  columns and a grid scrolled sideways. Both clicks must hit the same cell: two
  quick clicks on two cells are not a double-click. A double-click on a cell
  that cannot be edited, or on a divider between cells, starts nothing, and ends
  the edit of its row if that row was open. F2 still puts the cursor in the
  first editable column.
- **An SVG with `Color: ColorTransparent` draws nothing (#1479).** The SVG
  renderer read a tint with alpha 0 as "no tint", so `SvgCfg.Color`,
  `IconCfg.Color` or `SvgSpinnerCfg.Color` set to `ColorTransparent` drew the
  SVG in its own colors. The renderer now tests if the color is set, as the Cfg
  rule says: `Color{}` keeps the SVG's own colors, and `ColorTransparent` hides
  the SVG, its `<text>` too. `SvgSpinner` is different for an unset color: it
  takes the theme text color, as before, so only `ColorTransparent` hides a
  spinner. A set tint that `Opacity` fades to alpha 0 also draws nothing, and
  the render phase skips its parse and tessellate work for that frame.
- **A data grid no longer writes its defaults into the app's `Columns`
  (#1480).** The grid's copy of `DataGridCfg` shares the `Columns` array with
  the app, and each frame the grid filled in `Width`, `MinWidth`,
  `EditorTrueValue`, `EditorFalseValue` and a cleaned `Flex` there. An app that
  keeps one slice across frames saw values it never set, for example in a saved
  column layout, and an app that read the slice from another goroutine raced
  with the frame. The grid now applies each default where it reads the field, so
  the app's columns hold only what the app put in them. What the grid shows is
  the same.

- **Command Palette icons draw again (#1476).** A list row drew its icon in the
  row's body font. Feather icons are in the Unicode Private Use Area, so the
  body font has no glyph for them and they drew as empty boxes. The icon now
  draws in the theme icon family, at the row's text size and color.
- **A scrolling Tree keeps its rows in place in a bordered theme (#1476).** The
  row height that a Tree with `Height` or `MaxHeight` uses to pick its visible
  rows left out the row border. In a bordered theme such as `ThemeDark` each row
  was 2 pixels taller than that height, so the visible rows and the scroll range
  drifted further down a long list. The height now counts the border.
- **The arrow keys keep the highlighted Select option in view in a bordered
  theme (#1476).** Keyboard scroll in an open Select dropdown left out the row
  borders. In `ThemeDark` each row was 4 pixels taller than it counted, so after
  a few presses the highlighted option could be partly hidden. Keyboard scroll
  now reads the rows from the last drawn frame when the dropdown has one, so
  section headings, option icons and a `Themed` subtree with a different border
  also scroll correctly; before the first drawn frame it falls back to an
  estimate that counts headings as plain rows.
- **The keyboard no longer stops on a disabled menu item (#1472).** The arrow
  keys skip it, and Enter or Space does not run it. This includes an item whose
  command cannot run now (`CommandID` with `CanExecute` false). When the
  selected item becomes disabled, the selection moves to the first item that is
  not.
- **A screen reader's activate no longer leaves a drag running (#1472).** The
  press has no button held, so a drag it started (a reorderable tab, `ListBox`
  or `Tree` row, a slider, a splitter handle, a dock tab, a color area) kept the
  mouse lock and its pressed look until a later, unrelated release. Now a
  reorderable item only selects, and any other drag ends at once through its
  cancel path.
- **Alt+arrow moves a tab when `Selected` names no usable tab (#1472).** A
  reorderable `TabControl` with an empty, unknown or disabled `Selected` shows
  the first enabled tab as selected, but Alt+arrow did nothing. Now it moves
  that tab.
- **InputDate: the keyboard opens the calendar on its day grid (#1470).**
  Before, a keyboard open left focus on the calendar button, where the arrow
  keys did nothing, and the text field had no key that opened the calendar. Now
  Down or Alt+Down in the field opens the calendar and puts focus on its days:
  arrows and Home/End move, Enter or Space picks, and Escape closes. A keyboard
  pick or Escape gives focus back to the text field (to the calendar button when
  several dates are shown; cleared for a FocusDisabled field), and so does a
  mouse open. Each open now shows the month of the field's date (today when the
  field is empty), not the month last browsed.
- **DatePicker: Enter and Space on the day grid pick only allowed dates
  (#1470).** Before, they picked the day under the cursor even when
  `AllowedDates`, `AllowedWeekdays`, `AllowedMonths` or `AllowedYears` ruled it
  out and its day button was disabled.
- **InputDate is one tab stop (#1470).** Before, Tab stopped on the field's
  frame, then the text field, then the calendar icon. Now it stops on the text
  field only; Down and Alt+Down do the icon's job. A field showing more than one
  date has no text field, so its icon stays a tab stop.
- **A date picker's month/year roller closes on a press outside the picker
  (#1467).** Before, the roller stayed open after a press on another widget or
  on empty space. Only the check button, the month label, Escape or a press on
  the covered grid closed it. Now a press outside the picker closes it too, and
  the press still reaches its target.
- **Tree row title lines up with its icon and arrow (#1465).** The arrow and
  icon use a smaller font than the title, and sat high in the row. All three are
  now centered vertically.

- **Select: even spacing around the subheading divider (#1463).** In an open
  dropdown, the rule under a subheading touched the next option, and the heading
  text started left of the option labels. Now the rule has the same space above
  and below it, the heading lines up with the labels, and the space above the
  heading is smaller.

- **A hover-only scrollbar stays hidden when there is nothing to scroll
  (#1451).** A scrollbar with `Overflow: ScrollbarOnHover` showed under the
  pointer even when its content fit, and then its thumb ran across the whole
  track. The data grid's toolbar, pager and CRUD bar showed a bar over their
  buttons whenever the pointer came near their bottom edge. Now the pointer
  shows the bar only when it can scroll; a custom `Thumb` view follows the same
  rule. A scrollbar with nothing to scroll no longer catches presses either. It
  lies unseen over the bottom or end edge of what is under it, so a click there
  did nothing, and a sideways touch swipe there clicked a button instead of
  scrolling the page around it. Clicks, touches and drag to scroll now reach
  what is under the bar. The last row of a combobox dropdown had the same dead
  strip.
- **Data grid row highlight ends at the last column (#1449).** In a grid wider
  than its columns, a selected, hovered or alternate row painted its fill on
  past the last column to the grid's edge, with rounded corners there. The fill
  now ends at the last column's border and its corners are square, so it lines
  up with the grid lines. A click in the empty space past the last column (to
  its right, or to its left in a right-to-left layout) no longer selects the
  row.
- **SVG arcs with packed flags (`a1 1 0 00.5.5`) draw correctly (#1459).** An
  arc flag is one `0` or `1` and needs no separator. Before, the flag and the
  number after it were read as one value, so the arc and the values that
  followed it were wrong. Minified icons, such as the Docker icon from Simple
  Icons, drew as broken shapes. Both path parsers, for shapes and for
  `<textPath>`, are fixed. Two flags written as floats (`0.0 1.0`) are not valid
  SVG, but draw as before. A float for the sweep flag alone (`0 1.0`) is read as
  the SVG grammar says: sweep `1`, then `.0`. An incomplete arc draws nothing,
  and the command after it still runs.
- **Data grid lines between rows are one border thick (#1450).** Each row drew
  its own top and bottom line, so the line between two rows was twice as thick
  as the outer border and the lines between columns. Now rows overlap by one
  border width, as the cells of a row already did sideways, so each line is one
  border thick: between data rows, under the header and the filter row, and
  between frozen top rows. Both rows still paint the shared line, so with a
  see-through line color, as in the dark theme, it looks a little stronger than
  the outer border, the same as the lines between columns. A row therefore
  starts `RowHeight` less the border below the one above it, and a grid of n
  rows is that much shorter. A group header or status row starts its fill one
  border lower, and an expanded detail row is transparent over the grid
  background (it was a rounded fill), so the line above each shows. The filter
  row puts the top and bottom of `PaddingFilter` only inside its cells, so their
  lines meet the lines of the rows around it. The line under a frozen header or
  frozen top rows is still two borders thick while the body is scrolled to its
  top: rows scroll under that line, so it must stay.
- **Wheel scrolling no longer spills into the outer container at the end of a
  list (#1447).** A trackpad flick, its momentum tail or a fast wheel spin that
  reached the end of an inner list carried on into the enclosing scroll
  container, so the page moved under the pointer. Now the container that scrolls
  on the first event of a wheel stream keeps the whole stream, even at its end
  (the scroll latching of browsers and AppKit). A stream that starts on a list
  already at its end, a new gesture after a 150 ms pause, and a container with
  its own `OnMouseScroll` still chain to the parent. Touch panning is unchanged.
  A floating scrollable, such as the Combobox dropdown, or a `Float` card that
  holds a scroll list, also keeps a plain or Shift wheel at its end, so a popup
  never moves the page under it. The latch drops on `SetView`, when the pointer
  leaves the window or the latched container, when a popup or an `OnMouseScroll`
  handler comes under the pointer, on a Ctrl, Alt or Cmd wheel, when a touch pan
  starts, and when its container leaves the tree. `TestScroll` starts a new
  gesture on each call.
- **Menu radius and border come from the menu theme style (#1445).** The theme's
  menu radius fields were never read, so a menu took the container's radius and
  border. Now a popup or submenu pane takes the theme's small radius (4 px by
  default, was 6 px), and the menubar strip takes the medium radius. A
  `ContainerPatch` no longer reaches menus: use `MenuPatch`. A custom
  `ThemeCfg.Radius` that differs from `RadiusMedium` no longer rounds the
  menubar strip. `ContextMenuCfg.Radius` now rounds submenu panes too, not only
  the top pane.
- **Submenu arrows sit at the right edge and no longer wrap (#1443).** The `›`
  was part of the label text, so it followed the label and wrapped onto its own
  line when the label neared the submenu width. Now it is its own single-line
  text after a Fill spacer, in the same row as the label and shortcut hint.

- **A click outside the command palette closes it (#1440).** The backdrop was
  `FillFill`, but a float sizes to its content, so it was only as big as the
  card and a click elsewhere hit the window beneath. Now the backdrop is a
  window-sized float, a sibling of the card rather than its parent. A left click
  outside the card dismisses the palette and does not reach the widgets under
  it, and they show no hover while it is open. A right or middle click still
  reaches the widget under the backdrop and leaves the palette open, because the
  backdrop reacts to `OnClick`, which is left button only. The palette's outer
  container is now a zero-size wrapper, not the backdrop. The card and backdrop
  share `FloatZIndex`.
- **The command palette card opens at the palette's own place in the layout
  (#1440).** The card is anchored to a zero-size wrapper at the palette's slot,
  not to the top-left of the container that holds it. A palette that follows a
  fixed-width sibling in a row now opens beside that sibling, and one placed
  after a button opens under that button. A palette that was the first child of
  its container opens where it did before. Place the palette in the layout where
  the card should open.

- **Separators and rules keep one thickness at fractional scales (#1434,
  #1436).** Two faults made 1 px lines uneven at scales such as 1.25, 1.3 or
  1.5. On the web, the canvas backing store was a truncated number of device
  pixels, but its CSS box was the full viewport, so the browser stretched the
  frame. The CSS box is now sized from the backing store. On all backends, a
  line was 1 or 2 device pixels thick by position. Layout now gives a line a
  width of whole device pixels, so it has one thickness everywhere and the boxes
  beside it meet it with no seam. At 1.25, a 1 px line takes 0.8 logical px, so
  content after it moves by a fraction of a pixel. Scales 1 and 2 do not change.
  This applies to `Separator`, table and data grid borders, rules and frozen
  edges, and the input group, segmented control and dock tab dividers. The new
  `ContainerCfg.SnapAsRule` and `RectangleCfg.SnapAsRule` fields, of the new
  type `SnapRule`, do the same for your own lines and borders: set
  `SnapRuleBoth` on a thin `Rectangle` that you use as a line. A custom backend
  must set `Window.BackingScale` and call `InvalidateLayout` when the value
  changes. The Android backend now sets `Window.BackingScale`; it did not
  before. The web backend no longer widens a border under 1 logical px to 1 px;
  it draws it as the other backends do.
- **Focus shows on a colored button and a selected radio (#1430).** The focus
  border has the same color as an accent fill, so it did not show on it. Now
  each focused button has a 1 px ring inside its edge, in its label color. This
  includes widgets that are made of buttons, such as tabs and date picker cells.
  The ring stays inside the button, so a parent that only touches the button
  does not cut it. The circle of a focused radio has a 2 px ring outside it,
  with a gap. A parent clip can cut that one. The new fields
  `ThemeCfg.SizeFocusRing` and `ThemeCfg.SizeFocusRingGap` set the width and the
  gap. A set width applies to both controls, and 0 turns the ring off. The gap
  is 2 when unset.
- **Web filter and blur effects are the same size as on the soft backend
  (#1422).** Canvas `filter: blur()` is in bitmap pixels and ignores the canvas
  transform. The web backend passed `BlurRadius` unscaled. A filter was half
  size at dpi 2, a `RenderBlur` was two times too wide at dpi 1, and neither
  followed a view zoom. Now both are scaled by `dpiScale` and the view zoom.
- **A frameless window on Windows opens at its requested size with no cropped
  content (#1424).** A resizable `DecorationNone` window (except a transparent
  one on the CPU renderer) started with a resize border around its client area,
  and kept it until the first maximize or minimize. A report on Windows 11 26H2
  showed its content cropped at the top and right until then. Now the client
  area is the whole window from the start, at `Width` × `Height`, on GL and on
  the CPU renderer.
- **Web: focus ring no longer paints a black box behind fill-less controls
  (#1419).** Before, the web backend drew a shadow by filling its caster with
  opaque black and relied on a background drawn next to cover it. Radio, Toggle,
  Switch, Tree rows and Slider have no background, so the black fill showed
  inside the focus ring on light themes. Now the backend clips the caster out of
  the shadow and draws a blurred shadow's source off-screen. This matches the
  Metal, GL, Android and software backends, which cut the caster out of the
  shadow (`alpha_clip` / caster cut-out). Only the glow is visible. A caster
  with a translucent fill also loses the shadow under it, as on those backends.

- **A Linux app installed with `buildapp`'s `install.sh` shows in the app menu
  (#1412).** Before, the installed `.desktop` entry named the program without a
  path. GNOME looks that name up in the session's PATH and hides the entry when
  it is not there, which happens after a first install into `~/.local`: Debian
  adds `~/.local/bin` to PATH only if it existed at login. Now `install.sh`
  writes the full installed path into the entry, quoted for the menu, and
  resolves a relative prefix first. A prefix with `%` keeps the bare name and
  prints a note, because GLib cannot find a program whose path holds `%`. The
  entry inside the archive is unchanged.
- **A data grid builds the rows its arranged body shows (#1406).** Before, a
  grid with `Height` or `MaxHeight` and the default `FillFill` sizing filled its
  parent but built rows for `Height` only, so the lower part was blank. Now row
  virtualization, keyboard scrolling, and jump to row use the arranged height of
  the scroll body. For a grid with `Height` or `MaxHeight` that value is at most
  the window height, or the largest of `Height`, `MaxHeight`, and `MinHeight` if
  that is more. A fill grid with neither is now virtualized too, from its second
  frame. A grid with `Fit` height still uses `Height`.
- **A card dropped in the solitaire example lands on the column under the
  card.** Before, the cursor had to be over the column. The board also no longer
  draws off its drop targets because of default padding.

- **A large window reuses its per-frame buffers.** The frame pools and arenas
  released memory when they passed a fixed cap, even when the last frame used
  all of it. A window past a cap, for example one with more than 512 buttons,
  allocated those buffers again on every frame. A pool now releases memory only
  when the last frame used less than a quarter of it. In a headless run of
  `examples/benchmark` with 5000 widgets, allocations per frame fell by 45% to
  68%. A pooled wrap row also no longer allocates a `Shape` on the heap.

- **An X11 app picks up an input method that starts after it (#1570).** Before,
  starting the app with no input method reachable (an autostart slower than the
  app, or a daemon started later) left keys going in as raw keysyms for the life
  of the app: CJK and compose input never worked until a restart. Now the client
  redials in the background on focus-in and key presses, rate-limited like a
  reconnect (one dial per backoff, doubling from 1s to 30s), so input reaches a
  method that appears once a later focus-in or key press picks it up. A method
  that refused the context still gives no client, as before.

## [v0.101.0] - 2026-12-01

### Added

- **Mahjong Solitaire example (`examples/mahjong`).** A complete game: 144 tiles
  on Turtle, Fortress and Pyramid layouts, with hints, undo, restart, a shuffle
  assist when no moves remain, a clock and keyboard shortcuts. Every deal can be
  cleared. The rules are in a separate `engine` package that does not import
  go-gui, and layouts are data. The tile art is one SVG atlas of `<symbol>`
  elements, built by a generator from the public-domain (CC0) FluffyStuff tiles
  plus eight new flower and season faces. It shows how to draw a large stacked
  board with `Canvas`, render SVG symbols with `<use>`, build a new board tile
  by tile, fade removed tiles with `Opacity`, and celebrate a win with fireworks
  drawn on a `DrawCanvas`.

- **Locale strings for the in-window file browser (#1385).** `Locale` has 19 new
  fields: `StrFileName`, `StrFolder`, `StrFilterOrPath`, `StrHome`,
  `StrSortName`, `StrSortDate`, `StrSortSize`, `StrSortAscending`,
  `StrSortDescending`, `StrShowHidden`, `StrAllFiles`, `StrRefresh`,
  `StrEmptyFolder`, `StrNoFolders`, `StrNoMatches`, `StrNoMatchingFiles`,
  `StrReplaceFile`, `StrBadFileName` and `StrNotAFolder`. Bundles set them with
  the snake-case keys (`file_name`, `replace_file`, …). The ten bundled locales
  translate all of them. Before, the browser's overwrite question and its two
  errors were English in every locale. `StrReplaceFile` and `StrNotAFolder` are
  `fmt` formats with one `%s`. An app `Locale` that leaves a browser field empty
  (one built before this release) gets the en-US text for it, so the browser
  never shows a blank label or a broken format.
- **Hold-to-action button (`ButtonCfg.HoldDuration`) (#1397).** Set
  `HoldDuration` on a button and `OnClick` fires only after the user presses and
  holds for that long. The button fills from left to right while it is held, and
  the action fires when the fill reaches the right edge. Use it for a
  destructive action (delete, wipe, revoke) that a click makes too easy and a
  confirm dialog makes too heavy. Releasing early, moving the pointer off the
  button, or losing focus cancels the hold: nothing fires and the fill drains
  back in about 150 ms. Holding Space on a focused button works the same way,
  and Enter does nothing. A screen reader's press action fires `OnClick` at
  once, because it cannot hold. The fill is the pressed color moved one
  lightness step, so every variant, theme and caller color works. The click
  sound plays on completion. Zero keeps today's button. A `Disabled` or
  `Loading` button never starts a hold. One hold runs per window. See
  `examples/hold_button`.

### Changed

- **Scrolling a long column is faster: anonymous text is cached and offscreen
  children are skipped (#1389).** A `Text` with no `ID` and up to
  `textChunkBytes` of text now keeps its shaped block between frames, keyed by
  its content, width, style and mode. Before, each frame shaped every such
  paragraph again, even if the text did not change or the view built a new
  string each frame. Longer text keeps the key by string pointer. A block that
  no view pass uses for two passes is dropped. A scroll container that clips now
  skips children that are fully outside its viewport, so they no longer emit an
  empty `Clip` pair. A child is never skipped if it is a float, has a transform,
  a quarter turn or a color filter, or draws over its siblings. It is also kept
  if its shadow, blur or ink, or any descendant, can paint into view. A
  render-only frame never skips a child, because `AmendLayout` can move one into
  view. On a 400-row column of 600-byte wrapped paragraphs, one scroll frame
  went from 60 ms and 42 MB to 0.5 ms and 142 KB. Approach by @akaenner.

- **macOS: wake requests from other goroutines coalesce (#1387).** The Metal
  backend now sends at most one wake to the main queue at a time. Scroll and
  animation wakes that come before the main thread serves the pending one do
  nothing, because that one wake already starts the next frame. Before, each
  call put one more dispatch on the main queue and posted one more empty event,
  so fast wakes could fill the queue. A wake that comes after the pending one
  runs sends a new one, so no wake is lost. Approach by @akaenner.

- **The in-window file browser has breadcrumbs, places, a filter box, sorting
  and file details (#1385).** `InWindowOpenDialog`, `InWindowSaveDialog`,
  `InWindowFolderDialog` and the native-picker fallback show the new browser. At
  the top is a row of places: Home, Desktop, Downloads, Documents, Movies or
  Videos, the volumes in `/Volumes` on macOS and the drives on Windows. The path
  bar is now a breadcrumb trail (`~` for the home folder) under the list, with a
  Refresh button at its end. The text field filters the folder as you type. Text
  that starts with `/`, `~`, `./`, `../` or a drive goes to that path on Enter,
  and in open mode a path to a file accepts it. A row of pill buttons sorts by
  name, date or size (a second click on the active key flips the order), shows
  dotfiles (`Hidden`, or Cmd/Ctrl+Shift+.). At its right end a file type select
  picks one of the app's filters or "All files". The active place, sort key and
  toggle take the accent fill; the others use the quieter secondary text. The
  list has the theme's list fill and border, and each row is taller and shows an
  icon, the size and the date. An empty list says why: empty folder, no folders
  (folder mode), no matches, or no files of the filter's type. Escape clears a
  typed filter before it closes the dialog, and Cmd/Ctrl+Up on the list goes to
  the parent folder. The dialog is 600 px wide (was 480). The only new API is
  the `Locale` strings above.
- **Bump go-glyph v1.30.0 to v1.31.0 and regexp2 v2.13.3 to v2.14.0 (#1398).**
  Text shaping and glyph rasterization come from the new go-glyph; regexp2 is
  pulled in by chroma for code highlighting. The public API does not change.

### Fixed

- **Date picker roller and slider wheel move one step per detent (#1396).** The
  wheel handler stepped one item for every scroll event. A trackpad, a
  smooth-scroll mouse or a mouse utility sends many small events per notch, so
  the drum ran several items. An event with no vertical delta also moved the
  drum forward. Now a discrete wheel moves one item per event, and precise
  deltas add up: one notch (3 lines) is one item. A change of direction drops
  the carried remainder, and a momentum burst gives at most one item per event.
  An event with no vertical delta does nothing. `Slider` uses the same rule: a
  precise source no longer moves it several `Step`s per notch.

- **`WithTooltip` no longer moves or grows the view it wraps (#1381).** Its
  wrapper set no padding or spacing, so the theme's default container padding
  applied: 14 px on each side in the default theme. A view that got a tooltip
  moved and grew, and in a list with a fixed row height it was pushed down and
  cut off. The wrapper now adds no room. A layout that relied on those 14 px
  shrinks. To keep them, put the wrapped view in a container with that padding
  inside `Content`. Padding on the wrapped view itself does not work for a
  fixed-size view: it stays the same size, and its content gets less room.
- **Smooth wheel scrolling and flings no longer judder (#1388).** The background
  animation tick stepped the ease on its own clock, and the next frame showed
  the result. The tick's phase beat against the display's vsync, which showed as
  judder on 60 Hz and 120 Hz displays, and the first step of an ease came one
  frame late. Now each frame steps the ease at its start, by the real time since
  the last step, before the frame builds. The background tick does nothing while
  frames run. It steps again when no frame has run for 100 ms, for example in a
  hidden window, so an ease never stalls. `TestStep` runs the same path.
  Approach by @akaenner.
- **Web: trackpad scrolling follows the fingers (#1386).** The web backend sent
  every wheel event as a notched mouse wheel. A trackpad or precision touchpad
  already has OS smoothing and momentum, so the gui wheel easing ran a second
  time, and scrolling felt slow and late. The backend now sets `ScrollPrecise`
  for these devices, and they scroll at once. A mouse wheel is still eased. The
  test uses `deltaMode`, the legacy `wheelDelta` (Chromium and WebKit count it
  in 120 per tick; Chromium divides it by `devicePixelRatio`, so the backend
  multiplies it back) and, when neither decides, the size of the delta in device
  pixels. A notch at 125% or 150% scaling is therefore not taken for a trackpad.
  On macOS `wheelDelta` has the same ratio for both devices, so a delta of whole
  lines (40 CSS px each) is taken as a mouse notch. The result is decided once
  per gesture, so a fast wheel spin does not change path part of the way
  through. A trackpad moves as far as before: 17.7 CSS px a line, not the 0.075
  lines a point of macOS and Wayland. A Firefox mouse wheel now moves exactly 3
  lines a notch, as `Event.ScrollY` documents. The backend reads `deltaMode`
  first, and Firefox then reports a mouse wheel in lines, not in pixels divided
  by 17.7. Before, a notch moved a distance that depended on Firefox's line
  height. Approach and first heuristic by @akaenner (#1383).
- **macOS: windows keep drawing while a menu or modal dialog gets fast events
  (#1392).** The frame pump that draws windows during a nested run loop armed a
  new 60 Hz timer each time the nested mode started and removed it each time the
  mode ended. AppKit runs the mode once per event, so with events coming faster
  than 60 a second (a mouse moving over an open menu) each run ended before the
  timer fired, and no window drew until the events stopped. The timer now stays
  armed until the default mode runs again. Also, the opt-in main-thread test
  suite of the Metal backend passes again: its wake-leak check now warms up
  before it measures, so the one-time growth of the malloc caches is not taken
  for a leak.

## [v0.100.1] - 2026-11-27

### Fixed

- **A DataGrid with a pager or the CRUD toolbar fits a narrow parent (#1368).**
  The pager and the toolbar were plain rows of single-line texts and fixed-width
  buttons, so the grid could not be narrower than the row. In a narrow parent,
  such as a phone screen, the grid stuck out past the parent's end, and the
  vertical scrollbar and the end of the bar could not be reached. The width also
  changed with the text: one added row changed the status to "Draft 1 Dirty 1
  Delete 0" and made the grid wider. Now the grid takes its parent's width, and
  each bar scrolls sideways when its content does not fit. Scroll with the wheel
  or the trackpad. The bar's scrollbar shows under the pointer. Keyboard focus
  does not yet scroll a hidden button of the bar into view.
- **Tabs reorder and take arrow keys correctly under right-to-left (#1359).** In
  a `TabControl` with `Reorderable: true` under an RTL locale, a tab dragged
  past its neighbours did not move. The drop slot was found as if the tabs ran
  left to right. Now the tab lands where the pointer is, as under LTR. During a
  drag the floating copy of the tab was drawn on the opposite side of the strip,
  because its position was mirrored. It now stays under the pointer. This also
  applies to the floating row in a reorderable `ListBox` and `Tree`. The arrow
  keys now go the way they point: under RTL, Left selects the tab to the left,
  which is the next one, and Alt+Left moves the tab to the left. This also
  applies to `SegmentedControl`. Up, Down, Home and End keep reading order. A
  window resize during a drag now cancels the drag, in either direction. A drag
  records the tab positions when it starts, and a resize moves them, so the drop
  slot and the floating tab would no longer follow the pointer.
- **The End caret on a soft-wrapped right-to-left line is on the correct edge
  (#1371).** Press End on a wrapped Hebrew line and the caret now goes after the
  last letter, at the left edge of the line. Before, it went to the right edge,
  where the line starts. The caret comes from go-glyph
  `Layout.LineEndCursorPos`.
- **A Canvas child sits at its own X under every alignment and text direction
  (#1358).** A `Canvas` added its horizontal alignment to each child's X, so
  each child moved right by its own share of the free space. Children of
  different widths moved by different amounts. Under a right-to-left locale the
  default alignment resolves to the right, so this happened with no `HAlign`
  set: in `examples/2048` most tiles were drawn outside the board. The scroll
  range and the `Fit` size did not count the shift. Now `HAlign` has no effect
  on a Canvas, as `VAlign` already had none. Under RTL a Canvas also took its
  left inset from `Padding.Right`, as a column does. It now uses `Padding.Left`,
  so its children use left-to-right coordinates, as its scroll offset already
  did. An app that set `HAlign: gui.HAlignLeft` on a Canvas to work around this
  can remove it.

### Changed

- go-glyph v1.30.0.
- **iOS draws with the macOS Metal renderer (#1342).** The iOS backend's own cgo
  renderer (`metal_darwin.m`) and its copy of the draw code are gone. iOS now
  uses the purego renderer that macOS uses, so a renderer fix lands on both at
  once. On the simulator a frame takes about a third of the main-thread time it
  did, and the draw path makes no allocations (121 a frame before), because the
  frame no longer waits for the GPU to schedule it. Keychain and locale on iOS
  use the macOS purego code too. The iOS package API does not change, and an iOS
  build still needs `CGO_ENABLED=1`: purego needs cgo on iOS, and the UIKit
  shell stays cgo.
- **Bump indirect Go dependencies (regexp2, mewkiz/pkg).**
  `github.com/dlclark/regexp2/v2` goes from v2.13.2 to v2.13.3 (pulled in by
  chroma for code highlighting) and `github.com/mewkiz/pkg` to its latest commit
  (pulled in by beep's FLAC decoder). The public API does not change.
- **CI uses `actions/checkout@v7` and `actions/setup-go@v7`.** The workflows and
  the shared setup action track the new major versions; no workflow input
  changes.

## Older releases

All published releases are in [CHANGELOG-archive.md](CHANGELOG-archive.md).
