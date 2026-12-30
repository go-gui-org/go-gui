# Style guide — the when, not the what

Issue #335, steps 3–4. This document is the **when**: which named role a widget
must read, and when a deviation is allowed. It cites roles, never values. Values
live in exactly one place — `ThemeMaker` and the `default*Style` mirrors. If one
is re-spelled here, it becomes the second source of truth the audit's other
findings were measured against. If this guide says "secondary text" it means
`Theme.TextStyleSecondary`, whatever it resolves to in the installed theme.

The gate that enforces these decisions is `ergonomics-audit -mode visual`
(`make ergonomics-audit`). A literal dimming alpha or type-size step in
`gui/view_*.go` fails it unless the line carries the marker (§ Deviating).

## Text — pick the role by what the text _does_

Four roles cover every de-emphasis. Choose by the text's job, not by how quiet
it looks:

| Role                   | Use when the text…                                                        |
| ---------------------- | ------------------------------------------------------------------------- |
| `TextStyleSecondary`   | supports primary text beside it: a hint, a detail, a measurement          |
| `TextStyleLabel`       | names a nearby value (a field's label); the one role that also steps size |
| `TextStyleDisabled`    | sits in a control the user cannot act on                                  |
| `TextStylePlaceholder` | stands in for a value not yet entered                                     |

Read the role's style directly where the text color is the theme's
(`ts := guiTheme.TextStyleSecondary`). Use `withRoleAlpha(base, role)` where the
hue is caller-supplied. The channel label on a user-picked color keeps its hue
and takes only the role's amount of quiet.

Status text is not de-emphasis, so it is not in this table. A validation message
reads `TextStyleError`, a saved notice `TextStyleSuccess`, a caution line
`TextStyleWarning`: body size and face, in the status hue at a lightness that
reads at 4.5:1. Do not copy `Theme.ColorError` (or success, warning) onto a body
style by hand. The raw status color is a fill color and is too faint as text on
light themes. Link text is the same: use `TextStyleLink` (or `RichLink`), not
`ColorSelect`. A theme that wants another color for this text sets
`ThemeCfg.ColorTextError`, `ColorTextSuccess`, `ColorTextWarning` or
`ColorTextLink`.

Never spell an alpha. An opaque color (`alpha 255`) is not de-emphasis and does
not need a role. A fade, a ramp, or a fill is not text and is covered by the
marker (§ Deviating), not by a role.

## Type steps — size by named role, or not at all

The full scale lives in `docs/typography.md`. What follows is the when: which
role each widget reads.

Text is sized by purpose roles on `Theme` (issue #734): `TextStyleDisplay`,
`TextStyleTitle`, `TextStyleTitleSmall`, `TextStyleBodyLarge`, `TextStyleBody`,
`TextStyleBodySmall`, `TextStyleCaption`, `TextStyleCaptionSmall`, the code
roles `TextStyleCode`, `TextStyleCodeSmall`, `TextStyleCodeTiny`, and the icon
roles `TextStyleIconXLarge` .. `TextStyleIconTiny`. Every role is exported — an
app's widget names the role of the widget beside it instead of guessing. The
list and the rules for changing it are in `docs/theme-tokens.md` (§ Text roles).
For weight and slant, apply `Bold()`, `Semibold()`, `Italic()` or `Regular()` to
a role. On the default macOS and Linux fonts `Semibold()` draws as bold. For a
mono donor, use `theme.Mono` on a `Theme` value. Take a step by reading a role,
never by arithmetic on `X.Size`. A `Size ± N` that produces a text style is a
finding. Two tracked exceptions carry the marker (§ Deviating).

Naming a step's _floor_ does not resolve the step.
`f32Max(X.Size-4, TextStyleCaptionSmall.Size)` still sizes text by arithmetic.
The named role only bounds the result. The gate reports it either way — it keys
on the arithmetic, not on how the bound is spelled.

The code roles sit +1 above the rung they are built on: `TextStyleCode` is 15
over the 14 body rung, `TextStyleCodeSmall` is 12 over the 11 caption rung, and
`TextStyleCodeTiny` is 11 over the 10 caption-small rung. So
`TextStyleCodeSmall` is the same size as `TextStyleBodySmall`, not one step
above it. This is an optical compensation for the mono face, uniform because it
is the same face at every size. Expect the step when you mix code roles with
body roles.

The ladder is derived, not stated: each theme states a **body size** and the six
rungs come from it (`ThemeCfg.TextSteps`, visual-refresh §2.1). The dark/light
body is 14. The rungs are 10, 11, 12, 14, 17, 22. The platform themes carry
their platform's native body — macOS 13, Windows 12, GNOME 15 — which is what
they exist for. A custom theme states `TextStyleDef.Size` and gets a complete
ladder.

**Headings take title roles.** A widget that renders a heading, a group-box
title, a dialog title, a tab label, or a table header names a title role. Body
and value text stays `TextStyleBody` (visual-refresh §2.2):

| Widget                           | Role               | Theme field           |
| -------------------------------- | ------------------ | --------------------- |
| Dialog                           | title              | `TextStyleTitle`      |
| Toast                            | title              | `TextStyleTitleSmall` |
| Group-box (`ContainerCfg.Title`) | title              | `TextStyleTitleSmall` |
| TabBar                           | selected tab label | `TextStyleTitleSmall` |
| TabBar                           | resting tab labels | `TextStyleDef`        |
| Table                            | header             | `TextStyleTitleSmall` |
| DataGrid                         | header             | bold (theme-owned)    |

Recorded as **staying body**: list and tree subheadings (their hierarchy comes
from size and color, not weight), breadcrumbs, menu items, field labels, button
labels, the progress readout.

The only automatic step in the toolkit is a field label. `TextStyleLabel` steps
its own size, so a labeled form reads correctly without the widget spelling a
number.

Distinguish a type step from geometry. A row height, icon width or splitter
dimension derived from a text size (`style.Size + 4` as a width) is measurement,
not typography, and is not a finding.

## Field labels — two placements, one per control kind

- `labelledField` — the label **above** the control: form fields (`Input`,
  `Select`, `Combobox`, `Slider`, `NumericInput`, `DatePicker`, `InputDate`,
  `ColorPicker`). It exists so the placement and the gap are decided once, not
  per widget.
- `trailingLabel` — the label **beside** the control: boolean controls
  (`Switch`, `Checkbox`, `Radio`).

The accessible name is separate: `A11YLabel`/`A11YDescription` feed the
accessibility tree. A visual label and an accessible name are both expected, and
neither substitutes for the other.

## Spacing and insets — the tiers mean relatedness

`SpacingTight` is the gap inside one composite control, between parts that read
as a single unit (calendar cells, the tab strip, submenu items). `SpacingSmall`
binds a tightly related pair (a control and its readout). `SpacingMedium`
separates members of one group. `SpacingLarge` separates sections. Prefer a tier
over a magic number. A number that bypasses the ladder is a finding on the same
basis as a dimming alpha. A structural indent (a nested blockquote, a list
depth) is not a gap between siblings and stays off the ladder. A comment must
say so.

Which gap to use:

| Step            | Value | Use it between                                 | Example                              |
| --------------- | ----- | ---------------------------------------------- | ------------------------------------ |
| `SpacingTight`  | 2     | parts of one composite control                 | calendar cells, tab strip            |
| `SpacingSmall`  | 6     | a tight pair: a label and its value or control | "Count:" and its number, a D-pad     |
| `SpacingMedium` | 14    | sibling controls in a row or stack             | a row of buttons, the rows of a form |
| `SpacingLarge`  | 28    | unrelated sections of one surface              | demo cards, panels on one page       |

Pick the step by meaning, not by the nearest number. A gap of 8 between two
buttons is `SpacingMedium`; a gap of 8 between a caption and its image is
`SpacingSmall`. Insets follow the same idea: `PaddingSmall` (6) for a compact
box, `PaddingMedium` (14) for a panel, `PaddingLarge` (22) for the outer edge of
a window or card. The `Pad*` constants build an uneven inset from the same
steps: `NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium)`.

The four steps are values of type `gui.Spacing`, and every spacing field on a
Cfg takes one: `Spacing: gui.SpacingMedium`. A step is a role. The widget reads
its value from the active theme when it is built, so a `ThemeCfg` that changes
`Spacing` moves every call site that names it. `gui.SpacingPx(n)` is a fixed gap
that does not follow the theme, and `gui.NoSpacing` is an explicit zero. To
compute a gap from a step, read the theme:
`gui.SpacingPx(2 * w.Theme().SpacingLarge)`.

`ergonomics-audit -mode spacing` enforces this (#851). A number that is not a
gap or inset (a 1px hairline, a bevel edge, a skin that imitates another
platform) carries `// ergonomics-audit:spacing` and a reason on the same line. A
`DrawCanvasCfg` padding is a plot margin and is not checked.

A form control's text inset is `Theme.PaddingField`, and a button's label inset
is `Theme.PaddingButton`. Together they make controls in one row share a height.
A custom button reads `Theme.PaddingButton` rather than writing a literal inset.
A structural wrapper (a container that groups children but is not a box) must
set `SizeBorder: NoBorder` and `Padding: NoPadding`, so its reserved border and
padding do not silently add height.

## Radius and elevation — one ladder, two elevation tiers

The radius ladder is `Theme.RadiusSmall` 4 (badges, scrollbar thumbs),
`Theme.RadiusMedium` 6 (controls) and `Theme.RadiusLarge` 12 (reserved top tier
for floating surfaces). No widget default reads `RadiusLarge` yet: dialogs and
toasts take `RadiusMedium`, tooltips `RadiusSmall`. One number sets it in the
base theme. A platform theme overrides it only where the platform actually
differs (Windows keeps its native large at 8). A control taking `RadiusLarge` is
a finding on the same basis as a magic alpha. The switch pill
(`radiusLarge * 2`, clamped to a capsule) is the deliberate exception. Rounding
is never spelled at a call site.

A Cfg radius field takes a `gui.Radius`. The roles `gui.RadiusSmall`,
`gui.RadiusMedium` and `gui.RadiusLarge` read the active theme's step when the
widget is built, so a platform theme or a custom `ThemeCfg` moves every site
that names one (#867). `gui.RadiusPx(n)` is a fixed radius for geometry that
must not follow the theme (a circle, a pill computed as `RadiusPx(h / 2)`), and
`gui.NoRadius` is a square corner. A border width field takes a `gui.Border`:
`gui.BorderThin` is the theme's `SizeBorder`, so it disappears in a theme with
`SizeBorder = 0`; `gui.BorderPx(n)` is a fixed stroke that is part of the
widget's meaning (a selection or "today" ring), and `gui.NoBorder` is an
explicit zero. `ergonomics-audit -mode spacing` flags `RadiusPx` and `BorderPx`
with a literal above 0.

Elevation has exactly two tiers (visual-refresh § 5.3): `ShadowPopover` (menus,
dropdowns, tooltips, toasts) and `ShadowDialog` (dialogs, the command palette),
both resolved in `ThemeMaker` from `ThemeCfg`. **Elevation goes on floating
surfaces only.** A panel or card that separates from its neighbors by fill value
never gets a shadow. A shadow there solves a contrast problem with the wrong
tool. `Theme.RadiusLarge` is the reserved top radius tier for floating surfaces;
the shadow tiers are what a floating surface always carries.

`Shadow` on a field or a button is an app's own choice, and no stock theme sets
it. The focus glow is drawn over that shadow.

## Vertical centring — correct the ink only where the alphabet allows

A vertically-centered control centers the text's _line box_, which reserves
descent space that the ink does not always use. So short descender-free text —
digits above all — reads high. The correction is `OpticalCenterText` (the
`AmendLayout` form) or `colorFieldPadding` (the padding form). Never use a local
number.

Apply it only where **the widget owns the text**. That includes a badge's count,
a progress bar's percentage, a button or tab label. Anything built on `Button`
inherits it. Apply it also where **the widget constrains the alphabet** so
nothing can descend: a color channel, a date mask, a numeric field. Text the
user types into an unconstrained control is not eligible. Correcting it drops
descender-bearing content low, and that is measured, not predicted (issue #346).

A **row of texts** that must keep one baseline takes `OpticalCenterLabelText`.
`OpticalCenterText` measures each run, so a text with a descender can land on a
different line from its neighbor (#1749). Texts of different sizes still have
different baselines.

A control that **re-labels itself** — a `Select` that shows a placeholder until
an option is chosen — takes `OpticalCenterLabelText`. It uses the label band
(halfway between the cap band and the x-height band), whatever the label says.
Measuring the run there both misses the defect (a descending label's ink band
already reads low while its cap band rides high) and steps the label when the
selection changes.

A control in a **list at a regular pitch** — a menu item — takes the label band
for a second reason. Measuring each run moves a descender-free label while
leaving its neighbor. Uneven baselines read down the whole list. The same
disagreement between two badges side by side does not.

Which form depends on what the text **is**, and the split is worth learning as
one rule:

- a **value** — a badge's count, a progress readout — is centered on its own
  ink.
- a **label** — a button, tab, menu item, select — on the face's label band:
  halfway between its cap height and its x-height. Caps alone left a lowercase
  label low.
- a **glyph** — an icon, a step triangle, a `×` — always on its own ink, and it
  says so through its style. The theme's icon roles carry the mark, and
  `glyphStyle(ts)` applies it to a symbol drawn in a text face. A glyph child
  inside a label-band container corrects itself, so an icon button needs nothing
  at the call site.
- **editable text** takes a content-free band, or none at all.

A digit-only label is the one case that needs saying out loud. Figures measure
shorter than caps. So a widget that knows its label is digits opts into the
figure band (`ButtonCfg.opticalDigitLabel`, as the date picker's cells do). An
application cannot — the alphabet is a guarantee only the widget that builds the
label can make.

Editable text takes the content-free form — `opticalCenterFieldText` as a hook,
`colorFieldPadding` as padding. An offset that follows the content moves the
baseline as the user types. A widget that wraps `Input` opts in with the
unexported `opticalDigitCenter`. That keeps the guarantee the caller's to make.
The probe must match the alphabet that guarantee names: the figure band for a
digit field, the cap band for a hex one. Probing the taller band for digits
overshoots by as much as leaving them alone. See
`docs/specs/text-optical-centring.md`.

## Per-state colors — ColorSet, with flat as the exception

Build per-state colors with `ColorSet` (its `resolved()` returns the
theme-matched color for the shape's state) and keep one appearance with
`Flat(c)`. Precedence: an assigned flat `Color*` field on the Cfg wins over the
`ColorSet` — the widget keeps its appearance when a set arrives.

## Status tint — the quiet form

A solid status fill is loud. For a status in each row of a table, set
`BadgeCfg.Fill` to `BadgeFillTinted`. The fill is the `Color*Subtle` token
(`ColorAccentSubtle` for info) blended over `ColorPanel`, and the label is the
status text color adjusted to read on that fill. A `TextStyle.Color` that you
set is not adjusted. For an edge, add `SizeBorder: BorderThin`; the border takes
the label color at a low alpha. Do not draw this pill at a call site.

## The accent ramp — one decision, five slots

`ThemeCfg.ColorAccent` is the single accent decision (visual-refresh § 4.3). The
other slots derive from it in `ThemeMaker` and a theme states them only to
override:

- `ColorAccentHover` — `L+0.10` in OKLCH (absolute, not relative — a relative
  step collapses on a dark accent). `C`/`H` carry through, chroma halving to
  stay in sRGB gamut.
- `ColorAccentPressed` — `L-0.10`.
- `ColorAccentSubtle` — the accent at alpha 40 (dark polarity) / 30 (light), the
  polarity detected as `textRolesFor` does it. **This is the selection wash.**
  Selected and keyboard-highlighted rows in `Listbox`, `Table`, `DataGrid`,
  `Select`, `Combobox` and the command palette paint `ColorAccentSubtle`, never
  the full accent. Focus is the ring, not a second fill. Text on a subtle row
  stays the body color. Only the full accent fill takes the paired
  `ColorTextOnAccent` foreground.
- `ColorTextOnAccent` — white when `srgbLuminance(accent) < 0.45`, black
  otherwise.

`ColorSelect` defaults to `ColorAccent`, and an unstated accent resolves to
`ColorSelect`. Selection, focus, and accent are one decision by default. They
are two when a theme needs them apart. A platform theme keeps its native accent
by stating only its own `ColorSelect`.

`ColorTextOnSelect` — the foreground over the full-accent fills (menu selection,
the selected tab, the slider fill) — defaults to the same luminance-paired
color. A light theme never draws its near-black body text on its blue accent. An
explicit `ColorTextOnSelect` still wins. The progress bar's percentage is the
exception. It straddles fill and track, so no single color pairs with both. It
keeps the body text, unboxed, and stays secondary.

The semantic colors (`ColorSuccess`, `ColorWarning`, `ColorError`) and their
`*Subtle` companions follow the same rule — fill + tint, one decision. The
presets fill all six. A validation message and its field background are meant to
be one pair (the consumers land with the validation work).

## Focus rings — the shared helper, not a local stroke

A focusable widget's focus affordance comes from the shared ring helpers
(`colorControlFocusRing`, `focusRingAmend`), which own the ring's shape and
colors. A hand-drawn focus stroke at a call site is a second implementation of
the same affordance — the divergence the audit's §6 measured.

The ring shows for keyboard use only (#1720). After a mouse click or a touch tap
a non-text control shows no focus cue. A text field always shows it. The shared
helpers apply this rule. For a non-text control, code that paints a cue by hand
asks `focusCue`, and a custom look reads `InteractionState.FocusVisible`. A
custom look around a text field reads `Focused` or `FocusWithin`, because both
of the others are false after a click.

Two controls draw one more ring, because a focus border on an accent fill does
not show. `ThemeCfg.SizeFocusRing` and `SizeFocusRingGap` set its size.

- A `Button` draws it inside its edge, in its label color. It stays inside the
  button, so a parent that only touches the button does not cut it. Keep a
  padding larger than the width plus the gap.
- A `Radio` draws it outside its circle. A parent clip can cut it.

## Button variants — one primary per surface

`ButtonPrimary` is the accent-filled call to action. The convention is **one per
surface**. A row of secondaries with a single primary says where the user lands.
Two primaries compete and say nothing. This is checked in review, not in code.
`ButtonDanger` is reserved for destructive confirmations and carries the same
one-per-surface rule. `ButtonGhost` is for actions that must not compete with
the secondaries beside them — toolbar overflow, a "cancel" that sits next to a
primary.

## Deviating

A literal dimming alpha or size step in `gui/view_*.go` is a finding unless the
line carries the deferred marker:

```go
alpha := uint8(150) // ergonomics-audit:visual
```

The marker is for the audit's documented exemptions, and they are listed here so
a new exemption is a decision, not a habit:

- **Ramps** — a graduated effect, not a state: the date-picker roller distance
  ramp (`view_date_picker_roller.go`), the math-spinner ghost and trail
  (`view_math_spinner.go`).
- **Non-text fills** — an alpha that is not de-emphasized text: markdown
  code/blockquote backgrounds, the dock zone preview, a drag ghost, a selection
  highlight, the swatch edge.
- **Tracked size steps** — two, and both for the same reason. They step from a
  caller-supplied size, which lands anywhere, so no named rung is the one to
  read. The date-picker roller's center-item emphasis
  (`view_date_picker_roller.go`) and the numeric input's step triangle
  (`view_input_numeric.go`). The ladder's rungs are non-uniform (+1 at the small
  end, +5 above medium), so no fixed step equals a rung at every size. Both
  bound the result with named rungs.

A new deviation carries the marker **and** a comment naming the reason. The gate
reports the line as deferred, so the exemption stays visible in every
`make ergonomics-audit` run. Anything else fails the gate — which is the point.
