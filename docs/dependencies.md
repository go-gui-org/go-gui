# Dependencies

Inventory of every Go module pulled in by go-gui. Source of truth:
[`go.mod`](../go.mod) (declarations) and [`go.sum`](../go.sum)
(content checksums).

Go toolchain pin: `go 1.26.0`.

## Direct Dependencies

| Module | Version | Purpose |
| ------ | ------- | ------- |
| `github.com/alecthomas/chroma/v2` | v2.27.0 | Syntax highlighting (`gui/highlight`). Linked only into an app that imports that package. |
| `github.com/ebitengine/purego` | v0.11.3 | cgo-free dynamic loading of libEGL and the OpenGL entry points (`gui/backend/internal/glbind`) for the native Linux and Windows backends. |
| `github.com/go-gui-org/go-glyph` | v1.32.0 | Text shaping + glyph rasterization. Required by every backend. |
| `github.com/go-pdf/fpdf` | v0.9.0 | PDF generation for the print-dialog backend. |
| `github.com/godbus/dbus/v5` | v5.2.4 | Linux native platform: notifications, portals. |
| `github.com/gopxl/beep/v2` | v2.1.1 | Audio decode + mixing (sound effects, music, mixer, fade) for `gui/audio`. |
| `github.com/jezek/xgb` | v1.3.1 | Pure-Go X11 windowing + events for the native Linux backend (`gui/backend/gl`). |
| `github.com/jfreymuth/pulse` | v0.1.3 | Pure-Go PulseAudio native-protocol client. Default Linux audio output sink (`gui/audio/output_pulse.go`), keeping `CGO_ENABLED=0` builds cgo-free. Needs a running PulseAudio/PipeWire server. |
| `github.com/rivo/uniseg` | v0.4.7 | UAX #29 grapheme segmentation for the input caret-motion fallback (`gui/grapheme.go`) and go-glyph. |
| `github.com/tdewolff/parse/v2` | v2.25.0 | CSS tokenizer for the SVG `<style>` / `style=""` cascade pipeline. |
| `github.com/yuin/goldmark` | v1.8.8 | Markdown parser (markdown widget + showcase docs). |
| `github.com/yuin/goldmark-emoji` | v1.0.6 | Goldmark extension: `:emoji:` shortcodes. |
| `golang.org/x/image` | v0.49.0 | Antialiased vector rasterization for the headless software renderer (`gui/backend/soft`). Also pulled in by go-glyph. |
| `golang.org/x/mod` | v0.44.0 | Module version parsing; imported by `requiredid` analyzer. |
| `golang.org/x/sys` | v0.51.0 | Win32 + WGL syscalls for the native Windows backend (`gui/backend/gl`, `winkey`). |
| `golang.org/x/tools` | v0.54.0 | `go/analysis` framework for the `requiredid` analyzer (`tools/`). |

## Indirect Dependencies

Pulled in transitively; listed for completeness.

| Module | Version | Pulled in by |
| ------ | ------- | ------------ |
| `github.com/dlclark/regexp2/v2` | v2.15.1 | chroma |
| `github.com/ebitengine/oto/v3` | v3.5.1 | gopxl/beep (audio output). Used on Windows/macOS, and on Linux only under `-tags otoaudio` (ALSA, cgo). |
| `github.com/go-text/typesetting` | v0.3.5 | go-glyph (pure-Go text shaping) |
| `github.com/hajimehoshi/go-mp3` | v0.3.4 | gopxl/beep (MP3 decode) |
| `github.com/icza/bitio` | v1.1.0 | mewkiz/flac (FLAC decode) |
| `github.com/jfreymuth/oggvorbis` | v1.0.6 | gopxl/beep (Vorbis decode) |
| `github.com/mewkiz/flac` | v1.0.14 | gopxl/beep (FLAC decode) |
| `github.com/mewkiz/pkg` | v0.0.0-20261125230257-7bcffafe131e | mewkiz/flac (FLAC decode) |
| `github.com/mewpkg/term` | v0.0.0-20241026122259-37a80af23985 | mewkiz/pkg (FLAC decode error output) |
| `github.com/pkg/errors` | v0.9.1 | gopxl/beep (audio) |
| `golang.org/x/mobile` | v0.0.0-20261210021432-8278c22f72ca | gobind tool (Android AAR builds) |
| `golang.org/x/sync` | v0.25.0 | x/tools |
| `golang.org/x/text` | v0.45.0 | misc. text processing (transitive) |

## Updating

```bash
go get <module>@<version>
go mod tidy
```

Example:

```bash
go get github.com/go-gui-org/go-glyph@v1.32.0
go mod tidy
```

After updating dependencies, regenerate this file:

```bash
make deps-doc
```

## Local go-glyph Workflow

Day-to-day text work often runs against a sibling checkout at
`~/Documents/github/go-glyph`. Wire it in with a `go.work` file at the repo
root (not committed, see CONTRIBUTING.md):

```bash
go work init .
go work use ../go-glyph
```

The local build compiles the working copy directly, so no `replace` directive
is needed. `go.mod` carries none, so CI fetches the tagged module.

## Verification

Pre-commit checks (PostToolUse hook runs lint-fix + tests on every
`.go` edit; reproduce manually with the repo gates):

```bash
make check      # fast gate: vet, doc generation, format, audits
make prepush    # full gate: check + race tests, cross-lint, cross-compile
```

Commit `go.mod` and `go.sum` together whenever either changes.
