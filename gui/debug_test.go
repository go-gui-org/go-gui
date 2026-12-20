package gui

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// captureDebug turns every category on, redirects findings to a buffer,
// and restores both on cleanup. Returns the buffer.
func captureDebug(t *testing.T) *strings.Builder {
	return captureDebugMask(t, DebugAll)
}

// captureDebugMask turns the given categories on, redirects findings to
// a buffer, and restores both on cleanup. Returns the buffer.
func captureDebugMask(t *testing.T, mask DebugCategory) *strings.Builder {
	t.Helper()
	var buf strings.Builder
	prevOut := debugOut
	prevMask := debugMask.Load()
	debugOut = &buf
	DebugCategories(mask)
	t.Cleanup(func() {
		debugOut = prevOut
		DebugCategories(DebugCategory(prevMask))
	})
	return &buf
}

// debugTree builds a two-level layout from the given shapes: root
// with each shape as a direct child.
// generatedTree builds a tree the way the framework does, through
// generateViewLayout, which is what stamps effID. A hand-built Layout
// carries no identity now that generation owns the stamp, so any test
// that reads an effective ID has to generate its tree.
func generatedTree(w *Window, children ...ContainerCfg) Layout {
	content := make([]View, 0, len(children))
	for _, c := range children {
		content = append(content, Column(c))
	}
	return generateViewLayout(Column(ContainerCfg{Content: content}), w)
}

func debugTree(shapes ...*Shape) Layout {
	root := Layout{Shape: &Shape{}}
	for _, s := range shapes {
		root.Children = append(root.Children, Layout{Shape: s})
	}
	return root
}

func TestDebugAuditFocusableWithoutID(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true})

	w.debugAudit(&tree)

	got := buf.String()
	if !strings.Contains(got, "focusable shape at 0 has no ID") {
		t.Fatalf("want focusable-no-ID finding, got %q", got)
	}
}

// A focusable shape excluded from tab traversal is not a defect:
// FocusSkip is how Text/RTF keep click-focus without a tab stop.
func TestDebugAuditFocusSkipAndDisabledAreQuiet(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(
		&Shape{Focusable: true, FocusSkip: true},
		&Shape{Focusable: true, Disabled: true},
	)

	w.debugAudit(&tree)

	if got := buf.String(); got != "" {
		t.Fatalf("want no findings, got %q", got)
	}
}

func TestDebugAuditScrollableWithoutID(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{Scrollable: true})

	w.debugAudit(&tree)

	got := buf.String()
	if !strings.Contains(got, "scrollable shape at 0 has no ID") {
		t.Fatalf("want scrollable-no-ID finding, got %q", got)
	}
}

// The duplicate-ID check covers every shape, not only focusable ones,
// because ID is also the key for scroll offsets and per-widget state.
func TestDebugAuditDuplicateIDCoversNonFocusable(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{ID: "dup"}, &Shape{ID: "dup"})

	w.debugAudit(&tree)

	got := buf.String()
	if !strings.Contains(got, `duplicate ID "dup" at 1, first claimed at 0`) {
		t.Fatalf("want duplicate-ID finding naming both sites, got %q", got)
	}
}

// Distinct IDs on a nested tree must stay quiet, and the path must
// reflect the full index chain.
func TestDebugAuditNestedPath(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	inner := Layout{Shape: &Shape{ID: "outer"}}
	inner.Children = []Layout{
		{Shape: &Shape{ID: "ok"}},
		{Shape: &Shape{Focusable: true}},
	}
	tree := Layout{Shape: &Shape{}, Children: []Layout{inner}}

	w.debugAudit(&tree)

	if got := buf.String(); !strings.Contains(got, "focusable shape at 0/1 has no ID") {
		t.Fatalf("want path 0/1, got %q", got)
	}
}

// Findings are per-frame checks, so without dedupe one broken button
// emits at the frame rate. Warn once per (check, subject) per window.
func TestDebugAuditWarnsOncePerWindow(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true})

	w.debugAudit(&tree)
	first := buf.String()
	w.debugAudit(&tree)

	if buf.String() != first {
		t.Fatalf("second audit re-reported: %q", buf.String())
	}
	// A second window has its own memory.
	other := &Window{}
	other.debugAudit(&tree)
	if buf.String() == first {
		t.Fatal("want a fresh window to report independently")
	}
}

// Re-enabling the gate must report the current state rather than
// staying silent on everything it already warned about.
func TestDebugToggleResetsWarnOnce(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true})

	w.debugAudit(&tree)
	first := buf.String()
	if first == "" {
		t.Fatal("want a finding on the first audit")
	}

	Debug(false)
	Debug(true)
	w.debugAudit(&tree)

	if buf.String() == first {
		t.Fatal("want the finding re-reported after the gate is cycled")
	}
}

func TestDebugAuditNoopWhenOff(t *testing.T) {
	buf := captureDebug(t)
	Debug(false)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true}, &Shape{ID: "d"}, &Shape{ID: "d"})

	w.debugAudit(&tree)

	if got := buf.String(); got != "" {
		t.Fatalf("gate off must be silent, got %q", got)
	}
	if DebugEnabled() {
		t.Fatal("DebugEnabled must report false")
	}
}

// The point of the mask: identity checks run without the unconsumed
// noise and vice versa. Each category reports only its own findings.
func TestDebugCategoriesGateIndependently(t *testing.T) {
	buf := captureDebug(t)
	DebugCategories(DebugDuplicates)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true}, &Shape{ID: "dup"}, &Shape{ID: "dup"})

	w.debugAudit(&tree)
	got := buf.String()
	if !strings.Contains(got, "duplicate ID") || strings.Contains(got, "focusable shape") {
		t.Fatalf("want only the duplicate finding, got %q", got)
	}

	DebugCategories(DebugMissingIDs)
	buf.Reset()
	w.debugAudit(&tree)
	got = buf.String()
	if !strings.Contains(got, "focusable shape at 0") || strings.Contains(got, "duplicate ID") {
		t.Fatalf("want only the missing-ID finding, got %q", got)
	}
}

// A category that is off must never warn, and must not remember either:
// turning it on later reports the frame in front of it, like cycling
// the whole gate.
func TestDebugCategoriesToggleResetsWarnOnce(t *testing.T) {
	buf := captureDebug(t)
	DebugCategories(DebugMissingIDs)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true})

	w.debugAudit(&tree)
	first := buf.String()
	if first == "" {
		t.Fatal("want a finding with the category on")
	}

	DebugCategories(0)
	buf.Reset()
	DebugCategories(DebugMissingIDs)
	w.debugAudit(&tree)
	// Re-reported, not the stale silence: the finding appears exactly
	// once again in a buffer that was empty before the re-enable.
	if n := strings.Count(buf.String(), "focusable shape"); n != 1 {
		t.Fatalf("want the finding re-reported once, got %d occurrences (%q)",
			n, buf.String())
	}
}

// The tree walk exists for the frame audit categories only, so a mask
// of dispatch-side categories must skip it entirely.
func TestDebugCategoriesAuditSkippedWhenOnlyUnconsumed(t *testing.T) {
	buf := captureDebug(t)
	DebugCategories(DebugUnconsumed)
	w := &Window{}
	tree := debugTree(&Shape{Focusable: true}, &Shape{ID: "dup"}, &Shape{ID: "dup"})

	w.debugAudit(&tree)

	if got := buf.String(); got != "" {
		t.Fatalf("audit must stay silent under a dispatch-only mask, got %q", got)
	}
}

// Every internal check belongs to exactly one category, and DebugAll
// covers them all, so no check can fall through a mask as unmaskable.
func TestCheckCategoryMapping(t *testing.T) {
	tests := []struct {
		check debugCheck
		want  DebugCategory
	}{
		{debugCheckDupID, DebugDuplicates},
		{debugCheckFocusNoID, DebugMissingIDs},
		{debugCheckScrollNoID, DebugMissingIDs},
		{debugCheckMouseLeaveNoID, DebugMissingIDs},
		{debugCheckUnconsumed, DebugUnconsumed},
		{debugCheckListboxNoHeight, DebugListboxNoHeight},
		{debugCheckListHeightsCapped, DebugListboxNoHeight},
		{debugCheckListWidthRatchet, DebugListboxNoHeight},
		{debugCheckTextAnimNoID, DebugMissingIDs},
		{debugCheckContentTransitionNoID, DebugMissingIDs},
		{debugCheckInteractiveIDMismatch, DebugMissingIDs},
		{debugCheckInteractiveKeyboard, DebugMissingIDs},
		{debugCheckUnscopedID, DebugUnscopedIDs},
		{debugCheckGradientResampled, DebugGradientResampled},
		{debugCheckWrapOverflow, DebugWrapOverflow},
		{debugCheckDeferredLoop, DebugCallbacks},
		{debugCheckLinkNotOpened, DebugCallbacks},
		{debugCheckWindowTransparency, DebugWindowDegraded},
		{debugCheckWindowOpacity, DebugWindowDegraded},
		{debugCheckWindowVSync, DebugWindowDegraded},
		{debugCheckUnresolvedKey, DebugUnresolvedKeys},
		{debugCheckEffIDPhase, DebugUnresolvedKeys},
		{debugCheckStampDrift, DebugStampDrift},
		{debugCheckUnknownFocus, DebugUnknownFocus},
		{debugCheckGlyphLayoutFallback, DebugGlyphLayoutFallback},
		{debugCheckTextOverBudget, DebugGlyphLayoutFallback},
		{debugCheckTextGradientDropped, DebugGlyphLayoutFallback},
		{debugCheckLayoutInvariant, DebugLayoutInvariants},
		{debugCheckFixedSizing, DebugSizing},
		{debugCheckGridConfig, DebugSizing},
		{debugCheckLowContrast, DebugLowContrast},
		{debugCheckAutoIDShift, DebugAutoIDs},
		{debugCheckAutoIDReserved, DebugAutoIDs},
	}
	for _, tc := range tests {
		if got := checkCategory(tc.check); got != tc.want {
			t.Errorf("checkCategory(%d) = %v, want %v", tc.check, got, tc.want)
		}
	}
	// DebugAll covers every category Debug(true) turns on.
	// DebugUnscopedIDs is opt-in and deliberately outside it: it reports
	// a design property, not a defect.
	if DebugAll != DebugDuplicates|DebugMissingIDs|DebugUnconsumed|DebugListboxNoHeight|DebugGradientResampled|DebugWrapOverflow|DebugCallbacks|DebugWindowDegraded|DebugUnresolvedKeys|DebugStampDrift|DebugUnknownFocus|DebugUnknownLookup|DebugGlyphLayoutFallback|DebugSizing|DebugLowContrast|DebugAutoIDs {
		t.Fatal("DebugAll must cover every category Debug(true) enables")
	}
	if DebugAll&DebugUnscopedIDs != 0 {
		t.Fatal("DebugUnscopedIDs must stay opt-in, outside DebugAll")
	}
	if DebugAll&DebugLayoutInvariants != 0 {
		t.Fatal("DebugLayoutInvariants must stay opt-in, outside DebugAll")
	}
}

// A gradient resample is reported once per rect and only while its
// category is on, and the counts in the message are the degraded and
// original stop counts.
func TestDebugGradientResampledWarnOnce(t *testing.T) {
	buf := captureDebugMask(t, DebugGradientResampled)
	w := &Window{}

	w.DebugGradientResampled(10, 20, 5, 7)
	w.DebugGradientResampled(10, 20, 5, 7)
	got := buf.String()
	if !strings.Contains(got, "gradient at (10, 20) has 7 stops; resampled to 5") {
		t.Fatalf("want resample finding with both counts, got %q", got)
	}
	if n := strings.Count(got, "resampled"); n != 1 {
		t.Fatalf("warn-once: want 1 finding, got %d", n)
	}

	// A different rect is a distinct finding.
	w.DebugGradientResampled(100, 200, 5, 9)
	got = buf.String()
	if n := strings.Count(got, "resampled"); n != 2 {
		t.Fatalf("want a second finding for a new rect, got %d", n)
	}
}

// The gradient check is dispatch-side: it must stay silent under a
// mask that does not include it, and not remember the miss either.
func TestDebugGradientResampledCategoryGate(t *testing.T) {
	buf := captureDebug(t)
	DebugCategories(DebugMissingIDs)
	w := &Window{}

	w.DebugGradientResampled(0, 0, 5, 7)
	if got := buf.String(); got != "" {
		t.Fatalf("category off must be silent, got %q", got)
	}

	DebugCategories(0)
	buf.Reset()
	DebugCategories(DebugGradientResampled)
	w.DebugGradientResampled(0, 0, 5, 7)
	if n := strings.Count(buf.String(), "resampled"); n != 1 {
		t.Fatalf("re-enabled category must re-report, got %d", n)
	}
}

// NaN coords would never match a warn-once key, so the finding must
// fold to (0, 0) and dedupe against the (0, 0) finding.
func TestDebugGradientResampledNaNFolds(t *testing.T) {
	buf := captureDebugMask(t, DebugGradientResampled)
	w := &Window{}
	nan := float32(math.NaN())

	w.DebugGradientResampled(nan, nan, 5, 7)
	w.DebugGradientResampled(0, 0, 5, 7)
	if n := strings.Count(buf.String(), "resampled"); n != 1 {
		t.Fatalf("NaN coords must fold to (0, 0) and dedupe, got %d findings", n)
	}
}

func TestDebugPath(t *testing.T) {
	tests := []struct {
		want string
		path []int
	}{
		{want: "root"},
		{path: []int{0}, want: "0"},
		{path: []int{0, 3, 1}, want: "0/3/1"},
	}
	for _, tc := range tests {
		if got := debugPath(tc.path); got != tc.want {
			t.Errorf("debugPath(%v) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestEnvTruthy(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{val: "1", want: true},
		{val: "true", want: true},
		{val: " 1 ", want: true},
		{val: "0", want: false},
		{val: "", want: false},
		{val: "yes", want: false},
	}
	for _, tc := range tests {
		t.Setenv("GOGUI_DEBUG_TEST", tc.val)
		if got := envTruthy("GOGUI_DEBUG_TEST"); got != tc.want {
			t.Errorf("envTruthy(%q) = %v, want %v", tc.val, got, tc.want)
		}
	}
	if envTruthy("GOGUI_DEBUG_TEST_UNSET") {
		t.Error("unset variable must be false")
	}
}

// State panics with both types named, so the message says what the
// window actually holds rather than only what was asked for.
func TestStatePanicNamesBothTypes(t *testing.T) {
	type held struct{}
	type want struct{}
	w := &Window{state: &held{}}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("want a panic on a state type mismatch")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("want a string panic value, got %T", r)
		}
		if !strings.Contains(msg, "held") || !strings.Contains(msg, "want") {
			t.Fatalf("want both type names in %q", msg)
		}
	}()
	State[want](w)
}

// An OnMouseLeave is tracked through a map keyed by ID, and that guard
// has no Focusable precondition — so this defect exists on shapes the
// focus check passes over, and needs its own finding.
func TestDebugAuditMouseLeaveWithoutID(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{
		events: &eventHandlers{OnMouseLeave: func(EventCtx) {}},
	})

	w.debugAudit(&tree)

	got := buf.String()
	if !strings.Contains(got, "has an OnMouseLeave but no ID") {
		t.Fatalf("want mouseleave-no-ID finding, got %q", got)
	}
	// The shape is not focusable, so the focus check must stay quiet:
	// two findings for one shape would misdescribe the defect.
	if strings.Contains(got, "focusable shape") {
		t.Errorf("focus check fired on a non-focusable shape: %q", got)
	}
}

// The decorative opt-out covers focus, not leave tracking. A
// FocusDisabled control with an OnMouseLeave is still broken, and this
// is the case the focus check does not catch.
func TestDebugAuditMouseLeaveOnFocusDisabledShape(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	// FocusDisabled has already been resolved into Focusable: false by
	// the time a shape exists, which is why the focus check misses it.
	tree := debugTree(&Shape{
		Focusable: false,
		events:    &eventHandlers{OnMouseLeave: func(EventCtx) {}},
	})

	w.debugAudit(&tree)

	if got := buf.String(); !strings.Contains(got, "has an OnMouseLeave but no ID") {
		t.Fatalf("want mouseleave-no-ID finding, got %q", got)
	}
}

func TestDebugAuditMouseLeaveWithIDIsQuiet(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{
		ID:     "panel",
		events: &eventHandlers{OnMouseLeave: func(EventCtx) {}},
	})

	w.debugAudit(&tree)

	if got := buf.String(); got != "" {
		t.Errorf("want silence for an ID'd shape, got %q", got)
	}
}

// Disabled shapes never reach the leave-tracking code, so reporting
// them would be a false positive.
func TestDebugAuditMouseLeaveDisabledIsQuiet(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}
	tree := debugTree(&Shape{
		Disabled: true,
		events:   &eventHandlers{OnMouseLeave: func(EventCtx) {}},
	})

	w.debugAudit(&tree)

	if got := buf.String(); got != "" {
		t.Errorf("want silence for a disabled shape, got %q", got)
	}
}

// Two Inputs and a multi-paragraph Markdown are the two widgets that
// used to report duplicates against themselves: Input repeated its ID
// on its inner text shape, and every markdown paragraph claimed the
// widget's ID. Both now reference their owner instead of claiming its
// identity, so a window built only from them is silent.
func TestTestDuplicateIDsCompositeWidgetsAreQuiet(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Input(InputCfg{ID: "one", Text: "hello"}),
				Input(InputCfg{ID: "two", Mode: InputMultiline}),
				w.Markdown(MarkdownCfg{
					ID:     "doc",
					Source: "First paragraph.\n\nSecond paragraph.\n\nThird.",
				}),
			},
		})
	})

	if got := w.TestDuplicateIDs(); len(got) != 0 {
		t.Fatalf("want no findings, got %q", got)
	}
}

// A leaf repeated inside an ID-bearing ancestor is no longer a
// collision: the framework scopes it, so the inner bar is "dup:dup",
// a different identity from the button's "dup".
func TestTestDuplicateIDsScopesNestedLeaf(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Button(ButtonCfg{
					ID: "dup",
					Content: []View{
						ProgressBar(ProgressBarCfg{ID: "dup", Percent: 50}),
					},
				}),
			},
		})
	})

	if got := w.TestDuplicateIDs(); len(got) != 0 {
		t.Fatalf("want no findings — the nested leaf scopes to "+
			"\"dup:dup\" — got %q", got)
	}
}

// Two leaves under one ID-less parent share a scope, so they still
// collide. Scoping joins explicit ancestor IDs and nothing else.
func TestTestDuplicateIDsReportsSameScopeCollision(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				ProgressBar(ProgressBarCfg{ID: "dup", Percent: 50}),
				ProgressBar(ProgressBarCfg{ID: "dup", Percent: 60}),
			},
		})
	})

	got := w.TestDuplicateIDs()
	if len(got) != 1 || !strings.Contains(got[0], `duplicate ID "dup"`) {
		t.Fatalf("want one duplicate-ID finding for the sibling bars, "+
			"got %q", got)
	}
}

// A joined identity and an absolute one can spell the same string.
// There is no escaping, so this stays a duplicate — reported loudly
// rather than silently sharing a slot.
func TestTestDuplicateIDsReportsJoinedVsAbsolute(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Button(ButtonCfg{
					ID: "a",
					Content: []View{
						// Joins to "a:b".
						ProgressBar(ProgressBarCfg{ID: "b", Percent: 50}),
					},
				}),
				// Absolute: already "a:b", no further join.
				ProgressBar(ProgressBarCfg{ID: "a:b", Percent: 60}),
			},
		})
	})

	got := w.TestDuplicateIDs()
	if len(got) != 1 || !strings.Contains(got[0], `duplicate ID "a:b"`) {
		t.Fatalf("want one duplicate-ID finding for \"a:b\", got %q", got)
	}
}

// The sweep borrows process-global state — the debug gate — and a
// window's warn-once memory. Both must come back exactly as they were,
// or a test that calls it silently changes what every later frame in
// the process reports.
func TestTestDuplicateIDsRestoresDebugState(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{Button(ButtonCfg{ID: "ok"})},
		})
	})

	// A finding already remembered by this window: the sweep must not
	// inherit it, and must not drop it either.
	sentinel := debugWarnKey{check: debugCheckDupID, subject: "sentinel"}
	w.debug.warned = map[debugWarnKey]struct{}{sentinel: {}}
	prevOn := DebugEnabled()

	if got := w.TestDuplicateIDs(); len(got) != 0 {
		t.Fatalf("want no findings, got %q", got)
	}

	if DebugEnabled() != prevOn {
		t.Errorf("debug gate left at %v, want %v", DebugEnabled(), prevOn)
	}
	if _, ok := w.debug.warned[sentinel]; !ok {
		t.Error("warn-once memory not restored")
	}
	if w.debug.collect != nil {
		t.Error("collect sink not cleared")
	}
}

// DebugUnscopedIDs is the reusability advisory: a state-keyed widget
// with no ID-bearing ancestor still owns a window-global name.
func TestDebugUnscopedIDsReportsGlobalLeaf(t *testing.T) {
	buf := captureDebug(t)
	DebugCategories(DebugUnscopedIDs)
	w := NewTestWindow(t, WindowCfg{})
	tree := generatedTree(w, ContainerCfg{ID: "save", Focusable: true})

	w.debugAudit(&tree)
	if got := buf.String(); !strings.Contains(got, `ID "save"`) ||
		!strings.Contains(got, "no ID-bearing ancestor") {
		t.Fatalf("want the unscoped-ID finding, got %q", got)
	}

	// Scoped: the same widget under a panel resolves to "panel:save"
	// and is no longer competing globally.
	scoped := generatedTree(w, ContainerCfg{
		ID: "panel",
		Content: []View{
			Column(ContainerCfg{ID: "save", Focusable: true}),
		},
	})
	buf.Reset()
	w.debug.warned = nil
	w.debugAudit(&scoped)
	if got := buf.String(); got != "" {
		t.Fatalf("want no finding for a scoped ID, got %q", got)
	}
}

// The advisory is opt-in: Debug(true) must not turn it on, or every
// small app would report most of its widgets.
func TestDebugAllExcludesUnscopedIDs(t *testing.T) {
	buf := captureDebug(t)
	Debug(true)
	w := NewTestWindow(t, WindowCfg{})
	tree := generatedTree(w, ContainerCfg{ID: "save", Focusable: true})

	w.debugAudit(&tree)
	if got := buf.String(); strings.Contains(got, "no ID-bearing ancestor") {
		t.Fatalf("Debug(true) reported the advisory: %q", got)
	}
}

// TestWrapOverflowWarning reports the issue #380 combination: a container
// that sets both Wrap and Overflow gets a warn-once note naming it, once
// per window. Both axes report — a wrap that broke rows flips to TTB, and
// the finding is about the flags, not whether the content happened to fit.
func TestWrapOverflowWarning(t *testing.T) {
	buf := captureDebugMask(t, DebugWrapOverflow)
	w := NewWindow(WindowCfg{})
	defer w.Close()

	report := func(layout *Layout) string {
		layoutOverflow(layout, w)
		return buf.String()
	}

	// Single row: axis stays LTR after the wrap pass.
	singleRow := &Layout{
		Shape: &Shape{
			ID:       "wo-warn",
			Overflow: true,
			Wrap:     true,
			Axis:     axisLeftToRight,
		},
		Children: []Layout{
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
		},
	}
	got := report(singleRow)
	if !strings.Contains(got, `"wo-warn"`) ||
		!strings.Contains(got, "sets both Wrap and Overflow") {
		t.Fatalf("want the wrap+overflow finding, got %q", got)
	}

	// Multi row: the wrap pass flipped the axis to TTB; still reported.
	wrapped := &Layout{
		Shape: &Shape{
			ID:       "wo-wrapped",
			Overflow: true,
			Wrap:     true,
			Axis:     axisTopToBottom,
		},
		Children: []Layout{
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
		},
	}
	got = report(wrapped)
	if !strings.Contains(got, `"wo-wrapped"`) {
		t.Fatalf("want the finding for a wrapped (TTB) container, got %q", got)
	}

	// Warn-once: later passes do not repeat a finding.
	report(singleRow)
	report(wrapped)
	if got := buf.String(); strings.Count(got, "sets both Wrap and Overflow") != 2 {
		t.Fatalf("warning repeated: %q", got)
	}
}

// The wrap+overflow warning is its own category: a mask without it must
// stay silent at the site.
func TestWrapOverflowGatedByCategory(t *testing.T) {
	buf := captureDebugMask(t, DebugMissingIDs)
	w := NewWindow(WindowCfg{})
	defer w.Close()
	layout := &Layout{
		Shape: &Shape{
			ID:       "wo-silent",
			Overflow: true,
			Wrap:     true,
			Axis:     axisLeftToRight,
		},
		Children: []Layout{
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
			{Shape: &Shape{shapeType: shapeRectangle, Width: 50}},
		},
	}

	layoutOverflow(layout, w)
	if got := buf.String(); got != "" {
		t.Fatalf("mask without DebugWrapOverflow reported %q", got)
	}
}

// The point of the seam: an opt-in category is invisible through
// TestDuplicateIDs, which asks for DebugAll, and reachable by naming
// it. DebugUnscopedIDs is the case — a window-global ID is a design
// property, not a defect, so the default sweep stays quiet on it.
func TestTestFindingsReachesOptInCategory(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{Button(ButtonCfg{ID: "bare", Label: "Save"})},
		})
	})

	if got := w.TestDuplicateIDs(); len(got) != 0 {
		t.Fatalf("DebugAll must stay quiet on an unscoped ID, got %q", got)
	}
	got := w.TestFindings(DebugAll | DebugUnscopedIDs)
	if len(got) != 1 || !strings.Contains(got[0], `"bare"`) {
		t.Fatalf("want one unscoped-ID finding naming the ID, got %q", got)
	}
}

// The call installs its mask only for its own duration. A narrower
// gate a caller had installed must survive it unwidened.
func TestTestFindingsRestoresMask(t *testing.T) {
	captureDebugMask(t, DebugMissingIDs)
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill})
	})

	w.TestFindings(DebugAll | DebugUnresolvedKeys)

	if got := DebugCategory(debugMask.Load()); got != DebugMissingIDs {
		t.Fatalf("want the caller's mask restored, got %v", got)
	}
}

// EffID outside generation returns the leaf, which is indistinguishable
// from a correct resolve at the top level. The finding is the only
// thing that separates them, so it has to fire on the call itself.
func TestEffIDOutsideGenerationReports(t *testing.T) {
	buf := captureDebugMask(t, DebugUnresolvedKeys)
	w := NewTestWindow(t, WindowCfg{})

	if got := w.EffID("save"); got != "save" {
		t.Fatalf("EffID must still answer with the leaf, got %q", got)
	}
	if !strings.Contains(buf.String(), `EffID("save")`) {
		t.Fatalf("want a phase finding naming the leaf, got %q", buf.String())
	}
}

// A resolve made from GenerateLayout is the supported call and must
// stay silent, whether or not the widget has a scope above it.
func TestEffIDDuringGenerationIsQuiet(t *testing.T) {
	buf := captureDebugMask(t, DebugUnresolvedKeys)
	w := NewTestWindow(t, WindowCfg{})

	var scoped, unscoped string
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{
			ID:     "panel",
			Sizing: FillFill,
			Content: []View{ViewFunc(func(vw *Window) View {
				scoped = vw.EffID("save")
				return Column(ContainerCfg{})
			})},
		})
	})
	w.TestRender(nil)
	w.SetView(func(vw *Window) View {
		unscoped = vw.EffID("save")
		return Column(ContainerCfg{Sizing: FillFill})
	})
	w.TestRender(nil)

	if scoped != "panel:save" {
		t.Errorf("scoped resolve = %q, want %q", scoped, "panel:save")
	}
	if unscoped != "save" {
		t.Errorf("top-level resolve = %q, want %q", unscoped, "save")
	}
	if buf.String() != "" {
		t.Errorf("a resolve at generation time must be quiet, got %q", buf.String())
	}
}

// The depth is restored when a view function panics, so one bad frame
// does not leave every later EffID call looking correctly timed.
func TestGenDepthUnwindsOnPanic(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	func() {
		defer func() { _ = recover() }()
		generateViewLayout(ViewFunc(func(_ *Window) View {
			panic("boom")
		}), w)
	}()

	if got := w.viewState.genDepth; got != 0 {
		t.Fatalf("genDepth = %d after a panic, want 0", got)
	}
}

// eagerFactoryParent reproduces the shape all four migrated widgets had
// (issues #518, #519): a factory body that resolves while the parent's
// Content slice is being built, which is before the descent into the
// container the widget will sit in.
type eagerFactoryParent struct {
	resolved *string
}

func (p *eagerFactoryParent) GenerateLayout(w *Window) Layout {
	return generateViewLayout(Column(ContainerCfg{
		ID:     "panel",
		Sizing: FillFill,
		Content: []View{
			func() View {
				*p.resolved = w.EffID("save")
				return Button(ButtonCfg{ID: "save", Label: "Save"})
			}(),
		},
	}), w)
}

// The generation depth is non-zero inside a nested GenerateLayout, so
// the depth check cannot see this one. Comparing the answer with where
// the shape resolved is what catches it.
func TestEffIDEagerFactoryUnderPanelReports(t *testing.T) {
	buf := captureDebugMask(t, DebugUnresolvedKeys)
	w := NewTestWindow(t, WindowCfg{})

	var resolved string
	w.SetView(func(_ *Window) View {
		return &eagerFactoryParent{resolved: &resolved}
	})
	w.TestRender(nil)

	if resolved != "save" {
		t.Fatalf("fixture no longer reproduces the bug: resolved = %q", resolved)
	}
	if !strings.Contains(buf.String(), `resolved to "panel:save"`) {
		t.Fatalf("want a finding naming the scope the shape landed in, got %q",
			buf.String())
	}
}

// The record is per frame. A widget corrected between frames must stop
// being reported, and a frame that resolves nothing must not inherit
// the previous frame's answers.
func TestEffIDAnswersAreFrameScoped(t *testing.T) {
	captureDebugMask(t, DebugUnresolvedKeys)
	w := NewTestWindow(t, WindowCfg{})

	var resolved string
	w.SetView(func(_ *Window) View {
		return &eagerFactoryParent{resolved: &resolved}
	})
	w.TestRender(nil)

	if len(w.debug.effIDAnswers) != 0 {
		t.Fatalf("the record must be cleared after the audit, got %v",
			w.debug.effIDAnswers)
	}
}

// An unmapped check is a programmer error and must fail loudly rather
// than drop the finding.
func TestCheckCategoryPanicsOnUnknown(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("want a panic for an unmapped check")
		}
	}()
	_ = checkCategory(debugCheck(255))
}

// The sweep installs its mask only for its own duration. A narrower
// gate a caller had installed must survive it unwidened.
func TestTestUnconsumedEventsRestoresMask(t *testing.T) {
	captureDebugMask(t, DebugDuplicates)
	w := NewTestWindow(t, WindowCfg{})
	w.SetView(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill})
	})

	w.TestUnconsumedEvents()

	if got := DebugCategory(debugMask.Load()); got != DebugDuplicates {
		t.Fatalf("want the caller's mask restored, got %v", got)
	}

	// An off gate must come back off, not all-on.
	DebugCategories(0)
	w.TestUnconsumedEvents()

	if got := DebugCategory(debugMask.Load()); got != 0 {
		t.Fatalf("want the off gate restored, got %v", got)
	}
}

// A disabled subtree never scrolls, so a disabled ID-less scrollable
// is quiet like its focusable and leave-tracking siblings. The enabled
// control pins the test: it must still report.
func TestDebugAuditDisabledScrollableIsQuiet(t *testing.T) {
	buf := captureDebug(t)
	w := &Window{}

	disabled := debugTree(&Shape{Scrollable: true, Disabled: true})
	w.debugAudit(&disabled)
	if got := buf.String(); got != "" {
		t.Fatalf("disabled scrollable must stay silent, got %q", got)
	}

	buf.Reset()
	enabled := debugTree(&Shape{Scrollable: true})
	w.debugAudit(&enabled)
	if got := buf.String(); !strings.Contains(got, "scrollable shape") {
		t.Fatalf("enabled scrollable must still report, got %q", got)
	}
}

// A leaf stamped under many scopes names only the first few in the
// focus hint, like the lookup finding does.
func TestDebugUnknownFocusHintCapsCandidates(t *testing.T) {
	buf := captureDebugMask(t, DebugUnknownFocus)
	w := &Window{}
	w.viewState.focusID.Store("nav")
	ids := &debugIDs{
		claimed:   map[string]string{},
		focusable: map[string]struct{}{},
	}
	for i := range 7 {
		ids.focusable["p"+strconv.Itoa(i)+":nav"] = struct{}{}
	}

	w.debugCheckFocusTarget(ids)

	got := buf.String()
	if !strings.Contains(got, "(and 2 more)") {
		t.Fatalf("want the hint capped with a remainder count, got %q", got)
	}
	if strings.Contains(got, "p5:nav") {
		t.Fatalf("want candidates past the cap left out, got %q", got)
	}
}

// The NaN fold is discriminator-only: the message names the position
// the backend passed, so a NaN rect is recognizable in the output.
func TestDebugGradientResampledNaNKeepsPosition(t *testing.T) {
	buf := captureDebugMask(t, DebugGradientResampled)
	w := &Window{}
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	w.DebugGradientResampled(nan, nan, 5, 7)

	if got := buf.String(); !strings.Contains(got, "gradient at (NaN, NaN)") {
		t.Fatalf("want the message to keep the true position, got %q", got)
	}

	// +Inf formats stably, so it dedupes like any other position.
	w.DebugGradientResampled(inf, 1, 5, 7)
	w.DebugGradientResampled(inf, 1, 5, 7)
	if n := strings.Count(buf.String(), "resampled"); n != 2 {
		t.Fatalf("Inf coords must dedupe to one finding, got %d", n)
	}
}

// The package-level lookup memory is bounded: past the cap a new pair
// is suppressed rather than grown without limit.
func TestLookupWarnSeenBoundsMemory(t *testing.T) {
	lookupWarnMu.Lock()
	savedWarned := lookupWarned
	savedGen := lookupWarnGen
	full := make(map[debugLookupKey]struct{}, maxLookupWarned)
	for i := range maxLookupWarned {
		full[debugLookupKey{api: "TestAPI", id: "id-" + strconv.Itoa(i)}] =
			struct{}{}
	}
	lookupWarned = full
	lookupWarnGen = debugGen.Load()
	lookupWarnMu.Unlock()
	t.Cleanup(func() {
		lookupWarnMu.Lock()
		lookupWarned = savedWarned
		lookupWarnGen = savedGen
		lookupWarnMu.Unlock()
	})

	if !lookupWarnSeen("TestAPI", "one-more", true) {
		t.Fatalf("a pair past the cap must report as seen")
	}
	lookupWarnMu.Lock()
	n := len(lookupWarned)
	lookupWarnMu.Unlock()
	if n != maxLookupWarned {
		t.Fatalf("memory must stay bounded at %d, got %d", maxLookupWarned, n)
	}
}

// The window-level diagnostics tolerate a nil window like the other
// debug entry points, since backends call them where the platform
// answer is known and must never crash the app to report it.
func TestDebugWindowNilGuardsQuiet(t *testing.T) {
	var w *Window
	w.DebugWindowTransparency("no ARGB visual")
	w.DebugWindowOpacity("platform refused")
}

// Several bad resolves in one frame report in sorted leaf order, so
// the finding is stable across runs.
func TestEffIDAnswersReportInSortedOrder(t *testing.T) {
	buf := captureDebugMask(t, DebugUnresolvedKeys)
	w := &Window{}
	w.debug.effIDAnswers = map[string]string{
		"zebra": "zebra",
		"mango": "mango",
		"apple": "apple",
	}
	ids := &debugIDs{scoped: map[string]string{
		"zebra": "panel:zebra",
		"mango": "panel:mango",
		"apple": "panel:apple",
	}}

	w.debugCheckEffIDAnswers(ids)

	got := buf.String()
	appleIdx := strings.Index(got, `EffID("apple")`)
	mangoIdx := strings.Index(got, `EffID("mango")`)
	zebraIdx := strings.Index(got, `EffID("zebra")`)
	if appleIdx < 0 || mangoIdx < 0 || zebraIdx < 0 {
		t.Fatalf("want a finding per leaf, got %q", got)
	}
	if appleIdx >= mangoIdx || mangoIdx >= zebraIdx {
		t.Fatalf("want findings in sorted leaf order, got %q", got)
	}
}

// One window's warn-once memory is bounded: past the cap a new
// finding is suppressed rather than grown without limit.
func TestDebugWarnBoundsMemory(t *testing.T) {
	buf := captureDebugMask(t, DebugDuplicates)
	w := &Window{}
	warned := make(map[debugWarnKey]struct{}, maxDebugWarned)
	for i := range maxDebugWarned {
		warned[debugWarnKey{check: debugCheckDupID,
			subject: "id-" + strconv.Itoa(i)}] = struct{}{}
	}
	w.debug.warned = warned
	w.debug.gen = debugGen.Load()

	w.debugWarn(debugCheckDupID, "one-more", "duplicate ID %q", "one-more")

	if got := buf.String(); got != "" {
		t.Fatalf("a finding past the cap must be suppressed, got %q", got)
	}
	if n := len(w.debug.warned); n != maxDebugWarned {
		t.Fatalf("memory must stay bounded at %d, got %d", maxDebugWarned, n)
	}
}

// TestDebugMaskFromEnv pins the startup env read (#975): GOGUI_DEBUG
// turns on DebugAll, GOGUI_DEBUG_REBUILDS adds DebugRebuilds, and the
// two combine.
func TestDebugMaskFromEnv(t *testing.T) {
	tests := []struct {
		debug, focus, rebuilds string
		want                   DebugCategory
	}{
		{want: 0},
		{debug: "1", want: DebugAll},
		{rebuilds: "1", want: DebugRebuilds},
		{debug: "1", rebuilds: "1", want: DebugAll | DebugRebuilds},
		{rebuilds: "0", want: 0},
		// GOGUI_FOCUS_DEBUG is the older spelling of GOGUI_DEBUG and
		// combines with GOGUI_DEBUG_REBUILDS the same way.
		{focus: "1", want: DebugAll},
		{focus: "1", rebuilds: "1", want: DebugAll | DebugRebuilds},
	}
	for _, tc := range tests {
		t.Setenv("GOGUI_DEBUG", tc.debug)
		t.Setenv("GOGUI_FOCUS_DEBUG", tc.focus)
		t.Setenv("GOGUI_DEBUG_REBUILDS", tc.rebuilds)
		if got := debugMaskFromEnv(); got != tc.want {
			t.Errorf("GOGUI_DEBUG=%q GOGUI_FOCUS_DEBUG=%q GOGUI_DEBUG_REBUILDS=%q: "+
				"mask %#x, want %#x", tc.debug, tc.focus, tc.rebuilds, got, tc.want)
		}
	}
}
