package gui

import (
	"slices"
	"testing"
)

// dialogButtonRun lays a dialog out and returns the shapes a test reads from
// one of its buttons: the button and the text of its label.
func dialogButtonRun(t *testing.T, w *Window, id string) (*Shape, *Shape) {
	t.Helper()
	layout := generateViewLayout(dialogViewGenerator(w.dialogCfg), w)
	layoutArrange(&layout, w)
	btn, ok := layout.FindByID(id)
	if !ok {
		t.Fatalf("no button %q", id)
	}
	text, ok := btn.FindLayout(func(l Layout) bool { return l.Shape.TC != nil })
	if !ok {
		t.Fatalf("button %q has no text", id)
	}
	return btn.Shape, text.Shape
}

// dialogButtonLabels returns the labels of the dialog's buttons in the order
// the dialog draws them.
func dialogButtonLabels(w *Window) []string {
	layout := generateViewLayout(dialogViewGenerator(w.dialogCfg), w)
	var labels []string
	var walk func(l *Layout, inButton bool)
	walk = func(l *Layout, inButton bool) {
		inButton = inButton || l.Shape.A11YRole == AccessRoleButton
		if inButton && l.Shape.TC != nil {
			labels = append(labels, l.Shape.TC.Text)
		}
		for i := range l.Children {
			walk(&l.Children[i], inButton)
		}
	}
	walk(&layout, false)
	return labels
}

// Issue #1747: the app names the buttons; an empty label keeps the locale
// string. The order stays confirm first.
func TestDialogButtonLabels(t *testing.T) {
	loc := CurrentLocale()
	for _, tc := range []struct {
		name       string
		typ        DialogType
		ok, cancel string
		want       []string
	}{
		{"message default", DialogMessage, "", "", []string{loc.StrOK}},
		{"message", DialogMessage, "Got it", "Unused", []string{"Got it"}},
		{"alert", DialogAlert, "Close", "", []string{"Close"}},
		{"confirm default", DialogConfirm, "", "",
			[]string{loc.StrYes, loc.StrNo}},
		{"confirm", DialogConfirm, "Delete", "Keep",
			[]string{"Delete", "Keep"}},
		{"confirm one set", DialogConfirm, "Delete", "",
			[]string{"Delete", loc.StrNo}},
		{"prompt default", DialogPrompt, "", "",
			[]string{loc.StrOK, loc.StrCancel}},
		{"prompt", DialogPrompt, "Rename", "Back",
			[]string{"Rename", "Back"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWindow()
			w.Dialog(DialogCfg{
				DialogType:    tc.typ,
				OkYesLabel:    tc.ok,
				CancelNoLabel: tc.cancel,
			})
			if got := dialogButtonLabels(w); !slices.Equal(got, tc.want) {
				t.Fatalf("labels = %q, want %q", got, tc.want)
			}
		})
	}
}

// OkYesVariant restyles the confirm button only.
func TestDialogOkYesVariant(t *testing.T) {
	w := newTestWindow()
	w.Dialog(DialogCfg{DialogType: DialogConfirm, OkYesVariant: ButtonDanger})
	noID := w.dialogCfg.FocusID
	yes, yesText := dialogButtonRun(t, w, ScopeIDN(noID, "", 1))
	no, noText := dialogButtonRun(t, w, noID)

	if want := guiTheme.buttonStyleDanger.Colors.Base; yes.Color != want {
		t.Errorf("Yes fill = %v, want %v", yes.Color, want)
	}
	if got, want := yesText.TC.TextStyle.Color,
		guiTheme.ColorTextOnAccent; got != want {
		t.Errorf("Yes label color = %v, want %v", got, want)
	}
	// No holds the initial focus, so its fill is compared with the same
	// button of a dialog that sets no variant.
	plain := newTestWindow()
	plain.Dialog(DialogCfg{DialogType: DialogConfirm})
	plainNo, _ := dialogButtonRun(t, plain, noID)
	if want := plainNo.Color; no.Color != want {
		t.Errorf("No fill = %v, want %v", no.Color, want)
	}
	if noText.TC.TextStyle.Color == guiTheme.ColorTextOnAccent {
		t.Error("No label took the on-accent color")
	}
}

// The variant reaches the confirm button of the other built-in types too.
func TestDialogOkYesVariantMessageAndPrompt(t *testing.T) {
	for _, typ := range []DialogType{DialogMessage, DialogPrompt} {
		w := newTestWindow()
		w.Dialog(DialogCfg{
			DialogType:   typ,
			Reply:        "x",
			OkYesVariant: ButtonPrimary,
		})
		id := w.dialogCfg.FocusID
		if typ == DialogPrompt {
			id = ScopeIDN(id, "", 1)
		}
		btn, _ := dialogButtonRun(t, w, id)
		if want := guiTheme.buttonStylePrimary.Colors.Base; btn.Color != want {
			t.Errorf("type %d: fill = %v, want %v", typ, btn.Color, want)
		}
	}
}
