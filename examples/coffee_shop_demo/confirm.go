package main

import "github.com/go-gui-org/go-gui/gui"

// question is what the app asks before it does something that cannot be
// undone. The buttons say what they do.
type question struct {
	title, text string
	no, yes     string
	do          func(*gui.Window)
}

// ask opens the question. The focus is on the button that changes nothing,
// which is the default of a gui.DialogConfirm.
func ask(w *gui.Window, q question) {
	const width = 400
	w.Dialog(gui.DialogCfg{
		ID:            "question",
		DialogType:    gui.DialogConfirm,
		Title:         q.title,
		Body:          q.text,
		TextStyle:     w.Theme().TextStyleSecondary,
		OkYesLabel:    q.yes,
		CancelNoLabel: q.no,
		OkYesVariant:  gui.ButtonDanger,
		OnOkYes:       q.do,
		AlignButtons:  gui.HAlignRight,
		MinWidth:      gui.Some[float32](width),
		MaxWidth:      gui.Some[float32](width),
		CurtainColor:  curtain,
	})
}

// dialogButtons is the foot of a form. The button that goes on is first,
// as in a gui.DialogConfirm.
func (u *ui) dialogButtons(on, back gui.ButtonCfg) gui.View {
	return row(gui.SpacingMedium, space(), gui.Button(on), gui.Button(back))
}
