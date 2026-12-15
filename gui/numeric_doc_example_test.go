package gui_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// This file is the source of the NumericInput Go blocks in the showcase
// guide widget_numeric_input.md (#1552). Each block is a marked region
// here, quoted byte for byte and pinned by
// examples/showcase/sound_snippet_test.go. The test at the end runs
// them in a window.

// doc:snippet-begin numeric-basic
//
// Quoted in the guide under "Usage".

// orderApp is the app's own state.
type orderApp struct {
	QtyText string
	Qty     gui.Opt[float64]
}

func qtyField(app *orderApp) gui.View {
	return gui.NumericInput(gui.NumericInputCfg{
		ID:          "qty",
		Text:        app.QtyText,
		Value:       app.Qty,
		Placeholder: "Enter number",
		Decimals:    2,
		Min:         gui.Some(0.0),
		Max:         gui.Some(999.0),
		OnTextChanged: func(text string, ctx gui.EventCtx) {
			gui.State[orderApp](ctx.Window).QtyText = text
		},
		OnValueCommit: func(v gui.Opt[float64], text string, ctx gui.EventCtx) {
			a := gui.State[orderApp](ctx.Window)
			a.Qty = v
			a.QtyText = text
		},
	})
}

// doc:snippet-end numeric-basic

// doc:snippet-begin numeric-show
//
// Quoted in the guide under "Text, Value and Locale".

// showQty puts a saved number into the field. Call it when you show
// the field.
func showQty(app *orderApp, qty float64) {
	app.Qty = gui.Some(qty)
	app.QtyText = gui.CurrentLocale().FormatNumber(qty, 2, 2)
}

// doc:snippet-end numeric-show

// doc:snippet-begin numeric-fixed-format
//
// Quoted in the guide under "A Fixed Format".

func versionField(text string) gui.View {
	return gui.NumericInput(gui.NumericInputCfg{
		ID:       "version",
		Text:     text,
		Decimals: 1,
		Number:   gui.LocaleEnUS.Number,
	})
}

// doc:snippet-end numeric-fixed-format

func TestNumericDocExamples(t *testing.T) {
	saved := gui.CurrentLocale()
	t.Cleanup(func() { gui.SetLocale(saved) })
	gui.SetLocale(gui.LocaleDeDE)

	app := &orderApp{}
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 300, Height: 200})
	w.TestRender(func(*gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{Content: []gui.View{
			qtyField(app), versionField("1.5"),
		}})
	})

	showQty(app, 12.5)
	if app.QtyText != "12,50" {
		t.Errorf("a saved number shows as %q, want 12,50", app.QtyText)
	}
	app.QtyText = ""
	w.TestRender(nil)
	if err := w.TestType("qty", "7,25"); err != nil {
		t.Fatal(err)
	}
	w.SetFocus("version")
	w.TestRender(nil)
	if v, _ := app.Qty.Value(); v != 7.25 || app.QtyText != "7,25" {
		t.Errorf("after typing: %v and %q, want 7.25 and 7,25", v, app.QtyText)
	}
}
