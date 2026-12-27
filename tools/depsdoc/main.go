// depsdoc generates docs/dependencies.md from go.mod, keeping version
// numbers current while preserving human-written purpose and provenance
// annotations.
//
// Usage:
//
//	go run ./tools/depsdoc/ [-w]
//
// Without -w, output is written to stdout.  With -w, docs/dependencies.md
// is updated in place.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
)

var write = flag.Bool("w", false, "write docs/dependencies.md in place")

func main() {
	flag.Parse()
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "depsdoc: %v\n", err)
		os.Exit(1)
	}
}

// directPurpose maps direct-dependency modules to a short purpose string.
var directPurpose = map[string]string{
	"github.com/go-gui-org/go-glyph":  "Text shaping + glyph rasterization. Required by every backend.",
	"github.com/jezek/xgb":            "Pure-Go X11 windowing + events for the native Linux backend (`gui/backend/gl`).",
	"github.com/ebitengine/purego":    "cgo-free dynamic loading of libEGL and the OpenGL entry points (`gui/backend/internal/glbind`) for the native Linux and Windows backends.",
	"github.com/gopxl/beep/v2":        "Audio decode + mixing (sound effects, music, mixer, fade) for `gui/audio`.",
	"github.com/jfreymuth/pulse":      "Pure-Go PulseAudio native-protocol client. Default Linux audio output sink (`gui/audio/output_pulse.go`), keeping `CGO_ENABLED=0` builds cgo-free. Needs a running PulseAudio/PipeWire server.",
	"github.com/rivo/uniseg":          "UAX #29 grapheme segmentation for the input caret-motion fallback (`gui/grapheme.go`) and go-glyph.",
	"github.com/tdewolff/parse/v2":    "CSS tokenizer for the SVG `<style>` / `style=\"\"` cascade pipeline.",
	"github.com/alecthomas/chroma/v2": "Syntax highlighting (`gui/highlight`). Linked only into an app that imports that package.",
	"github.com/yuin/goldmark":        "Markdown parser (markdown widget + showcase docs).",
	"github.com/yuin/goldmark-emoji":  "Goldmark extension: `:emoji:` shortcodes.",
	"github.com/go-pdf/fpdf":          "PDF generation for the print-dialog backend.",
	"github.com/godbus/dbus/v5":       "Linux native platform: notifications, portals.",
	"golang.org/x/image":              "Antialiased vector rasterization for the headless software renderer (`gui/backend/soft`). Also pulled in by go-glyph.",
	"golang.org/x/mod":                "Module version parsing; imported by `requiredid` analyzer.",
	"golang.org/x/sys":                "Win32 + WGL syscalls for the native Windows backend (`gui/backend/gl`, `winkey`).",
	"golang.org/x/tools":              "`go/analysis` framework for the `requiredid` analyzer (`tools/`).",
}

// indirectPulledBy maps indirect-dependency modules to what pulls them in.
var indirectPulledBy = map[string]string{
	"github.com/dlclark/regexp2":     "chroma",
	"github.com/dlclark/regexp2/v2":  "chroma",
	"github.com/ebitengine/oto/v3":   "gopxl/beep (audio output). Used on Windows/macOS, and on Linux only under `-tags otoaudio` (ALSA, cgo).",
	"github.com/go-text/typesetting": "go-glyph (pure-Go text shaping)",
	"github.com/hajimehoshi/go-mp3":  "gopxl/beep (MP3 decode)",
	"github.com/icza/bitio":          "mewkiz/flac (FLAC decode)",
	"github.com/jfreymuth/oggvorbis": "gopxl/beep (Vorbis decode)",
	"github.com/mewkiz/flac":         "gopxl/beep (FLAC decode)",
	"github.com/mewkiz/pkg":          "mewkiz/flac (FLAC decode)",
	"github.com/mewpkg/term":         "mewkiz/pkg (FLAC decode error output)",
	"github.com/pkg/errors":          "gopxl/beep (audio)",
	"github.com/rivo/uniseg":         "grapheme segmentation (chroma/glyph)",
	"golang.org/x/image":             "go-glyph (pure-Go rasterization)",
	"golang.org/x/mobile":            "gobind tool (Android AAR builds)",
	"golang.org/x/sync":              "x/tools",
	"golang.org/x/text":              "misc. text processing (transitive)",
}

func run() error {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return fmt.Errorf("reading go.mod: %w", err)
	}

	f, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return fmt.Errorf("parsing go.mod: %w", err)
	}

	goVersion := ""
	if f.Go != nil {
		goVersion = f.Go.Version
	}

	extract := func(reqs []*modfile.Require) []modver {
		var out []modver
		for _, r := range reqs {
			v := r.Mod.Version
			if v == "" {
				v = "(pseudo)"
			}
			out = append(out, modver{path: r.Mod.Path, version: v})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
		return out
	}

	// Separate direct from indirect based on the Indirect flag set by the
	// modfile parser from // indirect comments.
	var directRaw, indirectRaw []*modfile.Require
	for _, r := range f.Require {
		if r.Indirect {
			indirectRaw = append(indirectRaw, r)
		} else {
			directRaw = append(directRaw, r)
		}
	}
	direct := extract(directRaw)
	indirect := extract(indirectRaw)

	var b strings.Builder

	b.WriteString("# Dependencies\n\n")
	b.WriteString("Inventory of every Go module pulled in by go-gui. Source of truth:\n")
	b.WriteString("[`go.mod`](../go.mod) (declarations) and [`go.sum`](../go.sum)\n")
	b.WriteString("(content checksums).\n\n")
	fmt.Fprintf(&b, "Go toolchain pin: `go %s`.\n\n", goVersion)

	// Direct deps table.
	b.WriteString("## Direct Dependencies\n\n")
	b.WriteString("| Module | Version | Purpose |\n")
	b.WriteString("| ------ | ------- | ------- |\n")
	for _, m := range direct {
		purpose, ok := directPurpose[m.path]
		if !ok {
			purpose = "⚠ UNKNOWN — update directPurpose map in tools/depsdoc/main.go"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", m.path, m.version, purpose)
	}

	// Indirect deps table.
	b.WriteString("\n## Indirect Dependencies\n\n")
	b.WriteString("Pulled in transitively; listed for completeness.\n\n")
	b.WriteString("| Module | Version | Pulled in by |\n")
	b.WriteString("| ------ | ------- | ------------ |\n")
	for _, m := range indirect {
		pulledBy, ok := indirectPulledBy[m.path]
		if !ok {
			pulledBy = "⚠ UNKNOWN — update indirectPulledBy map in tools/depsdoc/main.go"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", m.path, m.version, pulledBy)
	}

	// Static sections.
	b.WriteString("\n## Updating\n\n")
	b.WriteString("```bash\n")
	b.WriteString("go get <module>@<version>\n")
	b.WriteString("go mod tidy\n")
	b.WriteString("```\n\n")
	b.WriteString("Example:\n\n")
	b.WriteString("```bash\n")
	glyphVersion := ""
	for _, m := range direct {
		if m.path == "github.com/go-gui-org/go-glyph" {
			glyphVersion = m.version
		}
	}
	fmt.Fprintf(&b, "go get github.com/go-gui-org/go-glyph@%s\n", glyphVersion)
	b.WriteString("go mod tidy\n")
	b.WriteString("```\n\n")
	b.WriteString("After updating dependencies, regenerate this file:\n\n")
	b.WriteString("```bash\n")
	b.WriteString("make deps-doc\n")
	b.WriteString("```\n\n")

	b.WriteString("## Local go-glyph Workflow\n\n")
	b.WriteString("Day-to-day text work often runs against a sibling checkout at\n")
	b.WriteString("`~/Documents/github/go-glyph`. Wire it in with a `go.work` file at the repo\n")
	b.WriteString("root (not committed, see CONTRIBUTING.md):\n\n")
	b.WriteString("```bash\n")
	b.WriteString("go work init .\n")
	b.WriteString("go work use ../go-glyph\n")
	b.WriteString("```\n\n")
	b.WriteString("The local build compiles the working copy directly, so no `replace` directive\n")
	b.WriteString("is needed. `go.mod` carries none, so CI fetches the tagged module.\n\n")

	b.WriteString("## Verification\n\n")
	b.WriteString("Pre-commit checks (PostToolUse hook runs lint-fix + tests on every\n")
	b.WriteString("`.go` edit; reproduce manually with the repo gates):\n\n")
	b.WriteString("```bash\n")
	b.WriteString("make check      # fast gate: vet, doc generation, format, audits\n")
	b.WriteString("make prepush    # full gate: check + race tests, cross-lint, cross-compile\n")
	b.WriteString("```\n\n")
	b.WriteString("Commit `go.mod` and `go.sum` together whenever either changes.\n")

	// Check for unknown modules.
	unknown := false
	for _, m := range direct {
		if _, ok := directPurpose[m.path]; !ok {
			fmt.Fprintf(os.Stderr, "depsdoc: WARNING: direct module %q not in directPurpose map\n", m.path)
			unknown = true
		}
	}
	for _, m := range indirect {
		if _, ok := indirectPulledBy[m.path]; !ok {
			fmt.Fprintf(os.Stderr, "depsdoc: WARNING: indirect module %q not in indirectPulledBy map\n", m.path)
			unknown = true
		}
	}

	out := b.String()
	if *write {
		// #nosec G306 — standard 0644 for generated docs
		if err := os.WriteFile("docs/dependencies.md", []byte(out), 0o644); err != nil {
			return fmt.Errorf("writing docs/dependencies.md: %w", err)
		}
		fmt.Println("docs/dependencies.md updated.")
	} else {
		fmt.Print(out)
	}

	if unknown {
		fmt.Fprintln(os.Stderr, "\ndepsdoc: update the maps in tools/depsdoc/main.go to resolve warnings above.")
	}

	return nil
}

type modver struct {
	path, version string
}
