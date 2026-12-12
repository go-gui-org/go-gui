# Spec: toggle group

Issue #1483 (items 30, 47, 51 of #1415). Status: **implemented** (unreleased).

## Problem

`RadioButtonGroup` mixed two things: the shared selection state of a set of
options, and one way to lay them out as radios. A set of switches, a checkbox
list or a toolbar of toggle buttons had to wire the same state by hand at every
call site: a closure per option that carries its value, the option IDs, the
group's a11y role and sound forwarding.

## Decision

The issue was done in three PRs, in this order:

1. **#51 naming (#1484).** `Checkbox`, `CheckboxCfg` and `LabeledCheckbox` are
   the primary names. `Toggle`, `ToggleCfg` and `LabeledToggle` are deprecated
   aliases, removed in the next minor release.
2. **#47 toggle button (#1485).** `ButtonCfg.Icon` and
   `ToggleButton(ToggleButtonCfg)`, with the new `AccessRoleToggleButton` mapped
   on every backend.
3. **#30 toggle group (this spec).** One widget owns the group semantics for
   every kind of option.

```go
gui.ToggleGroupRow(gui.ToggleGroupCfg{
    ID:       "align",
    Kind:     gui.ToggleGroupButton,
    Value:    app.Align,
    Options:  []gui.ToggleOption{...},
    OnSelect: func(v string, ctx gui.EventCtx) { ... },
})
```

- `Kind` picks the control per option: `ToggleGroupRadio` (zero value),
  `ToggleGroupCheckbox`, `ToggleGroupSwitch`, `ToggleGroupButton`.
- Single selection reads `Value`. `Multiple` reads `Values`. `OnSelect` always
  reports the one clicked value, and the app toggles its set. The group does not
  build a new slice per click, and the app keeps the order it wants.
- A radio group is single-select whatever `Multiple` says: two selected radios
  in one group break the radio role's contract.
- The group role is `AccessRoleRadioGroup` for radios and `AccessRoleGroup` for
  the other kinds. Each option reports its own role and state: a radio reports
  `AccessStateSelected`, the other kinds `AccessStateChecked`.
- Option values must be unique. Selection compares values, so options that share
  a value (two empty values, for example) all show as selected. The radio group
  compared values the same way before the rework.
- Option IDs are `ScopeIDN(owner, "opt", i)` from the resolved group ID, as the
  radio group did. An ID-less group takes a `~togglegroup` leaf. The container
  carries the group's ID, so `FindByID` and `ResolveID` find the group. The
  radio group did not before the rework.
- Explicit `Options` are not capped. Only the `Items` shorthand is capped at
  `maxDataConvLen`, as before the rework.
- `Layout func([]View) View` arranges the option views inside the group box. The
  axis comes from the factory: `ToggleGroupRow` or `ToggleGroupColumn`, as
  `RadioButtonGroupRow`/`Column` already did. `Axis` constants are unexported,
  so a field would have needed a new exported enum for two values.
- Spacing defaults to Medium (sibling controls), and to Small for the Button
  kind, whose buttons read as one toolbar.
- `RadioButtonGroupRow`/`Column` keep their API. They map their Cfg onto
  `ToggleGroupCfg` and call the same builder with the leaf kind `radiogroup`, so
  generated IDs do not move. The golden `radio_group_titled` was recorded before
  the change and did not move after it.

## Rejected Approaches

- **A value helper (`ToggleGroupState{Value, OnSelect}` with `Is`/`Select`) that
  the app places controls around.** It moves the closures and the a11y wiring
  back to every call site, and a missed wire is silent.
- **No shared state; a `ToggleButtonGroup` next to `SegmentedControl`.** It does
  not answer #30: switch and checkbox groups stay hand-wired.
- **Folding `SegmentedControl` into `ToggleGroup`.** Its one-tab-stop track and
  arrow-key model differ from per-option focus. It stays a separate widget;
  `ToggleGroupButton` is the per-option-focus variant.
- **Exporting `ButtonCfg.Selected`.** It reverses #741 (selection belongs to the
  owning widget) and leaves the a11y state to the app. `ToggleButton` sets it
  instead.
- **Reusing the bare name `Toggle` for a new widget.** A removed then re-added
  name with another meaning compiles silently in old code.
- **A debug finding for `Kind: ToggleGroupRadio` with `Multiple`.** Planned,
  dropped: no existing category fits a Cfg-combination check, and a new exported
  category for one case costs more than the documented rule (radio stays
  single-select).
