# Theme tokens

Issue #755. `ThemeCfg` holds 71 fields in one flat struct. This file maps each
field to its group. The struct stays flat. The groups below are the map.

`ThemeCfg` is the input to `ThemeMaker`. Zero means default, except where the
field doc names zero as a valid choice (`SizeBorder`, `SizeFieldMinWidth`,
`SizeScrollbarGap`, `SizeScrollbarGapEnd`, `SizeFocusRing`, `SizeFocusRingGap`,
`ToastAnchor`). `Color`, `Padding`, `Sizing`, `Spacing`, `Radius` and `Border`
flag themselves. Use the constructors or roles for them.

## Type

Base text style, font families, and the size ladder.

- `TextStyleDef` — base text style. All derived text roles fall back to it.
- `MonoFontFamily` — font family for code and mono text.
- `IconFontFamily` — font family for themed icon styles. Empty falls back to
  `IconFontName`.
- `TextSteps` — how far the other text sizes are from `TextStyleDef.Size`, the
  body size. They are added to it. Default: −4, −3, −2, +3, +8.

## Shape

Border width and corner radius.

- `SizeBorder` — border width. Zero is a valid choice (no border).
- `Radius` — corner radius, and the medium step. Zero makes every corner square.
- `RadiusSteps` — factors of the small and the large step. Default: 2/3 and 2.
  The large step is the top tier for floating surfaces (dialogs, dropdowns,
  popovers). Cfg fields take it as the `RadiusLarge` role, which resolves to the
  active theme's step at build time.

## Spacing

Padding is the space inside things. Spacing is the gap between things. Each has
one value, the medium step; the other steps are the value times a factor,
rounded to whole pixels. Read a step from `Theme` (`theme.PaddingSmall`,
`theme.SpacingLarge`).

- `Padding` — space inside containers, dialogs and menus. Buttons and input
  fields have their own, below.
- `PaddingSteps` — factors of the small and the large step. Default: 3/7 and
  11/7, which makes 6 and 22 from 14.
- `Spacing` — the gap.
- `SpacingSteps` — factors of the tight, small and large step. Default: 1/7, 3/7
  and 2, which makes 2, 6 and 28 from 14.
- `SizeFieldMinWidth` — minimum width floor for a text-bearing form control.

## One kind of widget

Each of these changes the padding, border and radius of one kind of widget. What
you leave unset follows the values above.

- `Button` — all four button variants. `Theme.PaddingButton` is its padding. At
  body size it gives the same height as an input.
- `Input` — text inputs. Its padding also applies to the other fields that hold
  text, and sets their height. `Theme.PaddingField` is that padding.
- `Select` — select dropdowns. It overrides the padding of `Input`.
- `Dialog`, `Container`, `Menu` — dialogs, containers and all menus. `Menu` also
  has settings for its items.

## Control sizes

Scroll behavior and per-control geometry. `ThemeMaker` gives a size the built-in
value when it is zero, negative or not finite. A scroll value takes the built-in
value only when it is zero or not finite, because a negative value inverts the
direction. `SizeFieldMinWidth` and the two scrollbar gaps keep a zero value.

- `ScrollMultiplier`, `ScrollDeltaLine`, `ScrollDeltaPage` — scroll distance
  scaling. `ScrollMultiplier` is pixels per line of scroll: a wheel notch is
  about three lines, a trackpad reports fractional lines, and the arrow and page
  keys move `ScrollDeltaLine` and `ScrollDeltaPage` lines. A touch pan ignores
  it and follows the finger (`docs/specs/scroll-units.md`).
- `SizeSwitchWidth`, `SizeSwitchHeight` — switch geometry.
- `SizeRadio` — radio geometry.
- `SizeScrollbar`, `SizeScrollbarMin` — scrollbar thickness and minimum length.
- `SizeScrollbarGap`, `SizeScrollbarGapEnd` — scrollbar insets. These are `Opt`
  because zero is a valid choice.
- `SizeProgressBar` — progress bar thickness.
- `SizeSlider`, `SizeSliderThumb` — slider track thickness and thumb size.
- `SizeSeparator` — separator thickness.

## Color scheme

Surfaces, borders, text roles, selection, accent ramp, and semantic colors.
Unset derives. A theme states only the override.

In app code, read a color from `Theme` (`theme.ColorSeparator`), not from
`Theme.Cfg`. `Theme.Cfg` holds only what the theme stated. Where a slot has a
fallback, `ThemeMaker` puts the result in the `Theme` field. For de-emphasized
text, read the `Theme` text styles (`theme.TextStyleSecondary`). Most surface
fields have no fallback: they are unset if the theme does not state them. Two do
resolve (#1432): unset `ColorBorderFocus` takes the resolved `ColorSelect`, and
unset `ColorSeparator` takes `ColorBorder`, or transparent when neither is set.

- `ColorBackground`, `ColorPanel`, `ColorInterior` — surfaces. `ColorInterior`
  is the inset fill (field wells) one step in from the panel.
- `ColorHover`, `ColorFocus`, `ColorActive` — interaction states along the
  interior-to-active progression. `ColorActive` is the pressed/active fill.
- `ColorBorder`, `ColorBorderFocus`, `ColorSeparator` — borders and dividers.
- `ColorTextSecondary`, `ColorTextLabel`, `ColorTextDisabled`,
  `ColorTextPlaceholder` — de-emphasis roles. Unset derives from
  `TextStyleDef.Color` and the theme polarity.
- `ColorTextLink`, `ColorTextError`, `ColorTextWarning`, `ColorTextSuccess` —
  text colors for links and status lines. Unset follows `ColorSelect`,
  `ColorError`, `ColorWarning` or `ColorSuccess`, made readable. A stated color
  is used exactly as it is.
- `ColorSelect`, `ColorTextOnSelect` — selection fill and the text on it.
  Contrast is a property of the pair.
- `ColorAccent`, `ColorAccentHover`, `ColorAccentPressed`, `ColorAccentSubtle`,
  `ColorTextOnAccent` — accent ramp. `ColorAccent` is the single decision. The
  rest derive from it. Unset `ColorAccent` resolves to `ColorSelect` and back.
- `ColorSuccess`, `ColorWarning`, `ColorError` — semantic colors, tuned as
  fills. Status text uses the contrast-moved `TextStyleSuccess` and siblings
  (see Text roles below), not these colors directly.
- `ColorSuccessSubtle`, `ColorWarningSubtle`, `ColorErrorSubtle` — subtle
  companions for status fills. A tinted `Badge` uses them, and
  `ColorAccentSubtle` for its info variant.

## Elevation

- `ShadowPopover` — shadow for menus, dropdowns, tooltips, and toasts.
- `ShadowDialog` — shadow for modals and the command palette.
- Nil means the theme does not describe elevation. Do not write through the
  pointer. One value is shared by all shapes in the window.

## Focus

A click or a tap hides all focus cues, except on text fields (#1720). A key or
an assistive-technology action shows them again.

- `FocusRing` — focus glow drawn outside the control bounds. Nil leaves the
  border ring in charge.
- `SizeFocusRing`, `SizeFocusRingGap` — width of the extra focus ring, and its
  space from the control's edge. A focused radio draws it outside its circle, in
  its focus border color. A focused button draws it inside its edge, in its
  label color. An unset width is 2 for a radio and 1 for a button. A set width
  applies to both. An unset gap is 2. These are `Opt` because zero is a valid
  choice: a zero width turns the ring off, and a zero gap makes the ring touch
  the control.

## Window chrome and flags

- `Name` — theme name. Names are not unique. Key theme-dependent state on
  `Theme.id`.
- `Sounds` — sound set. Zero is silent.
- `TitlebarDark` — ask the native platform for a dark titlebar appearance (false
  asks light). Platforms without titlebar styling ignore it.
- `ToastAnchor` — window corner where toasts stack. Zero (`ToastTopLeft`) is a
  valid choice.

## Text roles (contract)

Issue #846. The text roles are fields on `Theme`. Apps read them to style their
own widgets. `ThemeMaker` fills them from the `ThemeCfg` type tokens above. The
role names are a contract: code outside this repo uses them.

De-emphasis roles. Each one names why text is quiet (issue #335).

| Role                   | Purpose                                  | Added   |
| ---------------------- | ---------------------------------------- | ------- |
| `TextStyleSecondary`   | Supporting text beside primary text      | v0.62.0 |
| `TextStyleLabel`       | Text that names a nearby value           | v0.62.0 |
| `TextStyleDisabled`    | Text in a control the user cannot use    | v0.62.0 |
| `TextStylePlaceholder` | Text in place of a value not yet entered | v0.62.0 |

Purpose roles. Each one names what the text is for (issue #734). Size is the
`ThemeCfg` ladder rung.

| Role                    | Purpose                     | Face    | Rung     | Added   |
| ----------------------- | --------------------------- | ------- | -------- | ------- |
| `TextStyleDisplay`      | Largest heading             | bold    | XLarge   | v0.78.0 |
| `TextStyleTitle`        | Heading, dialog title       | bold    | Large    | v0.78.0 |
| `TextStyleTitleSmall`   | Group, toast, table heading | bold    | Medium   | v0.78.0 |
| `TextStyleBodyLarge`    | Large body text             | regular | Large    | v0.78.0 |
| `TextStyleBody`         | Body and value text         | regular | Medium   | v0.78.0 |
| `TextStyleBodySmall`    | Small body text             | regular | Small    | v0.78.0 |
| `TextStyleCaption`      | Caption, badge              | regular | XSmall   | v0.78.0 |
| `TextStyleCaptionSmall` | Smallest caption            | regular | Tiny     | v0.78.0 |
| `TextStyleCode`         | Code                        | mono    | Medium+1 | v0.78.0 |
| `TextStyleCodeSmall`    | Small code                  | mono    | XSmall+1 | v0.78.0 |
| `TextStyleCodeTiny`     | Smallest code               | mono    | Tiny+1   | v0.78.0 |
| `TextStyleIconXLarge`   | Icon glyph                  | icon    | XLarge   | v0.78.0 |
| `TextStyleIconLarge`    | Icon glyph                  | icon    | Large    | v0.78.0 |
| `TextStyleIconMedium`   | Icon glyph beside body text | icon    | Medium   | v0.78.0 |
| `TextStyleIconSmall`    | Icon glyph                  | icon    | Small    | v0.78.0 |
| `TextStyleIconXSmall`   | Icon glyph                  | icon    | XSmall   | v0.78.0 |
| `TextStyleIconTiny`     | Icon glyph                  | icon    | Tiny     | v0.78.0 |

Status roles. Each one is body text in a status hue (issue #861). The color is
the status color (`ColorError`, `ColorSuccess`, `ColorWarning`) moved on
lightness until it reaches 4.5:1 contrast on `ColorBackground` and `ColorPanel`.
The status colors are tuned as fills and are too faint as text on light themes.

| Role               | Purpose                          | Face    | Rung   | Added  |
| ------------------ | -------------------------------- | ------- | ------ | ------ |
| `TextStyleError`   | Validation message, failure text | regular | Medium | Unrel. |
| `TextStyleSuccess` | Saved or completed notice        | regular | Medium | Unrel. |
| `TextStyleWarning` | Caution text                     | regular | Medium | Unrel. |
| `TextStyleLink`    | Link text, underlined            | regular | Medium | Unrel. |

To state one of these colors, set `ColorTextError`, `ColorTextSuccess`,
`ColorTextWarning` or `ColorTextLink`. The fill colors do not change.

`TextStyleLink` is the same rule applied to `ColorSelect` (issue #863).
`ColorSelect` stays as it is for fills. `RichLink` and markdown links take only
the link color, so a link keeps the size of the text around it.

Contrast floors (issue #863). Every text role except `TextStyleDisabled`,
`TextStyleCodeSmall`, `TextStyleCodeTiny` and the icon roles has a minimum
contrast, listed in `contrastFloors` (`gui/theme_contrast.go`): 4.5:1 on
`ColorBackground` and `ColorPanel`, and 3:1 for `TextStylePlaceholder` on
`ColorInterior`. `TextStyleDisabled` has no floor, and neither do the code-small
roles or the icon roles (glyphs, not text). `ThemeMaker` raises a derived color
to its floor: the quiet roles by alpha, the status and link roles by lightness.
A color the app states (`TextStyleDef.Color`, a `ColorText*` field, a role set
by hand) is never moved. `DebugLowContrast` reports it instead.

Rules:

1. Adding a role is not a breaking change.
2. Removing a role, renaming it, or changing its purpose is a breaking change.
3. To rename a role, keep the old field for one release. Mark it
   `// Deprecated: use <new>.` and fill it in `fillTextRungs`
   (`gui/theme_maker_rungs.go`) next to the new field. Remove it in the next
   release, with a `**BREAKING:` entry.
4. At 1.0 the role set is frozen.

The gate: `gui/testdata/goldens/theme_surface.golden` lists every exported field
of `Theme`, `ThemeCfg` and `TextStyle`. `TestThemeSurface` keeps it in step with
the code. `make theme-surface-check` (part of `make check` and CI) fails a
branch that removes a line from the golden, unless the branch adds a
`**BREAKING:` entry under `## [Unreleased]` in `CHANGELOG.md`. Re-recording the
golden with `-update` does not pass the gate; the removed line stays in the
diff. The gate cannot see a change of purpose. Rule 2 covers that; review it by
hand.
