// Package highlight provides language-agnostic syntax highlighting
// for go-gui widgets, backed by chroma. An import of this package
// links all of chroma into the binary, so package gui does not import
// it (#1710). The shared types are in gui/highlight/token.
package highlight

import "github.com/go-gui-org/go-gui/gui/highlight/token"

// Kind classifies a token for color mapping. Callers map Kind to
// their own palette; this package has no knowledge of gui types.
//
// exportaudit:keep — alias for apps that write a Highlighter (#1710)
type Kind = token.Kind

// Kind values — the classes a Token may belong to.
//
// exportaudit:keep — alias for apps that write a Highlighter (#1710)
const (
	KindPlain       = token.KindPlain
	KindKeyword     = token.KindKeyword
	KindString      = token.KindString
	KindNumber      = token.KindNumber
	KindComment     = token.KindComment
	KindOperator    = token.KindOperator
	KindPunctuation = token.KindPunctuation
	KindType        = token.KindType
	KindFunction    = token.KindFunction
	KindBuiltin     = token.KindBuiltin
)

// Token is a contiguous run of source text with one Kind.
type Token = token.Token

// Highlighter tokenizes source into a slice of Tokens. Implementations
// must be safe for concurrent use.
type Highlighter = token.Highlighter
