package gui

import "context"

// MarkdownCfg configures a Markdown View. Mode defaults to wrapped text.
type MarkdownCfg struct {
	ID     string // Focusable needs it non-empty
	Source string // Markdown text (HTML for Window.HTML)
	// Style sets the document's faces and block geometry. Leave it unset
	// (zero Text.Size) for DefaultMarkdownStyle() under the active theme.
	// A zero Text.Size discards every other field except CodeHighlighter.
	// To change a few fields, start from DefaultMarkdownStyle() and edit it.
	Style MarkdownStyle
	// MermaidWidth is the max pixel width for mermaid diagrams
	// (0 = 600).
	// exportaudit:keep — caller-facing config (issue #372)
	MermaidWidth int
	Padding      Padding
	// SizeBorder to ColorBorder style the document's container. Unset
	// takes the container default.
	SizeBorder  Border
	Radius      Radius
	Color       Color
	ColorBorder Color
	// Focusable lets a click focus the document, to select text across
	// blocks. It stays out of the Tab order. Needs an ID.
	Focusable bool
	MinWidth  float32
	// Mode is the wrap mode. Unset is TextModeWrap.
	Mode Opt[TextMode]
	// Invisible takes no space and draws nothing.
	Invisible bool
	// MinWidth, Clip, FocusSkip and Disabled go to each text block, not
	// to the document.
	Clip      bool
	FocusSkip bool
	Disabled  bool
	// DisableExternalAPIs blocks CodeCogs/Kroki fetches here. They are
	// off everywhere until SetMarkdownExternalAPIsEnabled(true). While
	// off, math and mermaid show as code.
	// exportaudit:keep — caller-facing config (issue #372)
	DisableExternalAPIs bool

	// AllowRemoteImages downloads http(s) images. Off by default:
	// markdown is often untrusted, and a fetch tells the host the
	// reader's IP and open time. Blocked images show alt text (#1105).
	// exportaudit:keep — caller-facing config (issue #1105)
	AllowRemoteImages bool
	// AllowLocalImages reads image paths from disk (still limited by
	// WindowCfg.AllowedImageRoots). Off by default. Data URLs and
	// UseImage sources do no I/O and always show (#1105).
	// exportaudit:keep — caller-facing config (issue #1105)
	AllowLocalImages bool

	// MathFetcher replaces the default CodeCogs renderer.
	// When nil, uses the default CodeCogs endpoint. Ignored
	// when DisableExternalAPIs is true.
	// exportaudit:keep — caller-facing config (issue #372)
	MathFetcher MathFetcher

	// MermaidFetcher replaces the default Kroki renderer.
	// When nil, uses the default Kroki endpoint. Use
	// KrokiMermaidFetcher to point at a self-hosted Kroki.
	// Ignored when DisableExternalAPIs is true.
	// exportaudit:keep — caller-facing config (issue #372)
	MermaidFetcher MermaidFetcher

	// RenderBlock, when non-nil, is consulted for every block during
	// layout. Return ok=false to fall back to the default renderer;
	// ok=true replaces the block's output, with a view or with nil to
	// drop the block entirely.
	//
	// It runs once per block per frame over the cached styled blocks,
	// so it must be cheap and pure: build View structs, do not fetch
	// or parse. It runs during GenerateLayout, under the frame lock,
	// so SetFocus, ClearFocus, SetView, ClearDrawCanvasCache and
	// Window.Lock all panic from it; QueueCommand is the remedy and
	// is permitted. Hook writers own their IDs — compose them with
	// ScopeID(el.DocID, …) or ScopeIDN — and their a11y roles.
	// exportaudit:keep — caller-facing config (issue #484)
	RenderBlock func(w *Window, el MarkdownElement) (View, bool)
}

// MathFetcher fetches a LaTeX math expression as a PNG image.
// When nil, defaults to the CodeCogs API. The implementation
// must be safe for concurrent use. Ignored when
// DisableExternalAPIs is true.
// exportaudit:keep — caller-facing config (issue #372)
type MathFetcher func(ctx context.Context, latex string, dpi int,
	fgColor Color) ([]byte, error)

// MermaidFetcher fetches a Mermaid diagram as a PNG image.
// When nil, defaults to the Kroki API. The implementation must
// be safe for concurrent use. Ignored when
// DisableExternalAPIs is true.
// exportaudit:keep — caller-facing config (issue #372)
type MermaidFetcher func(ctx context.Context, source string) ([]byte, error)
