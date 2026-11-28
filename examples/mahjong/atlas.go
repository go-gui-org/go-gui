package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
)

// tileAtlas is the consolidated tile art: one <symbol> per face, built by
// internal/genatlas from the CC0 FluffyStuff tiles. It is the only
// artwork source; nothing is rasterized ahead of time, because go-gui
// renders SVG directly.
//
//go:embed assets/tiles.svg
var tileAtlas string

// Extra atlas symbols that are not game faces.
const (
	symbolFront = "tile-front"
	symbolBack  = "tile-back"
)

// faceSVG holds one small SVG document per face. Each document copies
// one symbol out of the atlas into its own <defs> and draws it with
// <use>, so a tile view parses only the art it shows. The strings are
// built once at start-up and never change, so go-gui's SVG cache (keyed
// on the source) keeps one parsed copy per face.
var faceSVG = func() [engine.FaceCount]string {
	var out [engine.FaceCount]string
	for f := range engine.FaceCount {
		doc, err := symbolDoc(tileAtlas, f.ID())
		if err != nil {
			panic(err) // the atlas is embedded; atlas_test.go guards this
		}
		out[f] = doc
	}
	return out
}()

// symbolDoc returns a standalone SVG document that shows the symbol id
// from atlas.
func symbolDoc(atlas, id string) (string, error) {
	sym, err := symbolSource(atlas, id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.Grow(len(sym) + 160)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 400"><defs>`)
	b.WriteString(sym)
	b.WriteString(`</defs><use href="#`)
	b.WriteString(id)
	b.WriteString(`" width="300" height="400"/></svg>`)
	return b.String(), nil
}

// symbolSource returns the raw <symbol id="id" …>…</symbol> text. The
// generator writes symbols flat (never nested), so the first closing
// tag after the opening one ends it.
func symbolSource(atlas, id string) (string, error) {
	open := `<symbol id="` + id + `"`
	start := strings.Index(atlas, open)
	if start < 0 {
		return "", fmt.Errorf("atlas: no symbol %q", id)
	}
	const closeTag = "</symbol>"
	end := strings.Index(atlas[start:], closeTag)
	if end < 0 {
		return "", fmt.Errorf("atlas: symbol %q is not closed", id)
	}
	return atlas[start : start+end+len(closeTag)], nil
}

// atlasSymbolIDs lists every symbol id in the atlas, in file order.
func atlasSymbolIDs(atlas string) []string {
	const open = `<symbol id="`
	var ids []string
	for rest := atlas; ; {
		k := strings.Index(rest, open)
		if k < 0 {
			return ids
		}
		rest = rest[k+len(open):]
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			return ids
		}
		ids = append(ids, rest[:end])
	}
}
