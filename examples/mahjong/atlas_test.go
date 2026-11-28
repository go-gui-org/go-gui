package main

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
	"github.com/go-gui-org/go-gui/gui/svg"
)

// Every game face must have a symbol in the atlas, and its standalone
// document must parse and tessellate to visible paths with the real SVG
// parser.
func TestAtlasHasEveryFace(t *testing.T) {
	t.Parallel()
	p := svg.New()
	for f := range engine.FaceCount {
		doc := faceSVG[f]
		if !strings.Contains(doc, `<symbol id="`+f.ID()+`"`) {
			t.Errorf("%s: document does not carry its symbol", f.ID())
			continue
		}
		parsed, err := p.ParseSvg(doc)
		if err != nil {
			t.Errorf("%s: parse: %v", f.ID(), err)
			continue
		}
		// dragon-white is blank in the upstream art on purpose.
		if f == engine.DragonWhite {
			continue
		}
		if len(p.Tessellate(parsed, 1)) == 0 {
			t.Errorf("%s: no visible paths", f.ID())
		}
	}
}

func TestAtlasSymbolIDs(t *testing.T) {
	t.Parallel()
	ids := atlasSymbolIDs(tileAtlas)
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("duplicate symbol %q", id)
		}
		seen[id] = true
	}
	for _, id := range []string{symbolFront, symbolBack, "tile-blank", "man-5-red", "pin-5-red", "sou-5-red"} {
		if !seen[id] {
			t.Errorf("atlas lacks %q", id)
		}
	}
	if want := int(engine.FaceCount) + 6; len(ids) != want {
		t.Errorf("%d symbols, want %d", len(ids), want)
	}
}

func TestSymbolSourceErrors(t *testing.T) {
	t.Parallel()
	if _, err := symbolSource(tileAtlas, "no-such-tile"); err == nil {
		t.Error("missing symbol: want error")
	}
	if _, err := symbolSource(`<symbol id="x">`, "x"); err == nil {
		t.Error("unclosed symbol: want error")
	}
}

// The atlas keeps the CC0 notice for the upstream art.
func TestAtlasLicenseNotice(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"FluffyStuff/riichi-mahjong-tiles", "CC0 1.0"} {
		if !strings.Contains(tileAtlas, want) {
			t.Errorf("atlas header lacks %q", want)
		}
	}
}
