# gui/CLAUDE.md

Rules for code under `gui/`: widgets, identity, theme, events and debug
categories. The root `CLAUDE.md` has a short form of the API-facing rules. This
file has the full rules and the internals behind them.

## Widgets

All widgets take a `*Cfg` struct (zero-initializable). Event callbacks share the
signature `func(EventCtx)`. Worked examples and failure modes for every rule
below: `docs/dx-cheat-sheet.md`.

### Focus

Focus requires **both** `Focusable` **and** a non-empty `ID` (`isFocusedTarget`,
`gui/event_traversal.go`); tab order additionally needs
`!FocusSkip && !Disabled` (`layout_query.go`). An input control with an empty
`ID` takes a generated one (see Auto IDs below). An opt-in `Focusable` without
an `ID` is still a silent no-op — the `requiredid` analyzer flags it,
`gui.Debug` reports it at runtime.

**Input controls are focusable by default; opt out with `FocusDisabled`, never
with `Focusable: false`.** Input Cfgs default on (Button, Input, Select, Slider,
Tree, Combobox, DatePicker, Listbox, …); everything else is opt-in. Full list in
`docs/architecture.md`, current inventory from `ergonomics-audit -mode focus`.
See `docs/specs/focusable-default-input.md`.

**Paint a focus cue through the rule, and use `IsFocus` for logic.** A press
hides the cue, except on a text field (#1720, `docs/specs/focus-visible.md`).
The two helpers differ: `w.focusCue(effID)` is for a control that takes no text,
and `w.shapeFocusCue(shape)` keeps the cue of a shape that takes text input. A
wrapper that stands for a text field uses `textFocusRingAmend`. Add a new
focusable widget to `focusVisibleCases` in `gui/focus_visible_test.go`.

### Identity

**`Shape.ID` is a leaf; identity is the effective ID.** Layout _generation_
stamps `Shape.effID` = the leaf joined to its **ID-bearing ancestors**:
`generateViewLayout` stamps what a view returned, `appendChildViews` stamps a
parent before pushing that parent's scope (`gui/view.go`, `stampEffID` in
`gui/id_resolve.go`). Nothing re-derives identity afterwards, so there is
nothing to drift against; an unstamped shape is reported by `DebugStampDrift`.
Read `shape.idKey()`, never `shape.ID`, at a keying site. Only explicit IDs open
a scope — never position, never child index; an ID-less container adds no scope,
and neither does one with a generated ID (Auto IDs below). A leaf already
containing `:` is **absolute**. Effective IDs are unique per window, strictly,
including within one widget.

Public APIs (`SetFocus`, `FindByID`, `IsFocus`, `ScrollVerticalTo`, `Test*`)
take the **effective** ID. Two seams for widget code: `w.EffID(cfg.ID)` for
state read during `GenerateLayout`, `ctx.EffID(leaf)` for handlers in factories
that build eagerly with no `Window`. `gui/datagrid` is the documented exception
— it spells child IDs absolutely from the grid's own resolved ID, because
`dataGridHeaderColIDFromLayoutID` recovers a column by trimming that prefix
(#519). See `docs/specs/widget-id-per-scope-uniqueness.md`.

**Read an effective ID back rather than spelling it.** `w.ResolveID("nav")`
returns what the last frame stamped (`["detail:nav"]`); `w.EffectiveIDs()` lists
the frame. Both read the arranged tree, so they answer what the addressing APIs
take (#521).

**Compose with `gui.ScopeID` / `gui.ScopeIDN`, never by hand.** An ID is a
`:`-joined path (`grid:header:name:resize`); composition is associative.
`ScopeIDN` appends a numeric segment without allocating — use it for
loop-derived identity. A **part** (a row key, a heading slug — a leaf fed _into_
a composition) must not contain `:` and keeps its own spelling; never rebuild an
ID at a lookup site. `ergonomics-audit -mode ids` fails on hand-rolled
composition; see `docs/specs/widget-id-scoping.md`.

### Auto IDs

**A Cfg whose `ID` is tagged `gui:"auto"` accepts an empty ID; the factory gives
the widget a generated leaf (#881, `gui/id_auto.go`).** The leaf is
`~<kind><count>`: the count of earlier widgets of that kind under the nearest
explicit-ID scope, in pre-order. Counters reset once per frame (`resetAutoIDs`);
injected overlays continue the root counters.

- **The pattern.** A factory whose ID is empty copies `autoCfg := cfg`, then
  returns
  `ViewFunc(func(vw) { autoCfg.ID = vw.autoLeaf("kind"); return Factory(autoCfg) })`.
  Capture the copy, never the `cfg` parameter: a captured parameter moves to the
  heap on every call, taken branch or not (`TestFactoryCfgDoesNotEscape`). The
  leaf must exist before anything reads `cfg.ID` — scrollbars and handlers
  capture it at build time. Keep the condition identical to the old requirement
  (`&& !cfg.FocusDisabled` for focus-only IDs).
- **An auto leaf opens no scope** (`childScopeID`, `resolveFocusOwnersWalk`,
  `ctx.EffID`). A composite with an auto ID must build inner IDs with
  `ScopeID(w.EffID(cfg.ID), part)`, never a relative leaf: two ID-less instances
  in one scope would collide. `TestAutoIDEveryWidgetTwiceHasNoDuplicates` is the
  gate — add every new auto-ID widget to it.
- **Kept `required`:** `InputGroupCfg.ID` (its ID is the scope that names its
  segments), `FormCfg.ID` (the app registers fields and submits by it, so a
  generated one is useless; #1257) and `datagrid` (a subpackage cannot reach
  `autoLeaf`).
- `DebugAutoIDs` reports a focused auto key that moved to another widget
  (fingerprint: role + a11y label), and an app ID with the `~` prefix.

A composite widget's inner shape that needs the owning widget's focus or
spell-check state sets `Shape.focusOwner` (a reference) instead of repeating its
`ID` (an identity) — see `Input`'s text shape and `Shape.focusKey()`. That
reference is the one identity generation cannot stamp, because it names an
ancestor by leaf: `resolveFocusOwners` (from `layoutArrange`) rewrites it in
place. `(*Window).TestDuplicateIDs` asserts a rendered window is clean.

### Accessibility fields

**`A11YLabel` and `A11YDescription` live on the embedded `A11YCfg`
(`gui/a11y_cfg.go`); never redeclare them on a Cfg.** Reads stay
`cfg.A11YLabel`, but construction names the embed:

```go
gui.ButtonCfg{ID: "save", A11YCfg: gui.A11YCfg{A11YLabel: "Save"}}
```

`cfg.a11yInfo(fallback)` builds the shape's `accessInfo`; pass `""` where there
is no content to derive a name from. `A11YRole` and `A11YState` stay plain
fields — only `ButtonCfg` and `ContainerCfg` carry them.

### `Opt[T]`, colors, and literals

**Types the repo owns self-flag; only primitives get `Opt`.** `Opt[T]` is for a
primitive whose zero value is a legitimate choice that must be distinguishable
from "unset" — `ScrollbarCfg.GapEdge` is the canonical case. Where zero is not
meaningful (most widths, heights, counts, indices) `Opt` buys nothing. Decide
when authoring the field, not by copying the nearest neighbor.

`Color` (`gui/color.go`), `Padding` (`gui/padding.go`), `Sizing`
(`gui/sizing.go`), `Spacing` (`gui/spacing.go`), `Radius` (`gui/radius.go`) and
`Border` (`gui/border.go`) carry a `set` field, so they are plain fields with
`IsSet()`/`Or()`. The last three hold a theme role that resolves at build time
(#866, #867). Build them with the constructors — `FitFit`…`FillFixed`,
`NewPadding`/`PadAll`/`PaddingNone`, `RGBA`/`RGB`/`Hex`. A raw `Sizing{...}` /
`Padding{...}` / `Color{...}` literal reads as unset
(`ergonomics-audit -mode literals`; the empty `Color{}` sentinel is exempt).

On Cfg structs use plain `Color`, never `Opt[Color]`: `Color{}` is unset and
`ColorTransparent` is an explicit fully-transparent choice. `ColorSet`
(`gui/color_set.go`) groups per-state colors; `Flat(c)` is the "one appearance"
case. **`Colors` is the only spelling for per-state colors; no Cfg has
`ColorHover`/`ColorFocus`/`ColorBorder`/`ColorBorderFocus` fields.** The flat
`Color` sets only the resting fill. Unlike `Colors.Base`, it does not back
Hover, Click or Focus: those use `Colors.Base` when set, else the theme. When
both are set, `Color` wins for the resting fill (`ColorSet.resolved`). Setting
`Colors.Border` alone also pins `BorderFocus` to it (`ColorSet.resolve`); spell
`BorderFocus` too when the theme's focus border should stay.

`ContainerCfg.Hover` (`HoverStyle`, #977) is not an exception to this rule. It
is a fill and a cursor that gui paints in place of an `OnHover`, so a move
inside the shape needs no rebuild. A container has no pressed, focused or
selected state, so it takes no `ColorSet`. Do not add other states to
`HoverStyle`.

### Visual roles and tiers

**Never spell a de-emphasis alpha, a label's size step, or a form control's text
inset at a call site.** Each has one named source. Which role each decision
takes is `docs/style-guide.md`, enforced by `ergonomics-audit -mode visual`;
background in `docs/specs/widget-visual-consistency-audit.md`.

- **Quiet text** takes one of four `Theme` roles — `TextStyleSecondary`,
  `TextStyleLabel`, `TextStyleDisabled`, `TextStylePlaceholder`
  (`gui/theme_text_roles.go`). Use the role style directly where the text color
  is the theme's; `withRoleAlpha(base, role)` where it is caller-supplied. If
  none of the four fits, add a fifth role — not a local number.
- **Role values are per-theme and contrast-matched.** `textRolesFor` picks the
  ladder from the theme's polarity; `ThemeCfg.ColorText*` overrides it.
- **`TextStyle.disabledRole`** marks a style that already expresses the disabled
  state so `renderText` skips `dimAlpha`. Set only by `themeTextRoles` — never
  at a call site, because `layoutDisables` stamps `Disabled` onto _every_
  descendant and would halve a color the theme already quieted.
- **A form control's text inset** is `Theme.PaddingField`, so controls in one
  row share a height. Not the Small/Medium/Large ladder: those size the gap
  between things, this sizes a control.
- **A field's label** goes through `labelledField` (`gui/field_label.go`); a
  boolean control's through `trailingLabel`.

A container reserves space for its border whether or not it paints one, so a
structural wrapper must set `SizeBorder: NoBorder` — an unset one inherits the
theme's container border and silently adds height.

## Theme

- **Theme is window-owned; `guiTheme` and the `default*Style` mirrors are a
  frame-scoped cache, not app state.** `FrameFn` calls `w.installTheme()` before
  anything reads them. `w.Theme()` reads, `w.SetTheme` pins that window, package
  `SetTheme` sets the app default. `Themed(t, build)` scopes a theme to one
  subtree; its builder must run at generation time. Key anything theme-dependent
  on `Theme.id`, never `Theme.Name` — names are not unique.
  (`docs/specs/per-window-theme.md`)
- **Theme reads split by phase, not by reachability.** Code running _outside_
  generation with a `*Window` calls `w.Theme()`; factories and `GenerateLayout`
  keep the bare `guiTheme` / `default*Style` read — `Themed` scopes by push/pop
  of the _installed_ theme, so `w.Theme()` there ignores the scope.
  `ergonomics-audit -mode theme` gates the post-generation paths
  (`gui/backend/**`, `gui/scroll*.go`, `gui/event*.go`, `gui/native_*.go`,
  `gui/window_*.go`); mark a deliberate exception
  `ergonomics-audit:theme-global`.
- **`ThemeMaker` is the only source of default styling. The `default*Style`
  package vars have no initializers — never add one.** They are mirrors filled
  by `init`/`installTheme`. Exceptions: `defaultTextStyle` and
  `defaultInspectorStyle` are ThemeMaker _inputs_. `ThemeDark` is bordered; set
  `SizeBorder = 0` in `Theme.With` for the borderless look.
  `TestDefaultStylesMirrorThemeDark` is the gate.
  (`docs/specs/theme-style-single-source.md`)

## Layout hooks and the frame lock

`AmendLayout` runs after sizing to reposition overlays (color picker circles) or
manage hover, in absolute coords. Moving a parent there does **not** move
children — use the float system
(`FloatAnchor`/`FloatTieOff`/`FloatOffsetX`/`FloatOffsetY`) to position elements
that have children.

**A container that sizes its own children (Splitter, DockPanel) is a
`layoutSizer`, never an `AmendLayout` that re-runs layout.** `setLayoutSizer`
(`gui/layout_pipeline.go`) registers it; its `sizeChildren` runs after the
sizing passes and before positioning. By the time `AmendLayout` runs, the scroll
clamp, scroll anchors and index scrolls have already stored state from the
unsized subtree, and a later re-layout cannot restore it (#1214).

**`AmendLayout` runs under the frame lock (`w.mu`), so no callback reached from
it can call a window-mutating API.** `SetFocus`, `ClearFocus`, `SetView`,
`ClearDrawCanvasCache` and `Window.Lock` all take `w.mu`, which is not
reentrant; they panic naming themselves. The remedy is
`ctx.Window.QueueCommand`. Library code reaching app code from the pass raises
it with `deferCallback` (`gui/window_deferred.go`) — which is how Input's blur
commit works, so `OnTextCommit` with `InputCommitBlur`, `OnBlur` and a
normalize-driven `OnTextChanged` get a **nil `ctx.Layout`**. Form's `OnSubmit`
and `OnReset` go the same way (`formCallApp`, #1257). The Enter commit path
dispatches from `EventFn` with no lock held.
(`docs/specs/frame-lock-callback-deferral.md`)

## Container children

**A change to how a container sizes, places or walks its children is not done
until it is tested against every kind of child:**

- no children, and nil children — generation skips a nil `View`, so the child
  that should sit at an index may be missing and the next one takes its place;
- a child of each Sizing — Fit, Fixed, Fill — on each axis;
- the container nested inside itself (a Canvas in a Canvas, a Splitter in a
  Splitter).

Code that reaches a child by index (`Children[0]`) states what happens when the
child it expects is not there. Review caught one of each the first time: #1215's
`DockPanel` with no `Root` pinned the drop-zone overlay to the dock's size, and
#1217 left a Fill Canvas inside a Canvas at 0×0.
`TestCanvasChildKindsAreMeasured` (`gui/layout_canvas_fit_test.go`) is the table
to copy.

## Event consumption

**Nothing is marked handled for you. A callback that acts on an event calls
`ctx.Consume()`; one that does not lets the event travel on.** This holds for
every callback — `OnClick` and `OnChar` no differently from `OnKeyDown`. There
is no `ctx.Bubble()`: declining is what silence already means. An empty
`OnClick` blocks nothing. `ctx.Event` is nil in `AmendLayout` and `OnScroll`;
both `EventCtx` methods are nil-safe.

## Other implementation notes

- `(*Layout).spacing()` counts only visible children (`ShapeType != ShapeNone`,
  `!Float`, `!OverDraw`) — fence-post gap calc.
- **A text shape's layout is a `textBlock`** (`gui/text_block.go`): chunks of
  whole paragraphs within `textChunkBytes`, shaped on demand and persisted per
  identity in `nsTextBlock`. An anonymous `Text` (no `ID`) persists in
  `nsAnonTextBlock` instead, keyed by content up to `textChunkBytes` (#1389).
  Every caret, hit-test, selection and key path queries the block
  (`text_block_query.go`) in whole-text byte offsets; never shape a text shape's
  text with `LayoutText` directly, and never hold a `glyph.Layout` of it across
  frames. Resolve it with `plainTextBlock` (`inputGlyphLayout` for an input,
  which masks a password). A rich-text layout the caller shaped wraps as a
  one-chunk block with `newTextBlockFromLayout`. A gradient text is one chunk up
  to `glyph.MaxTextLength` and draws plain past it, because glyph spans a
  gradient over one layout. Measuring an estimated chunk above the view moves
  the lines on screen; only `layoutAnchorTextBlocks` compensates, so do not
  shape ahead from an event handler. `docs/specs/large-text-input.md`.
- Shape text fields live in `Shape.TC` (`*shapeTextConfig`), not on `Shape`.
- `ContainerCfg.Title`/`TitleBG` render a group-box label in the border (the
  corner is `TitleCorner`; top start by default), like an HTML fieldset legend
  (`gui/group_box_title.go`). The label is not a child and not a float: it hangs
  off `Shape.fx.groupTitle`, and `renderLayoutDepth` draws it after
  `renderLayoutChildren` has closed the box's own clip brackets, in its parent's
  clip. Keep that a plain call: a further `defer` there pushes the function past
  Go's open-coded defer limit (check with `go build -gcflags=-d=defer ./gui/`).
  The box reserves half the label's line on the border outside that border
  (`containerBody`, `fx.titleBand`; a Circle's circle too) and keeps its content
  clear of the label (top or bottom padding), so the label stays inside the box.
  An unset `TitleBG` erases the label from the border inward with the color
  drawn there (`backdropColor`). As two Float children the title was drawn over
  every earlier popup and escaped every clip (#1238).
- `Children []Layout` = values, parents = pointers. Avoids cycles.
- `StateMap` (keyed by namespace consts like `nsOverflow`, `nsSvgCache`) is the
  per-window typed kv store for widget internal state.
- Build layout wrappers with `Column` or `Row`, not the unexported
  `container()`. A bare `container()` has `AxisNone`, which the fill pass does
  not distribute, so `Fill` children stay 0×0 and get no mouse events.
- **View functions hold `w.mu` but not `w.animMu`.** Call the public
  `HasAnimation` / `AnimationAdd` from a view: they take `animMu`, and the
  animation goroutine writes `w.animations` under it. The `*Locked` variants are
  for code that already holds `animMu`; from a view they race.
- **A `Shape` geometry field holds what the last pass wrote, not what the Cfg
  asked for.** `Text` keeps its measured extent in `MinWidth` and sets
  `Width = MinWidth`; a `Fill` parent then stretches `Width`. Grep the field's
  assignments before reading it mid-pipeline. To force a geometry state in a
  test, arrange first, then mutate the `Shape`.
- Benchmarks that call `generateViewLayout` in a loop call
  `w.scratch.resetViewPools()` each iteration. The view-phase arenas are
  frame-scoped and grow without bound otherwise. Single-buffer arenas are safe
  because events run on the main goroutine, serialized with generation.

## Dev-mode diagnostics

**Most identity mistakes here are already detected at runtime — turn the gate on
before hand-auditing a layout.** `gui.Debug(true)`, or `GOGUI_DEBUG=1`, walks
the composed tree every frame and reports to stderr (`gui/debug.go`). Findings
are warn-once; the walk allocates, so dev only. Categories gate independently
via `gui.DebugCategories(mask)`; `gui.DebugEnabled()` queries the gate.

Reported: duplicate effective ID (names both claim sites); `Focusable`,
scrollable, or `OnMouseLeave` shape with no `ID`; a scrollable listbox that
resolved to height 0; a container setting both `Wrap` and `Overflow`; a gradient
over the shader's stop limit; a window feature the platform refused; a stamp
that disagrees with its scope (`DebugStampDrift` — a hand-built `Layout` in a
generated tree); a callback that acted without `ctx.Consume()` while an ancestor
also handles; a link that opened nothing.

Five categories worth knowing by name:

- **`DebugUnscopedIDs` — _not_ in `DebugAll`.** Reports an `ID` with no
  ID-bearing ancestor: a window-global name, so the widget cannot be dropped
  into a second panel as it stands. A design property rather than a bug, so ask
  for it explicitly when auditing a screen for reusability.
- **`DebugUnresolvedKeys`.** A resolve that answered with the bare leaf while
  that shape landed under a scope, or a `StateMap` key left a bare leaf while an
  ancestor join rewrote the shape — the widget's state key and its identity are
  different strings. Latent: it works until a second instance of the same
  `cfg.ID` appears under another scope, then both share one state slot. Remedy
  is `w.EffID(cfg.ID)` in `GenerateLayout` or `ctx.EffID(leaf)` in a handler
  (#518, #519, #520).
- **`DebugUnknownFocus`.** A frame ended holding a focus ID no focusable shape
  claims — `SetFocus` on a misspelled or unscoped ID. Names the spelling the
  frame did stamp (#521).
- **`DebugRebuilds` — not in `DebugAll`.** Logs why each frame rebuilds
  (`input`, `invalidate`, `set-view`, `animation`, …) when the causes change,
  from the `refreshReason` bits in `gui/refresh_reason.go` (#970). Pass a reason
  to `markLayoutRefresh` / `markRenderOnlyRefresh`; add a bit, and its name in
  `refreshReasonNames`, for a new kind of cause. It also prints
  `gui: skipped N idle moves`: pointer moves that asked for no rebuild (#973,
  `gui/window_idle_move.go`). A new built-in `OnHover` that reads no pointer
  position and calls no app code sets `ContainerCfg.hoverStatic` (code outside
  `gui/` uses the exported `ContainerCfg.Hover` instead); an `AmendLayout` that
  reads the pointer sets `pointerAmend`. See `docs/specs/idle-pointer-moves.md`.
  `GOGUI_DEBUG_REBUILDS=1` turns it on at startup with no code change; it
  combines with `GOGUI_DEBUG=1` (#975).
- **`DebugUnknownLookup`.** `FindByID`/`ScrollVerticalTo`/`ScrollVerticalToPct`
  found nothing while the frame stamped that leaf under a scope. Only a **near
  miss** reports, so a probe stays silent; library code that probes on purpose
  calls the unexported `findByID`. Asserted through `captureDebugMask`, not
  `TestFindings` (#536).

**A widget factory that reads window state must defer its build.** A factory
body runs while the _parent's_ `Content` slice is being built, before the
framework descends into the container the widget will sit in, so `w.EffID` there
joins the enclosing scope rather than the widget's own. Return a view struct or
a `ViewFunc` and resolve inside `GenerateLayout`.

Assertable forms for tests, returning findings as data:
`(*Window).TestDuplicateIDs`, `(*Window).TestUnconsumedEvents`, and the general
`(*Window).TestFindings(mask)` — which takes the categories to run, so an opt-in
category is assertable instead of stderr-only:

```go
found := w.TestFindings(gui.DebugAll | gui.DebugUnscopedIDs)
```
