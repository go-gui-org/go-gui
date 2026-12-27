package highlight

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// curatedLangs lists the language tags that this package supports, and
// validates user input. It does not limit binary size: chroma registers
// all of its lexers in a package-level var, whichever are looked up.
var curatedLangs = map[string]struct{}{
	"go":         {},
	"golang":     {},
	"python":     {},
	"py":         {},
	"javascript": {},
	"js":         {},
	"typescript": {},
	"ts":         {},
	"rust":       {},
	"c":          {},
	"cpp":        {},
	"c++":        {},
	"java":       {},
	"ruby":       {},
	"rb":         {},
	"bash":       {},
	"sh":         {},
	"shell":      {},
	"html":       {},
	"css":        {},
	"json":       {},
	"yaml":       {},
	"yml":        {},
	"toml":       {},
	"sql":        {},
	"markdown":   {},
	"md":         {},
	"diff":       {},
	"dockerfile": {},
	"docker":     {},
	"make":       {},
	"makefile":   {},
}

// lookupLexer returns a chroma lexer for the given language tag.
// Returns nil if the language is not in the curated set and cannot
// be resolved by chroma.
func lookupLexer(lang string) chroma.Lexer {
	if lang == "" {
		return nil
	}
	key := strings.ToLower(lang)
	if _, ok := curatedLangs[key]; !ok {
		return nil
	}
	lx := lexers.Get(key)
	if lx == nil {
		return nil
	}
	return chroma.Coalesce(lx)
}
