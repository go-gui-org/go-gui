package gui

// A11YCfg carries the accessible name and description for a widget.
// Embedded in every Cfg whose widget reaches the accessibility tree.
//
// The two fields are a perfect co-occurrence group across the widget
// Cfgs — every Cfg that carries one carries the other — so they are
// declared once here rather than repeated per widget. Promotion keeps
// every read site (cfg.A11YLabel) spelled exactly as before; only
// composite literals that *set* a field name the embed:
//
//	gui.ButtonCfg{ID: "save", A11YCfg: gui.A11YCfg{A11YLabel: "Save"}}
type A11YCfg struct {
	// A11YLabel is the accessible name announced by screen readers.
	// Widgets that can derive a sensible name from their own content
	// fall back to it via a11yLabel when this is empty.
	A11YLabel string

	// A11YDescription is supplementary detail announced after the
	// label. Empty means no description node is emitted.
	A11YDescription string
}

// a11yInfo builds the shape's accessInfo, using fallback as the accessible
// name when A11YLabel is empty. Nil when neither name nor description
// resolves to anything, which is the signal to emit no a11y node.
//
// The fallback is an ID path; a11yLabel strips its scope. Pass "" for
// fallback where the widget has nothing of its own to derive a name
// from; a11yLabel then returns A11YLabel unchanged.
//
// The info comes from w's view-phase arena, not the heap: it is built
// every frame for every labelled widget, and it lives exactly as long
// as the pooled shape that points at it. A nil w (tests) gets a heap
// copy.
func (a A11YCfg) a11yInfo(w *Window, fallback string) *accessInfo {
	label := a11yLabel(a.A11YLabel, fallback)
	if label == "" && a.A11YDescription == "" {
		return nil
	}
	return w.allocAccessInfo(accessInfo{Label: label, Description: a.A11YDescription})
}

// a11yProseLabel returns label if set, otherwise falls back to text
// unchanged. The fallback is display prose (a Label, Placeholder, or
// other text the user reads), not an ID path, so a colon in it
// ("Price: USD") is part of the name and must survive.
func a11yProseLabel(label, text string) string {
	if label != "" {
		return label
	}
	return text
}
