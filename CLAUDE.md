# CLAUDE.md

Guidance for Claude Code (claude.ai/code) in this repo.

The project name is **Go-Gui** in prose, docs and UI text. Lowercase `go-gui` is
for import paths, module names and URLs.

## Commands

```
make prepush                    # full gate (race, cross-lint, cross-compile, coverage, export audit)
                                # .githooks/pre-push runs prepush, and skips a tree
                                # that already passed
make check                      # fast gate (vet, deps-doc, large-files, generate/tidy/fmt-md/changelog checks, ergonomics-audit gates)
make ergonomics-audit           # focus/callbacks/opt/ids/literals/theme/a11y/visual/deadcfg gates
make export-audit               # exported surface (advisory in-repo)
git config core.hooksPath .githooks  # enable tracked hooks
```

Gate failures that are environment state, not code:

- `Error: parallel golangci-lint is running` — an interrupted `make prepush`
  left a lock. Re-run before reading the diff. `make prepush` outlives a
  foreground tool timeout, so run it in the background.
- `export data version N is greater than maximum supported` from the Claude Code
  hooks (`tools/claudehook`) — they call `golangci-lint` from `PATH`, not the
  pinned `.bin/` copy. Install the version in `tools/lint/go.mod`. Rebuilding
  the old version with a newer Go does not fix it.
- `make deps-doc` warns on a new indirect dependency until it is added to
  `indirectPulledBy` in `tools/depsdoc/main.go`.

## Architecture

Immediate-mode pipeline. No virtual DOM, no diffing.

- **Packages stay flat.** Only leaf subsystems (`svg/`, `datagrid/`,
  `markdown/`, `backend/`, …) get subpackages; `gui/` holds widget factories,
  layout, theme, animation, event dispatch, state. No test backend package —
  tests run with nil injected interfaces.
- **`View`** is an interface (`Content() []View`,
  `GenerateLayout(*Window) Layout`). Factories return `View`, not `*Layout`;
  `*Layout` does not implement it. Tests reach a widget's shape via
  `v.GenerateLayout(w).Shape`.
- **State:** one typed slot per window, no globals or closures.
  `gui.State[T](w)` type-asserts and **panics** on a type mismatch.
- **Sizing:** a `FillFill` root fills the window (min=max seed in
  `updateLayout`).
- **Injected interfaces** (nil in tests): `TextMeasurer` (glyph metrics),
  `SvgParser`, `NativePlatform` (dialogs, notifications, print, a11y, IME,
  titlebar).
- **`glyph`** (text shaping) is a versioned module; a `go.work`
  (`use (. ../go-glyph)`) points local builds at `~/Documents/github/go-glyph`.
  No `replace` directive. For text work check glyph first. The glyph root
  package is pure Go (`go-text/typesetting` HarfBuzz port, `x/image/vector`); do
  not describe go-gui text as "HarfBuzz + FreeType" or a native text engine. cgo
  comes only from the iOS and Android backends and the opt-in `-tags hunspell` /
  `-tags otoaudio` builds, not from text.

## Widget and API rules (short form)

These rules apply to all code that calls `gui`, including `examples/` and the
sibling repos. The full rules, internals and failure modes are in
`gui/CLAUDE.md`. Claude Code loads that file when you work under `gui/`. Read it
before you change a widget, identity, theme, event or layout-hook code.

- **Cfg and callbacks.** Every widget takes a zero-initializable `*Cfg`.
  Callbacks are `func(EventCtx)`. Examples: `docs/dx-cheat-sheet.md`.
- **Focus.** Focus needs `Focusable` **and** a non-empty `ID`. Input controls
  are focusable by default. To opt out, set `FocusDisabled`. Never set
  `Focusable: false`.
- **Auto IDs.** An `ID` tagged `gui:"auto"` may be empty: the widget takes a
  generated leaf (`~input3`) from scope, kind and count (#881). Use an explicit
  ID when code names the widget, or when a same-kind widget can appear before
  it. Never write a `~` ID by hand.
- **Identity.** Public APIs (`SetFocus`, `FindByID`, `Test*`) take the
  **effective** ID: the leaf joined to its ID-bearing ancestors. Compose IDs
  with `gui.ScopeID` / `gui.ScopeIDN`, never by hand. Read an effective ID back
  with `w.ResolveID`; do not spell it.
- **Accessibility.** Set `A11YLabel` / `A11YDescription` through the embedded
  `A11YCfg`. Never redeclare them on a Cfg.
- **Opt, colors, literals.** Use `Opt[T]` only for a primitive whose zero value
  is a real choice (`ScrollbarCfg.GapEdge`). `Color`, `Padding`, `Sizing`,
  `Spacing`, `Radius` and `Border` flag themselves: build them with their
  constructors or roles (`RGB`, `PadAll`, `FillFit`, `SpacingMedium`,
  `RadiusMedium`, `BorderThin`), never raw literals. On a Cfg, use plain
  `Color`, not `Opt[Color]`.
- **Visual roles.** Never write a de-emphasis alpha, a label size step or a
  control text inset at a call site. Use the `Theme` roles
  (`docs/style-guide.md`). A structural wrapper sets `SizeBorder: NoBorder`.
- **Events.** Nothing is consumed for you. A callback that acts on an event
  calls `ctx.Consume()`.
- **Frame lock.** `AmendLayout` runs under `w.mu`. Do not call `SetFocus`,
  `SetView` or other window-mutating APIs from it; use
  `ctx.Window.QueueCommand`. To move an element that has children, use the float
  fields, not `AmendLayout`.
- **Theme.** Outside generation, read `w.Theme()`. Key on `Theme.id`, never
  `Theme.Name`. Never add an initializer to a `default*Style` var.
- **Debug first.** Before you audit a layout by hand, run with `GOGUI_DEBUG=1`.
  In tests, assert `w.TestFindings(mask)`.
- **Mouse coordinates.** In `OnClick`/`OnHover`/`OnMouseLeave`,
  `e.MouseX`/`e.MouseY` are shape-local. In `MouseLock` callbacks they are
  window-absolute: subtract the shape's `X`/`Y` captured at lock time.
- **`examples/get_started` stays minimal.** A new feature gets its own
  `examples/<feature>/` (`main.go`, `main_test.go`, `README.md`). Its `OnClick`
  and the README snippet that quotes it omit `ctx.Consume()` on purpose — a
  first-impression choice, harmless there because the focusable button already
  marks the press handled. Do not add it back or flag it.

## UX specification

`docs/ux/` states how a widget behaves: keys, focus, popups, cursors and states.
Read it before you add or change widget behaviour. `gui/ux_conformance_test.go`
enforces it. Never add a new widget to `uxKnownGaps`.

## Design before code

**For any change that adds or reshapes API surface, present candidate designs
first and stop.** Applies to a new widget, a new `Cfg` field or exported
function, a change to layout/event/identity semantics, anything warranting a
`docs/specs` entry, and any task whose issue does not already fix the approach.
A bug fix at a known site, a test, or a doc edit skips this.

The pre-code deliverable is:

1. A table of 2-3 candidate designs, one row each, with the tradeoffs that
   separate them (allocation cost, exported surface added, migration burden on
   the siblings, how it fails when misused).
2. The one to pick, named, with the reason.
3. What is **explicitly rejected** and why — the alternatives discarded, not
   only the ones carried forward.

Then stop and wait. Do not write code, do not scaffold, do not "start with the
uncontroversial part". A rejected direction already built is wasted work.
Rejections belong in the issue and later in the `docs/specs` entry, so the next
reader does not re-propose them (`## Rejected Approaches` is the long-lived
form).

**Number implementation steps explicitly.** Never "in reverse order", "the
opposite of the above", or "same as before but backwards" — spell out step 1, 2,
3 in execution order.

## Definition of done

**Every user-facing change carries a `CHANGELOG.md` entry under
`## [Unreleased]`, written in the same pass as the code — not as cleanup before
a release.** Match the existing format: a Keep a Changelog section (`### Added`
/ `### Changed` / `### Fixed`), a bolded one-line summary, the issue or PR
number, and prose on what now happens and why it matters. A breaking change goes
under `### Changed` as `- **BREAKING: <what> (#N)**` with the migration spelled
out. User-facing means the exported surface, observable behaviour, or a
documented default. `make check` runs `changelog-entry-check`, which fails a
branch that changes exported declarations or release packaging without touching
`CHANGELOG.md`; the escape hatch is `changelog: skip` in a commit message.

**Code quoted in a doc is wrapped in `doc:snippet` markers and pinned by a
test.** A guide that pastes Go so a reader can copy it compiling must quote a
marked region byte-for-byte, never paraphrase it:

```go
// doc:snippet-begin <name>
...
// doc:snippet-end <name>
```

Enforcement is per-guide, not automatic.
`examples/showcase/sound_snippet_test.go` is the working example — it hardcodes
one source file, one marker name and the guides that quote it, and fails when
the two drift either way. **A new snippet needs its own test, or that test
generalized to take a table of (source, marker, guides).** Markers alone check
nothing.

**A plan lists its doc updates as deliverables, beside the tests.** For a
feature: the example directory and its README, the top-level `README.md` entry,
the `CHANGELOG.md` entry, and status rows in the feature docs it touches. Docs
left to a later polish pass go stale.

**A new `Cfg` field ships with three things in the same PR.** A doc comment (a
field whose name does not say it all, such as a default, a unit, a callback
timing or an interaction with another field), a row in the widget's guide
`examples/showcase/docs/widget_*.md`, and the wiki text where the wiki names the
widget. A field with a bare name (`ID`, `Width`, `Color`) needs no comment.
Behaviour that the comment states is read from the source, not from the field
name (#1534).

**A PR is not pushed while anything that describes the change disagrees with
it.** Before pushing, grep every identifier the change adds, removes or changes
in `gui/` doc comments, `docs/`, `examples/` (code, READMEs, the showcase demos
and `examples/showcase/docs/`), `CHANGELOG.md` and the wiki (`../go-gui.wiki`).
Fix each place that is now wrong in the same PR. Compile any Go a guide quotes.
The wiki is a separate repo that the maintainer pushes: the PR description names
the wiki commit.

## Coding Conventions

- **No variable shadowing.** Never `:=` redeclare a var from an outer scope. Use
  `=`, or pick a distinct name.
- **Minimal scoped diffs.** Touch only what the request needs. No cosmetic
  comment/formatting churn, no drive-by edits. Rename/regex passes must not
  alter comment prose (for example, apostrophes in possessives).
- **Sweep the defect class, not the one site.** When a review flags a wrong
  helper call, an unbounded map, a missing guard or a similar defect, grep every
  construct of the same shape in the package before calling it fixed.
- **Search the repo's own spelling before calling something un-idiomatic.** An
  absent `math.IsNaN` proves nothing: layout and scroll code guard with
  `f32IsFinite` (`gui/math.go`). Grep the repo helper and the files in question.
- **Exported API.** Keep app-facing exports even with zero internal callers —
  apps call them. Internal-authoring scaffolding with no callers in go-gui or
  the siblings may go. Pre-1.0 a removal is a compile error in a sibling's CI,
  not a silent break.
- **Deprecation marks entry points only:** the constructor and its `Cfg`, plus a
  file-header note. Marking payload types (`RenderCmd` data, flags) makes
  staticcheck SA1019 fire across every backend that must keep working until
  removal. Run `golangci-lint` right after adding the markers.

## Verification

- Rebuild AND run the relevant tests before claiming a fix works. Never report
  success on an unverified change. State failures plainly with the output; if a
  step was skipped, say so.
- **Visual claims get recorded, not read.** `gui/golden_test.go` builds a
  widget, drives the real frame pipeline and diffs the emitted `[]RenderCmd`
  against `gui/testdata/goldens/`, in both `ThemeDark` and `ThemeLight`.
  Re-record with `go test ./gui/ -run TestGolden -update` **after reading the
  diff**. Reading source is not equivalent: `GenerateLayout` output is taken
  before `layoutDisables` and before arrange, so it shows neither inherited
  `Disabled` nor resolved geometry. Add a case for any widget whose appearance a
  change can move; set `focusID` on it to record a focus state.
- After touching the exported surface of `gui/`, run `make export-audit`: every
  export must be referenced from outside `gui/` or carry a `// exportaudit:keep`
  marker. The consumer scan is authoritative, the in-repo run advisory;
  `internal`-class exports are accepted by policy.
  (`docs/specs/exportaudit-surface-policy.md`)
- Native/CGo or focus/activation bugs: confirm root cause with instrumented
  logging (evidence) before editing. Reproduce before, verify the symptom gone
  after. Never leave the app non-launching. See `gui/backend/CLAUDE.md` for the
  two-sided logging technique.
- CI signals: distinguish runner noise (CPU variance, ns/op jitter) from real
  regressions. Alloc gates stay hard, timing gates are advisory.
- Before reviewing or editing a branch, confirm it is rebased on the current
  base branch. If stale, update first.

### Cross-repo root-causing

**A fix that does not hold is a signal the state lives in another module.**
Before a second fix at the same site, trace the state into the module that owns
it (go-glyph, a sibling) instead of patching the caller again. go-gui CI failing
with `updates to go.mod needed` is this case: CI builds against go-glyph main
(`.github/actions/setup-go-glyph`, no `ref:`), not the `go.mod` pin.

## Rejected Approaches

- **WebGPU backend** — explored and rejected. Do not re-propose.
  `gui/backend/gl/` already has no cgo (X11 via xgb, EGL via purego, Win32 via
  syscall).
- **Current CGo state:** `CGO_ENABLED=0 go build ./...` is green on Linux,
  Windows and darwin/arm64 for the whole module. The macOS backend calls AppKit
  and Metal through purego (decided in #1304, ported in six steps, the renderer
  last in #1323). darwin/amd64 is dropped: it stops at link
  (`gui/backend/run_darwin_amd64.go`). Do not re-propose cgo on macOS or a
  second `!cgo` backend. Per-frame purego rules are in `gui/backend/CLAUDE.md`.
  iOS and Android keep cgo. On iOS that is only the UIKit shell (`ios_app.m`)
  and purego's own need for cgo there: iOS draws with the macOS renderer,
  `gui/backend/internal/mtldraw` (#1342). Do not re-propose a second iOS
  renderer.

Full history and rationale in `docs/specs/cgo-free-backend-feasibility.md`.

- **Deferred (typed) views and an auto-ID sweep for allocation** — spiked on
  Button 2026-10-06, dropped. Gain was 1–2 allocs per widget; splitting work
  between factory and generation caused two bugs on Button alone (a label frozen
  to the factory-time theme, a cached view rebuilt on theme flips). For
  allocation work, profile a real frame (`examples/benchmark -memprofile`) and
  fix the top allocators.
- **Vanity import paths (`go-gui.com/<repo>`)** — evaluated 2026-10-10, skipped.
  Payoff comes only on a move off GitHub; cost is breaking every importer across
  the siblings. Re-open only if a host move is planned.

## Planning and specs

- Planning is GitHub issues plus labels (`type/*`, per-repo `area/*`). No
  Project board (deleted 2026-08-26) and no `ROADMAP.md` in go-gui or go-glyph.
  go-edit and go-term keep theirs: there it is the only live phase plan.
- Issue first, spec after. `docs/specs/` records why a landed decision was made.
  Each spec opens with `Issue #N. Status: **…**`.
- Exception: a large multi-phase effort may be checked in as a spec while
  unbuilt (`Status: **planned**`) with a phasing table updated in each phase's
  PR — `docs/specs/visual-refresh.md` is the model.

## GitHub CLI section

- Before saying a PR 'closes' an issue, check
  `gh pr view <n> --json closingIssuesReferences`.
- Before saying a repo 'needs no release', compare git tags against
  `gh release list`. Tags and release objects are different things.
