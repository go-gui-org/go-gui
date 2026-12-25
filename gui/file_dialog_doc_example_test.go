package gui_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// This file is the source of the file dialog Go blocks in the showcase
// dialog guide (#1690). Each block is a marked region here, quoted byte
// for byte and pinned by examples/showcase/sound_snippet_test.go. The
// tests at the end run the quoted code.

type fileDialogApp struct {
	Path  string
	Error string
}

// doc:snippet-begin file-dialog-open
//
// Quoted in widget_dialog.md under "File Dialogs".

// openDocument asks for a file and keeps its path.
func openDocument(w *gui.Window) {
	w.NativeOpenDialog(gui.NativeOpenDialogCfg{
		Title: "Open document",
		Filters: []gui.NativeFileFilter{
			{Name: "Documents", Extensions: []string{"pdf", "txt", "md"}},
		},
		OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
			app := gui.State[fileDialogApp](w)
			switch r.Status {
			case gui.DialogOK:
				app.Path = r.Paths[0].Path
			case gui.DialogError:
				app.Error = r.ErrorCode + ": " + r.ErrorMessage
			}
		},
	})
}

// doc:snippet-end file-dialog-open

// doc:snippet-begin file-dialog-filters
//
// Quoted in widget_dialog.md under "File Type Filters".

// sourceFilters offers Go files, web files, or every file.
var sourceFilters = []gui.NativeFileFilter{
	{Name: "Go source", Extensions: []string{"go"}},
	{Name: "Web pages", Extensions: []string{"html", "css"}},
	{Name: "All files", Extensions: []string{"*"}},
}

// doc:snippet-end file-dialog-filters

// doc:snippet-begin file-dialog-save
//
// Quoted in widget_dialog.md under "Default Extension".

// saveNotes asks where to save. The suggested name has the extension, so
// every dialog starts with it.
func saveNotes(w *gui.Window) {
	w.NativeSaveDialog(gui.NativeSaveDialogCfg{
		Title:            "Save notes",
		DefaultName:      "notes.txt",
		DefaultExtension: "txt",
		ConfirmOverwrite: true,
		OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
			if r.Status != gui.DialogOK {
				return
			}
			gui.State[fileDialogApp](w).Path = r.Paths[0].Path
		},
	})
}

// doc:snippet-end file-dialog-save

func fileDialogDocWindow(t *testing.T) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: &fileDialogApp{}, Width: 700, Height: 700})
	w.TestRender(func(*gui.Window) gui.View { return gui.Column(gui.ContainerCfg{}) })
	return w
}

// A test window has no OS picker, so each call opens the in-window
// browser. A filter the library rejects would open nothing.
func TestFileDialogDocExamples(t *testing.T) {
	for name, show := range map[string]func(*gui.Window){
		"open": openDocument,
		"save": saveNotes,
		"filters": func(w *gui.Window) {
			w.NativeOpenDialog(gui.NativeOpenDialogCfg{Filters: sourceFilters})
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := fileDialogDocWindow(t)
			show(w)
			w.TestStep(0)
			if app := gui.State[fileDialogApp](w); !w.DialogIsVisible() || app.Error != "" {
				t.Fatalf("no dialog opened: %+v", app)
			}
		})
	}
}
