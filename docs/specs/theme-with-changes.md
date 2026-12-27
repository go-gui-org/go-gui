# One setter for all theme settings

Status: **spike, not decided**. Branch `spike/theme-with-changes`. No issue yet.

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

Only the settings are stored. The styles are always calculated from them.

```go
big := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
	c.SizeBorder = 3
	c.Button.Radius = gui.RadiusPx(2)
	c.Input.SizeBorder = gui.BorderThin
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
- **Nothing to undo.** Fresh styles hold no leftovers, so the undo lists, the
  replay after a rebuild and `restoreCfg` are gone.
- **No new lock.** Only the caller sees the copy, and a finished theme never
  changes. `SetTheme` keeps its rule: call it on the frame thread, or through
  `QueueCommand` from another goroutine.

## What is new

`Theme.WithChanges`, the types `WidgetShape` and `MenuShape`, and eight settings
in `ThemeCfg`: `Button`, `Input`, `Select`, `Dialog`, `Container`, `Menu`,
`BordersOff` and `PaddingOff`.

`WithBorders`, `WithPadding`, `AdjustFontSize`, `WithColors` and `With(patch)`
still exist, as short wrappers around `WithChanges`.

## Results

Nine built-in themes, each with 28 combinations of the old functions, were built
on `main` and on this branch and compared value by value. Of 630,308 values,
1,164 differ. They have two causes:

| Difference                                                                          | `main`                      | Spike             |
| ----------------------------------------------------------------------------------- | --------------------------- | ----------------- |
| A recolor, then a rebuild                                                           | part of the recolor is lost | the recolor stays |
| `WithPadding(false)`, then `(true)`, with `WithBorders(false)` before or in between | borders stay off            | borders come back |

The built-in themes have the default border width, so the comparison does not
show a third change: `WithBorders(true)` now keeps a width of 3.

No widget golden changed. go-charts, go-edit, go-kite, go-map, go-term, go-video
and go-speedtest compile against the branch without edits. Their tests were not
run.

| Time per call | `main`   | Spike    |
| ------------- | -------- | -------- |
| `With(patch)` | 0.007 ms | 0.053 ms |
| `WithBorders` | 0.055 ms | 0.053 ms |
| `WithColors`  | 0.076 ms | 0.068 ms |

`With(patch)` is slower because it now builds the whole theme. Most of a build
is contrast checks. It runs when a theme is made, not on every frame, but a new
theme per widget per frame would be a mistake.

The theme code is about 530 lines shorter.

## Behavior that changes

1. **`Theme.Cfg` holds the stated settings.** After `WithBorders(false)`,
   `theme.Cfg.SizeBorder` is still 1, and `theme.SizeBorder` is 0. Code that
   wants the value in use must read the theme, not `Cfg`. One place in the data
   grid needed this change.
2. **Edits of a finished theme are not kept.** `theme.TextStyleLink.Color = c`
   survived `WithColors` and `With` before, but not `WithBorders`. Now none of
   them keeps it. The text colors for links, errors, warnings and success have
   no setting yet, so an app cannot state them another way.
3. **`Ext[ButtonPatch](theme)` finds nothing.** The patch is in
   `theme.Cfg.Button`.

Three tests checked that such hand edits survive `WithColors`. The spike removes
those checks. The other changed tests read `Theme` instead of `Cfg`, compare
contents instead of pointers, or state a setting instead of editing a style.

## Open questions

1. **Per-widget settings in `ThemeCfg`.** #754 and #755 decided against them.
   This adds one field per widget class, not one per property. Is that fine?
2. **Colors follow a simpler rule in `WithChanges`:** a stated color stays, an
   unset one follows. `WithColors` also moves a stated color that equals its
   source. So on `ThemeDark`, `WithColors` with a new `ColorSelect` moves the
   accent too, and `WithChanges` does not. Keep both rules?
3. **Borders after `WithPadding(true)`:** is it fine that they come back?
4. **Text colors** for links, errors, warnings and success: add settings?
5. **The old functions:** keep them as shortcuts, or deprecate `With` and its
   six patch types?

## Missing for a pull request

An issue, the `CHANGELOG.md` entry, `docs/theme-tokens.md`, the wiki page
Theming, and the specs `per-widget-theme-overrides.md` and `spacing-roles.md`,
which still describe the old way.

## Rejected Approaches

- **One theme changed in place behind a lock.** Every read while scrolling would
  take the lock, and a frame could be drawn with half of the changes.
- **A builder with `Build()`.** The builder can leave the function and be
  shared, and `Build` can be forgotten.
- **`With(a, b, c…)` with one type per kind of setting.** It keeps the many
  types, and the order of the arguments matters.
- **Keep the finished styles and undo changes.** That is `main` today. Each new
  style field has to record its old value, and a plain assignment breaks it
  silently.
