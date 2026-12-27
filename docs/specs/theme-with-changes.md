# One setter for all theme settings

Status: **spike, not decided**. Branch `spike/theme-with-changes`. No issue yet.

## In short

An app could change a theme in five ways: `WithColors`, `WithBorders`,
`WithPadding`, `AdjustFontSize` and `With(…Patch)`. They were added one after
another for separate needs, and each one stored its change differently, so a
later call could undo part of an earlier one. Now there is one way: a theme is
calculated from its settings, and `WithChanges` changes those settings.

**Before:** the order of the calls matters.

```go
th := gui.ThemeDark.WithColors(gui.ColorOverrides{ColorSelect: green})
th = th.WithBorders(false)             // primary buttons are blue again
th, err := th.AdjustFontSize(2, 8, 30) // and an error to check
th = th.With(gui.ButtonPatch{Radius: gui.RadiusPx(2)})
```

**After:** one call, in any order, and nothing gets lost.

```go
th := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
	c.ColorAccent = green
	c.SizeBorder = 0
	c.TextStyleDef.Size += 2
	c.Button.Radius = gui.RadiusPx(2)
})
```

## The problem

A theme holds the truth in up to four places: its settings (`Cfg`), the finished
styles that widgets read, the patches with their undo lists (`ext`), and the
settings from before `WithPadding(false)` (`restoreCfg`). They can drift apart,
and they did:

- **#1703:** a replaced patch left old values in the styles. The fix added the
  undo lists.
- **A recolor gets lost.** `WithColors` changes the styles, but only part of the
  settings. On `main`,
  `theme.WithColors(ColorOverrides{ColorSelect: c}).WithBorders(true)` loses
  part of the new color in every built-in theme.
- **A border width gets lost.** On a theme with a 3 px border,
  `WithBorders(true)` gives 1 px, because it always sets the default.

## The idea

Only the settings are stored. The styles are always calculated from them, and
there is one way to change a setting:

```go
big := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
	c.SizeBorder = 0                    // no borders
	c.TextStyleDef.Size = 16            // scales all text
	c.ColorAccent = gui.RGB(0, 150, 90) // selection and focus follow
	c.Button.Radius = gui.RadiusPx(2)   // buttons only
})
gui.SetTheme(big) // only now does the screen change
```

```
ThemeDark (never changes)
   │ 1. copy the settings, and what they point at (shadows, text style)
   ▼
private copy  ◄── 2. the function changes as many settings as it likes
   │ 3. ThemeMaker builds all styles once
   ▼
new theme (never changes)
   │ 4. SetTheme installs it, as before
   ▼
window
```

- **Several changes, one build.** All changes in one call make one theme.
- **What you do not change stays.** The new theme starts as a copy of the old
  one, so borders that are off stay off.
- **Nothing to undo.** Fresh styles hold no leftovers, so the undo lists, the
  replay after a rebuild and `restoreCfg` are gone.
- **No new lock.** Only the caller sees the copy, and a finished theme never
  changes. `SetTheme` keeps its rule: call it on the frame thread, or through
  `QueueCommand` from another goroutine.

## What is new, what is gone

New: `Theme.WithChanges`; six settings in `ThemeCfg` for one kind of widget each
(`Button`, `Input`, `Select`, `Dialog`, `Container`, `Menu`) with their types
`WidgetShape` and `MenuShape`; and the settings for sizes in the next section.

Gone:

| Before                                 | Now, inside `WithChanges`                     |
| -------------------------------------- | --------------------------------------------- |
| `WithBorders(false)`                   | `c.SizeBorder = 0`                            |
| `WithBorders(true)`                    | `c.SizeBorder = 1`, already the default       |
| `WithPadding(false)`                   | `c.Padding = PaddingNone`, `c.SizeBorder = 0` |
| `WithPadding(true)`                    | use the theme from before                     |
| `AdjustFontSize(1, min, max)`          | `c.TextStyleDef.Size++`, with your own limits |
| `WithColors(ColorOverrides{…})`        | `c.ColorAccent = …`, `c.ColorBorder = …`      |
| `With(ButtonPatch{…})` and five others | `c.Button = WidgetShape{…}`                   |

`WithPadding(false)` also cleared the padding of buttons and all corner radii.
An app that wants that sets `c.Button.Padding` and `c.Radius` too.

## One value per size

Each size used to have several settings: `Padding`, `PaddingSmall`,
`PaddingMedium` and `PaddingLarge`, for example. Setting `Padding` alone moved
some widgets and not others. Now a theme states one value, and the other steps
are always calculated from it:

```
c.Padding = PadAll(14)          c.Padding = PaddingNone

  small   14 × 3/7   =  6         small   0
  medium  14         = 14         medium  0
  large   14 × 11/7  = 22         large   0
```

| Size    | The one value         | Other steps, by default             | To change the steps |
| ------- | --------------------- | ----------------------------------- | ------------------- |
| Padding | `c.Padding`           | × 3/7, × 11/7                       | `c.PaddingSteps`    |
| Corners | `c.Radius`            | × 2/3, × 2                          | `c.RadiusSteps`     |
| Gaps    | `c.Spacing`           | × 1/7, × 3/7, × 2                   | `c.SpacingSteps`    |
| Text    | `c.TextStyleDef.Size` | −4, −3, −2, +3, +8, never below 6px | `c.TextSteps`       |

- Padding, corners and gaps are multiplied and rounded to whole pixels, so 0
  turns off every step.
- Text is added, not multiplied. That keeps text sizes on whole pixels, where
  text is sharpest.
- A theme can choose its own steps. The Windows theme does, for its corners:
  `c.RadiusSteps = Steps{Small: 0.5, Large: 2}` gives 2, 4 and 8.
- A theme that states no steps gets the default ones.

Buttons and input fields have their own padding, because it sets the height of a
row of controls: `c.Button.Padding` and `c.Input.Padding`. `c.Input.Padding`
also applies to Select, Combobox and the number and date fields.

This removes 19 settings from `ThemeCfg` and adds five:

| Removed                                                         | Use instead                       |
| --------------------------------------------------------------- | --------------------------------- |
| `PaddingSmall`, `PaddingMedium`, `PaddingLarge`                 | `Padding`, `PaddingSteps`         |
| `RadiusSmall`, `RadiusMedium`, `RadiusLarge`                    | `Radius`, `RadiusSteps`           |
| `SpacingTight`, `SpacingSmall`, `SpacingMedium`, `SpacingLarge` | `Spacing`, `SpacingSteps`         |
| `SizeTextTiny` … `SizeTextXLarge` (six)                         | `TextStyleDef.Size`, `TextSteps`  |
| `PaddingButton`, `PaddingField`                                 | `Button.Padding`, `Input.Padding` |
| `FillBorder`                                                    | nothing: no code read it          |

Reading does not change. `theme.PaddingSmall`, `theme.SizeTextLarge`,
`theme.PaddingButton` and the others are still there and hold the calculated
values.

## One rule for derived settings

An unset setting follows the one it derives from. A stated setting stays.

The built-in themes state one accent color and one text size and leave the rest
unset. Two changes made this true for all nine:

- The GNOME, macOS and Windows themes stated their accent in `ColorSelect`. They
  now state it in `ColorAccent`, like the others.
- They all repeated the text sizes that follow from the body size anyway. They
  no longer do.

Both leave every built-in theme as it was.

## Results

Nine built-in themes, each with 13 combinations of changes, were built on `main`
with the old functions and on this branch with `WithChanges`, and compared value
by value. Of 292,643 values, 36 differ, all in one setting: button padding now
also shows in `theme.PaddingButton`, which on `main` kept the old number. No
widget golden changed.

Recoloring and then changing something else keeps the color. On `main` it was
partly lost.

One `WithChanges` call takes about 0.05 ms. On `main`, `With(patch)` took 0.007
ms because it did not build the theme. Most of a build is contrast checks. It
runs when a theme is made, not on every frame, but a new theme per widget per
frame would be a mistake.

The library code is about 900 lines shorter.

## Behavior that changes

1. **Code that calls the old functions no longer compiles.** In the siblings
   these are 13 calls in go-charts, go-edit, go-kite, go-map and go-term. Almost
   all are `ThemeDark.WithBorders(true)`, which can become `ThemeDark`. One more
   line in a go-term example reads `DefaultDialogStyle`.
2. **`ColorSelect` alone moves the selection, not the accent.** `WithColors`
   moved both while they were equal. To recolor a theme, set `ColorAccent`.
3. **Edits of a finished theme are not kept.** `theme.TextStyleLink.Color = c`
   survived `WithColors` and `With` before, but not `WithBorders`. The text
   colors for links, errors, warnings and success now have settings for this:
   `ColorTextLink`, `ColorTextError`, `ColorTextWarning` and `ColorTextSuccess`.
   A stated color is used exactly; unset, the text follows the fill color.
4. **`Ext[ButtonPatch](theme)`** is gone with the patches. The value is in
   `theme.Cfg.Button`.
5. **Six widgets now follow the padding of the theme:** the command palette, the
   theme picker, the date roller, the list of a Select, the rows of the file
   browser and the column chooser of the data grid. They used fixed sizes
   before, in every theme.
6. **`c.Padding` moves every container padding**, and `c.Radius` every corner. A
   theme that stated only one of the old steps states the steps now.
7. **An app can no longer write the current widget styles.** `DefaultTextStyle`,
   `DefaultScrollbarStyle`, `DefaultDialogStyle` and `DefaultDataGridStyle` are
   private. A value written there was lost at the next theme change. To read the
   first three, use `CurrentTheme()`; the data grid is in its own package and
   reads `CurrentDataGridStyle()`. A few values never had a theme setting, such
   as the width of a dialog or the color of every second grid row. They are set
   on the widget's `Cfg`.
8. **The old functions go in one release.** They are not deprecated first: then
   two ways to change a theme would exist side by side, with rules for how they
   mix.
9. **An old theme file of the showcase can change.** A theme has one factor per
   step, so some old files cannot keep every size, for example a medium step
   that differs from the base. The showcase then tells the user to adjust and
   save the theme again.

Three examples look different, because `WithPadding(false)` had also squeezed
buttons and squared corners: `time_travel` has normal buttons again, and
`blur_demo` and `shadow_demo` show the rounded corners that their code asks for.

## Open questions

1. **Per-widget settings in `ThemeCfg`.** #754 rejected one field per property,
   such as `ButtonRadius`: the number of fields would grow with every widget,
   and #755 already found the struct too large to learn. This adds one field per
   widget class, six in all. `ThemeCfg` has 71 fields with them, four fewer than
   before, because each size now has one value. Is that fine?
2. **Groups in `ThemeCfg`.** #755 wants to group the fields (colors, text,
   sizes) once a release breaks `ThemeCfg` for another reason. This change does.
   Do it now, or keep the struct flat?

## Missing for a pull request

An issue (its number also goes into the `CHANGELOG.md` entries), the wiki pages
Theming (which also needs an example for `ThemeRegister`) and Getting Started,
new screenshots for the three examples, the sibling changes, and the specs
`per-widget-theme-overrides.md`, `spacing-roles.md` and `visual-refresh.md`,
which still describe the old way.

## Rejected Approaches

- **Keeping the old functions as shortcuts.** This was the first version of the
  spike (commit `7ae16f9d`). Two ways to change the same setting need rules for
  how they mix: `WithPadding(true)` brought back borders that
  `WithBorders(false)` had turned off.
- **Keeping a setting for each step** next to the base value. A step that is
  stated once no longer follows the base, so turning padding off needed three
  settings, and a widget that used the one you forgot kept its padding.
- **A function that calculates the steps.** Settings that are plain values can
  be compared, printed and saved in a theme file. A function cannot.
- **Making every field of `Theme` private.** An app can still change a field on
  its own copy of a finished theme, and the next `WithChanges` drops it. Closing
  that would turn about 100 fields that apps read into functions.
- **A full text style for links and status lines.** It would be a second way to
  set a text size. Only the color was missing.
- **Factors for text.** A theme with 15 px text would get sizes like 18.2 px, or
  uneven steps after rounding.
- **On/off switches in the settings** (`BordersOff`, `PaddingOff`). They hide
  other settings, so `c.SizeBorder = 3` could do nothing.
- **One theme changed in place behind a lock.** Every read while scrolling would
  take the lock, and a frame could be drawn with half of the changes.
- **A builder with `Build()`.** The builder can leave the function and be
  shared, and `Build` can be forgotten.
- **`With(a, b, c…)` with one type per kind of setting.** It keeps the many
  types, and the order of the arguments matters.
- **Keep the finished styles and undo changes.** That is `main` today. Each new
  style field has to record its old value, and a plain assignment breaks it
  silently.
