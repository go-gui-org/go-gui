package main

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// inputTestWindow renders the showcase at the Input page.
func inputTestWindow(t *testing.T, app *ShowcaseApp) *gui.Window {
	t.Helper()
	app.SelectedGroup = groupEntry
	app.SelectedComponent = "input"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 1200})
	w.TestRender(mainView)
	w.TestRender(nil)
	return w
}

// A paste past the multiline field's MaxLength leaves it unchanged and
// says why; the next edit clears the notice (#1187).
func TestInputMultilinePasteRefusedShowsNotice(t *testing.T) {
	app := newShowcaseApp()
	app.InputMultiline = "keep"
	w := inputTestWindow(t, app)
	w.SetClipboardGetFn(func() string { return strings.Repeat("a", 10_000) })

	ids := w.ResolveID("input-multi")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(input-multi) = %q, want one match", ids)
	}
	id := ids[0]
	if err := w.TestKey(id, gui.KeyV, gui.ModCtrl); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if app.InputMultiline != "keep" {
		t.Errorf("InputMultiline has %d bytes, want it left at %q",
			len(app.InputMultiline), "keep")
	}
	if !strings.Contains(app.InputPasteNotice, "10000") {
		t.Errorf("InputPasteNotice = %q, want the refused size", app.InputPasteNotice)
	}

	if err := w.TestType(id, "x"); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if app.InputPasteNotice != "" {
		t.Errorf("InputPasteNotice = %q after typing, want empty", app.InputPasteNotice)
	}
}

// The Large text field takes the issue's 92,359-byte paste whole, and
// its button fills it with the sample (#1187).
func TestInputLargeTextField(t *testing.T) {
	app := newShowcaseApp()
	w := inputTestWindow(t, app)
	ids := w.ResolveID("input-large")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(input-large) = %q, want one match", ids)
	}
	paste := strings.Repeat("{\"ok\":true},", 92_359/12+1)[:92_359]
	w.SetClipboardGetFn(func() string { return paste })
	if err := w.TestKey(ids[0], gui.KeyV, gui.ModCtrl); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if app.InputLarge != paste {
		t.Fatalf("InputLarge has %d bytes, want the whole %d-byte paste",
			len(app.InputLarge), len(paste))
	}

	w.TestRender(nil)
	fill := w.ResolveID("input-large-fill")
	if len(fill) != 1 {
		t.Fatalf("ResolveID(input-large-fill) = %q, want one match", fill)
	}
	if err := w.TestClick(fill[0]); err != nil {
		t.Fatalf("TestClick: %v", err)
	}
	if len(app.InputLarge) < 100_000 || !strings.HasPrefix(app.InputLarge, "0001 ") {
		t.Fatalf("InputLarge has %d bytes after Fill, want the 100 KB sample",
			len(app.InputLarge))
	}
	w.TestRender(nil)
}

// inputOneID resolves a leaf ID on the Input page to its one effective
// ID, or fails the test.
func inputOneID(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) != 1 {
		t.Fatalf("ResolveID(%s) = %q, want one match", leaf, ids)
	}
	return ids[0]
}

// Enter in the Commit field trims the text through PostCommitNormalize,
// then OnTextCommit stores it with the Enter reason, and the line under
// the field says so (#1534).
func TestInputCommitFieldStoresTrimmedTextOnEnter(t *testing.T) {
	app := newShowcaseApp()
	w := inputTestWindow(t, app)
	id := inputOneID(t, w, "input-commit")

	if err := w.TestType(id, "  bob  "); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if app.InputCommitted != "" {
		t.Fatalf("InputCommitted = %q before Enter, want empty", app.InputCommitted)
	}
	if err := w.TestKey(id, gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if app.InputCommitted != "bob" {
		t.Errorf("InputCommitted = %q, want %q", app.InputCommitted, "bob")
	}
	if app.InputCommitReason != gui.InputCommitEnter {
		t.Errorf("InputCommitReason = %v, want InputCommitEnter", app.InputCommitReason)
	}
	if app.InputCommitText != "bob" {
		t.Errorf("InputCommitText = %q, want the normalized %q", app.InputCommitText, "bob")
	}

	_, texts := collectIDsAndTexts(w.TestRender(mainView))
	if !strings.Contains(texts, `Committed "bob" on Enter`) {
		t.Errorf("no commit line for Enter in the rendered page")
	}
}

// Moving focus out of the Commit field commits with the blur reason.
func TestInputCommitFieldCommitsOnBlur(t *testing.T) {
	app := newShowcaseApp()
	w := inputTestWindow(t, app)
	id := inputOneID(t, w, "input-commit")

	if err := w.TestType(id, "ann"); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if err := w.TestFocus(inputOneID(t, w, "input-text")); err != nil {
		t.Fatalf("TestFocus: %v", err)
	}
	w.TestRender(nil)
	if app.InputCommitted != "ann" || app.InputCommitReason != gui.InputCommitBlur {
		t.Errorf("commit = (%q, %v), want (%q, InputCommitBlur)",
			app.InputCommitted, app.InputCommitReason, "ann")
	}
}

// The Read-only field takes focus, but typing and paste do not change
// its text (#1534).
func TestInputReadOnlyFieldRefusesEdits(t *testing.T) {
	app := newShowcaseApp()
	want := app.InputReadOnly
	if want == "" {
		t.Fatal("InputReadOnly starts empty; the demo needs a fixed value")
	}
	w := inputTestWindow(t, app)
	id := inputOneID(t, w, "input-read-only")

	if err := w.TestType(id, "xyz"); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if !w.IsFocus(id) {
		t.Errorf("read-only field does not hold focus after TestType")
	}
	w.SetClipboardGetFn(func() string { return "pasted" })
	// The platform's paste modifier, so the paste really runs under any
	// key binding mode.
	if err := w.TestKey(id, gui.KeyV, gui.ShortcutModifier()); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if app.InputReadOnly != want {
		t.Errorf("InputReadOnly = %q, want it left at %q", app.InputReadOnly, want)
	}
}

// A commit whose normalized text is empty still counts as a commit:
// the line under the field reports it rather than "Nothing committed
// yet." (#1547 review).
func TestInputCommitFieldReportsEmptyCommit(t *testing.T) {
	app := newShowcaseApp()
	w := inputTestWindow(t, app)
	id := inputOneID(t, w, "input-commit")

	if err := w.TestType(id, "   "); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if err := w.TestKey(id, gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if !app.InputCommitSeen {
		t.Fatal("InputCommitSeen = false after Enter, want true")
	}
	_, texts := collectIDsAndTexts(w.TestRender(mainView))
	if !strings.Contains(texts, `Committed "" on Enter`) {
		t.Errorf("no commit line for the empty Enter commit in the rendered page")
	}
}

// The read-only field has an accessible name: the row's caption does
// not name it, and it has no Placeholder or Label (#1547 review).
// Shape.a11Y is not exported, so the test pins the Cfg the demo builds.
func TestInputReadOnlyFieldHasA11YName(t *testing.T) {
	if got := inputReadOnlyCfg(newShowcaseApp()).A11YLabel; got == "" {
		t.Errorf("read-only field A11YLabel is empty")
	}
}
