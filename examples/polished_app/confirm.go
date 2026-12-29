package main

import "github.com/go-gui-org/go-gui/gui"

// question is what the app asks before it does something that cannot be
// undone. The buttons say what they do, where a gui.DialogConfirm has
// only Yes and No.
type question struct {
	title, text string
	no, yes     string
	do          func(*gui.Window)
}

// ask opens the question. The focus is on the button that changes nothing.
func ask(w *gui.Window, q question) {
	const width = 400
	w.Dialog(gui.DialogCfg{
		ID:           "question",
		DialogType:   gui.DialogCustom,
		Title:        q.title,
		FocusID:      "no",
		MinWidth:     gui.Some[float32](width),
		MaxWidth:     gui.Some[float32](width),
		CurtainColor: curtain,
		CustomView:   func(w *gui.Window) gui.View { return newUI(w).question(q) },
	})
}

func (u *ui) question(q question) gui.View {
	return column(gui.SpacingLarge,
		gui.Text(gui.TextCfg{
			Text: q.text, TextStyle: u.TextStyleSecondary, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}),
		u.dialogButtons(
			u.button("no", "", q.no, (*gui.Window).DialogDismiss),
			u.danger("yes", q.yes, func(w *gui.Window) {
				w.DialogDismiss()
				q.do(w)
			})))
}

// dialogButtons is the foot of a dialog. The button that goes on is last.
func (u *ui) dialogButtons(back, on gui.ButtonCfg) gui.View {
	return row(gui.SpacingSmall, space(), gui.Button(back), gui.Button(on))
}
