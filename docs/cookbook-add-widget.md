# Adding a new widget

Step-by-step guide for adding a widget to the `gui` package. It uses `Checkbox`
as the running example. `Checkbox` is a checkbox widget with focus, keyboard
handling, accessibility, and theme defaults.

## 1. Create the Cfg struct

Every widget has a `*Cfg` struct. Conventions:

- **Zero-initializable** — all fields have usable zero values. Users omit what
  they do not need: `CheckboxCfg{Label: "Accept"}`
- **Opt[T] for optional overrides** — `Opt[float32]` distinguishes "not set"
  from an explicit zero for primitives. Owned structs self-flag instead.
  `Padding`, `Color`, `Sizing`, `Spacing`, `Radius` and `Border` carry a `set`
  field, so they are plain fields. `Padding{}` is unset (theme default applies).
  Build values with `NewPadding`/`PadAll`/`PaddingNone`,
  `SpacingMedium`/`SpacingPx`, `RadiusMedium`/`RadiusPx`,
  `BorderThin`/`BorderPx`. Read them with `cfg.Radius.Or(default)` /
  `cfg.Padding.Or(default)` in the factory.
- **Common fields** — every interactive widget includes `ID string`,
  `Disabled bool`, `Invisible bool`, and a focus field. The focus field is
  either `Focusable bool` (opt-in, for example Table) or `FocusDisabled bool`
  (opt-out, for controls focusable by default, for example Input, Checkbox,
  Slider, Select). Focus needs `Focusable` and an `ID`; a stateful widget tags
  its `ID` with `gui:"auto"` and gives an empty one a generated leaf (see step
  2), so the control still joins the tab order. An opt-in `Focusable` without an
  `ID` is still a silent no-op. Container-like widgets add `Sizing Sizing`,
  `Float bool`, `FloatAnchor FloatAttach`, `FloatTieOff FloatAttach`,
  `Padding Padding`, `Spacing Spacing`, `Radius Radius`, `SizeBorder Border`
  (`Table` is the exception: its `SizeBorder` is a plain `float32` applied
  as-is).
- **Callbacks** — one func field per event. Most take just `func(EventCtx)`, but
  several carry payloads (`OnSelect func([]string, EventCtx)`,
  `OnTextChanged func(string, EventCtx)`,
  `OnSubmit func(FormSubmitEvent, EventCtx)`). Input callbacks follow one rule:
  call `ctx.Consume()` on any path that acts on the event, and call nothing on
  any path that means "not mine" — nothing is marked handled for you. A widget
  that means to absorb a click must say so. Notification callbacks run with no
  event in flight (`OnTextChanged`, form `OnSubmit` and `OnReset`), so there
  `Consume()` is a harmless no-op: consume the originating input event in its
  own handler instead. Two dispatch paths pre-mark the event before the callback
  runs: a press that takes focus, and Space/Enter click activation. There,
  omitting `Consume()` does not propagate to the parent.
- **`gui:"auto"` tag** — an `ID` that the factory fills with a generated leaf
  when it is empty (#881). This is the default for a stateful widget.
- **`gui:"required"` tag** — fields that must be non-empty get the tag. The
  `requiredid` vet analyzer enforces this at `go vet` time. Use the tag only
  when the widget cannot function without the value and cannot take a generated
  one (for example `InputGroupCfg.ID`, which is the scope for its segments).

Minimal example:

```go
// file: gui/view_checkbox.go

// CheckboxCfg configures a checkbox.
type CheckboxCfg struct {
    TextStyle      TextStyle
    TextStyleLabel TextStyle
    OnClick        func(EventCtx)
    ID             string `gui:"auto"`
    Label          string
    TextSelect     string
    TextUnselect   string

    // A11YCfg embeds A11YLabel + A11YDescription. Every Cfg whose
    // widget reaches the a11y tree carries it; never redeclare the
    // two fields.
    A11YCfg
    Padding Padding
    // Size overrides the square edge length of the check box.
    Size       Opt[float32]
    SizeBorder Border
    Radius     Radius
    MinWidth   float32
    // FocusDisabled opts out of the default-on focus. An empty ID
    // takes a generated one, so the control still joins focus.
    FocusDisabled bool
    Color         Color
    // Colors sets the per-state colors. Color above sets only the resting
    // fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
    Colors      ColorSet
    ColorSelect Color
    Disabled    bool
    Invisible   bool
    Selected    bool
    // Sound overrides the theme's toggle cue for this instance
    // (issue #446). SoundDisabled suppresses it.
    Sound         SoundCue
    SoundDisabled bool
}
```

## 2. Write the factory function

Sig: `func WidgetName(cfg WidgetCfg) View`. The function:

1. **Takes a generated ID when `ID` is empty** — returns a `ViewFunc` that sets
   `cfg.ID = vw.autoLeaf("<kind>")` and calls the factory again. The
   `!cfg.FocusDisabled` guard stays only where focus is the one thing the ID is
   for; a widget that also keys scroll, state or inner IDs from it takes the
   leaf unconditionally. Resolve the leaf inside `GenerateLayout`
   (`cfg.ID = w.EffID(cfg.ID)`, then `ScopeID(cfg.ID, part)`), or in handlers
   via `ctx.EffID(leaf)` — never a relative leaf — and add the widget to
   `TestAutoIDEveryWidgetTwiceHasNoDuplicates`.
2. **Calls applyDefaults** — provides theme colors, sizes, and text styles for
   any field the user did not set
3. **Reads Opt[T] values** via `.Get(fallback)` to resolve "not set"
4. **Builds a Layout tree** — returns a `ContainerCfg`-based layout (usually
   `Row`, `Column`, or `Canvas`)
5. **Sets a11y** — role, state, label on the root shape
6. **Wires events** — OnClick, OnHover, OnChar, AmendLayout

```go
func Checkbox(cfg CheckboxCfg) View {
    if cfg.ID == "" && !cfg.FocusDisabled {
        return ViewFunc(func(vw *Window) View {
            cfg.ID = vw.autoLeaf("toggle")
            return Checkbox(cfg)
        })
    }
    applyToggleDefaults(&cfg)

    d := &defaultToggleStyle
    sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)
    radius := cfg.Radius.Or(d.Radius)

    boxColor := cfg.Colors.Base
    if cfg.Selected {
        boxColor = cfg.ColorSelect
    }

    txt := cfg.TextSelect
    txtStyle := cfg.TextStyle
    if !cfg.Selected {
        if cfg.TextUnselect == " " {
            txtStyle.Color = ColorTransparent
        } else {
            txt = cfg.TextUnselect
        }
    }

    content := make([]View, 0, 2)
    content = append(content, Row(ContainerCfg{
        Color:       boxColor,
        ColorBorder: cfg.Colors.Border,
        SizeBorder:  BorderPx(sizeBorder),
        Padding:     cfg.Padding,
        Radius:      RadiusPx(radius),
        Disabled:    cfg.Disabled,
        Invisible:   cfg.Invisible,
        HAlign:      HAlignCenter,
        VAlign:      VAlignMiddle,
        Content: []View{
            Text(TextCfg{Text: txt, TextStyle: txtStyle}),
        },
    }))

    if len(cfg.Label) > 0 {
        content = append(content,
            Text(TextCfg{Text: cfg.Label, TextStyle: cfg.TextStyleLabel}))
    }

    a11yState := AccessStateNone
    if cfg.Selected {
        a11yState = AccessStateChecked
    }

    colorFocus := cfg.Colors.Focus
    colorBorderFocus := cfg.Colors.BorderFocus
    colorHover := cfg.Colors.Hover
    colorClick := cfg.Colors.Click

    return Row(ContainerCfg{
        ID:         cfg.ID,
        Focusable:  !cfg.FocusDisabled,
        Disabled:   cfg.Disabled,
        Invisible:  cfg.Invisible,
        SizeBorder: NoBorder,
        Padding:    NoPadding,
        VAlign:     VAlignMiddle,
        A11YRole:   AccessRoleCheckbox,
        A11YState:  a11yState,
        A11YCfg: A11YCfg{
            A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.Label),
            A11YDescription: cfg.A11YDescription,
        },
        ClickOnSpace: true,
        // Plain OnClick is left-click only; any-button is OnAnyClick.
        OnClick:      cfg.OnClick,
        MinWidth:     cfg.MinWidth,
        OnHover:      /* hover highlight */,
        AmendLayout:  /* focus highlight */,
        Content:      content,
    })
}
```

### Key patterns

**OnClick + keyboard activation** — use `ContainerCfg` fields to wire standard
click semantics without per-frame closures:

```go
// Plain OnClick is left-click only; any-button is OnAnyClick.
OnClick: cfg.OnClick,

// Space/Enter keyboard activation (Focusable + ID required; an empty
// auto ID already fills the ID for focusable-by-default controls).
ClickOnSpace: true,
```

**Hover/focus feedback** — use `OnHover` for mouse hover, `AmendLayout` for
keyboard focus. `AmendLayout` runs every frame after sizing. Use it to update
child colors based on `w.IsFocus(layout.Shape.idKey())` — never the bare
`Shape.ID`, which is the leaf, not the identity.

**Inner IDs** — a composite widget's inner shapes need their own IDs. Compose
them with `gui.ScopeID(cfg.ID, "part")`, or `gui.ScopeIDN(cfg.ID, "row", i)`
when a loop index is what distinguishes siblings. Never concatenate by hand:
`make ergonomics-audit` fails on it, and the separator zoo it replaced is
documented in `docs/specs/widget-id-scoping.md`. If an inner shape only needs
the owner's focus state, set `Shape.focusOwner` instead of giving it an ID.

**a11yLabel helper** — `a11yLabel(userLabel, fallback)` returns the
user-supplied label if non-empty, otherwise the fallback. Set it on every
interactive widget. When the widget builds a `Shape` directly rather than
delegating to a `ContainerCfg`, use `cfg.a11yInfo(w, fallback)` instead. It is
the same pairing, promoted from the embedded `A11YCfg`. It returns the
`*accessInfo` the shape's `a11Y` field wants.

## 3. Theme defaults

Most widgets have a default style struct in `styles_widget.go`:

```go
// In styles_widget.go

type toggleStyle struct {
    // textStyleNormal and textStyleLabel stay lowercase; the rest keep
    // capitals even though the struct is unexported.
    textStyleNormal TextStyle
    textStyleLabel  TextStyle
    Padding         Padding
    Size            float32
    SizeBorder      float32
    Radius          float32
    // Colors holds the six per-state colors: Base, Hover, Click,
    // Focus, Border and BorderFocus. Extra colors a single widget
    // needs, like ColorSelect, stay as their own fields.
    Colors      ColorSet
    ColorSelect Color
}

var defaultToggleStyle = toggleStyle{...}
```

The style struct is unexported on purpose. Apps style a widget through the theme
roles and `Theme.With`, never by naming the struct, and no exported function or
field hands one out, so nothing outside `gui` can hold a value of it (#735,
#1235). Field case carries no API meaning on a type no other package can reach,
so most fields keep capitals; the theme tests read these structs by reflection.

And in the theme's `init()` or `buildTheme()` function, populate the light/dark
variants. The factory's `applyDefaults` function provides any field the user did
not set. The per-state colors resolve through `ColorSet`, with the flat `Color`
field as the `Base` shorthand:

```go
func applyToggleDefaults(cfg *CheckboxCfg) {
    d := &defaultToggleStyle
    cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
    if cfg.TextSelect == "" {
        cfg.TextSelect = "✓"
    }
    if !cfg.Padding.IsSet() {
        cfg.Padding = d.Padding
    }
    if cfg.TextStyle == (TextStyle{}) {
        cfg.TextStyle = d.textStyleNormal
    } else {
        cfg.TextStyle = mergeTextStyle(cfg.TextStyle, d.textStyleNormal)
    }
    // ... repeat for each style field
}
```

If your widget does not need custom theme entries, skip this step. Simple
widgets can use `guiTheme` colors directly.

## 4. Write tests

Test file: `gui/view_checkbox_test.go`. Test at minimum:

1. **Layout structure** — assert the generated Layout has the expected shape,
   axis, and children
2. **Config passthrough** — ID, Disabled, Selected flags propagate to the
   correct Shape
3. **Property rendering** — text content, colors, sizing reflect the config
4. **Accessibility** — role, state, label are set correctly on the root Shape

Use `generateViewLayout(view, &Window{})` to build a Layout tree headlessly (no
backend needed):

```go
func TestCheckboxIDPassthrough(t *testing.T) {
    w := &Window{}
    layout := generateViewLayout(
        Checkbox(CheckboxCfg{ID: "tg1", OnClick: noop}), w)
    if layout.Shape.ID != "tg1" {
        t.Errorf("ID: got %s", layout.Shape.ID)
    }
}

func TestCheckboxSelectedTextContent(t *testing.T) {
    w := &Window{}
    layout := generateViewLayout(Checkbox(CheckboxCfg{
        OnClick:      noop,
        Selected:     true,
        TextSelect:   "YES",
        TextUnselect: "NO",
    }), w)
    box := layout.Children[0]
    tc := box.Children[0].Shape.TC
    if tc == nil || tc.Text != "YES" {
        t.Errorf("text: got %v, want YES", tc)
    }
}
```

For interactive widgets, also test event handling with `NewTestWindow` and the
`Test*` methods — `TestRender`, `TestClick`, `TestKey`. They push real events
through the same dispatch the backend uses, with no run loop.
`NewTestWindow(t, cfg)` tears the window down when the test ends. A window built
with `NewWindow` in a test needs `t.Cleanup(w.WindowCleanup)`, or its animation
goroutine keeps ticking for the rest of the test binary. To catch a missed
cleanup, gate the package in `TestMain`:

```go
func TestMain(m *testing.M) { os.Exit(gui.RunTestsCheckingLeaks(m)) }
```

## 5. Add to showcase

In `examples/showcase/`, create a demo function and register it:

```go
// examples/showcase/demo_selection.go
func demoCheckbox(_ *gui.Window) gui.View {
    return gui.Column(gui.ContainerCfg{
        Padding: gui.PadAll(8),
        Spacing: gui.SpacingSmall,
        Content: []gui.View{
            gui.Checkbox(gui.CheckboxCfg{
                Label:    "Basic checkbox",
                OnClick:  func(ctx gui.EventCtx) {},
            }),
            gui.Checkbox(gui.CheckboxCfg{
                Label:    "Pre-selected",
                Selected: true,
                OnClick:  func(ctx gui.EventCtx) {},
            }),
            gui.Checkbox(gui.CheckboxCfg{
                Label:    "Disabled",
                Disabled: true,
                OnClick:  func(ctx gui.EventCtx) {},
            }),
        },
    })
}
```

Register in `examples/showcase/detail.go`:

```go
var componentDemos = map[string]func(*gui.Window) gui.View{
    // ...
    "checkbox": demoCheckbox,
    // ...
}
```

## 6. Verify

```bash
go test ./...                                # all tests
go vet ./...                                 # static analysis
go run ./tools/requiredid/cmd/requiredid ./...  # ID tag checks
make lint                                    # full lint (repo-pinned)
go run ./examples/showcase/                  # visual check
```

## Checklist

- [ ] `gui/view_<name>.go` — Cfg struct + factory function
- [ ] Cfg zero-initializable, Opt[T] for optional fields
- [ ] `gui:"auto"` on a stateful `ID`, with the generated-leaf branch in the
      factory; `gui:"required"` only where a generated value cannot work
- [ ] a11y role, state, label set on the root shape
- [ ] Keyboard/click semantics via `ClickOnSpace` / `ClickOnEnter` /
      `OnAnyClick` where appropriate
- [ ] Behaviour obeys [the UX specification](ux/README.md), with a row in
      `docs/ux/components.md` and cases in `gui/ux_conformance_test.go`
- [ ] Theme defaults in `styles_widget.go` (or skip if not needed)
- [ ] `apply<Name>Defaults` function for theme fallback
- [ ] `gui/view_<name>_test.go` — layout structure, config passthrough, a11y,
      property rendering tests
- [ ] `examples/showcase/demo_<name>.go` — demo function
- [ ] `examples/showcase/detail.go` — registered in `componentDemos`
- [ ] `go test ./...` passes
- [ ] `go run ./tools/requiredid/cmd/requiredid ./...` passes
- [ ] `make lint` passes
- [ ] `CHANGELOG.md` entry under `## [Unreleased]` (`make check` enforces it)
