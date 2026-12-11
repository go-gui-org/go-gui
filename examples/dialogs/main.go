// This example demonstrates custom dialogs and native file dialogs.
// Dialogs demonstrates custom dialogs and native file dialogs.
package main

import (
	"fmt"
	"strings"

	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

type App struct {
	LightTheme bool
	Clicks     int
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		State:  &App{},
		Title:  "dialogs",
		Width:  640,
		Height: 550,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)
	theme := gui.CurrentTheme()

	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		HAlign: gui.HAlignCenter,
		Content: []gui.View{
			toggleTheme(app, theme),
			gui.Column(gui.ContainerCfg{
				Title:   "Custom Dialogs",
				TitleBG: theme.ColorBackground,
				Padding: gui.PaddingLarge,

				Content: []gui.View{
					messageButton(),
					confirmButton(),
					promptButton(),
					customButton(),
				},
			}),
			gui.Column(gui.ContainerCfg{
				Title:   "Native Dialogs",
				TitleBG: theme.ColorBackground,
				Padding: gui.PaddingLarge,

				Content: []gui.View{
					nativeOpenButton(),
					nativeSaveButton(),
					nativeFolderButton(),
					nativeMessageButton(),
					nativeConfirmButton(),
				},
			}),
		},
	})
}

func messageButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_message",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "DialogMessage",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.Dialog(gui.DialogCfg{
				AlignButtons: gui.HAlignEnd,
				DialogType:   gui.DialogMessage,
				Title:        "Title Displays Here",
				Body: "body text displays here...\n\n" +
					"Multi-line text supported.\n" +
					"See DialogCfg for other parameters\n\n" +
					"Buttons can be left/center/right aligned",
			})
		},
	})
}

func confirmButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_confirm",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "DialogConfirm",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.Dialog(gui.DialogCfg{
				DialogType: gui.DialogConfirm,
				Title:      "Destroy All Data?",
				Body:       "Are you sure?",
				OnOkYes: func(w *gui.Window) {
					w.Dialog(gui.DialogCfg{Title: "Clicked Yes"})
				},
				OnCancelNo: func(w *gui.Window) {
					w.Dialog(gui.DialogCfg{Title: "Clicked No"})
				},
			})
		},
	})
}

func promptButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_prompt",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "DialogPrompt",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.Dialog(gui.DialogCfg{
				DialogType: gui.DialogPrompt,
				Title:      "Monty Python Quiz",
				Body:       "What is your quest?",
				OnReply: func(reply string, w *gui.Window) {
					w.Dialog(gui.DialogCfg{
						Title: "Replied",
						Body:  reply,
					})
				},
				OnCancelNo: func(w *gui.Window) {
					w.Dialog(gui.DialogCfg{Title: "Canceled"})
				},
			})
		},
	})
}

func customButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_custom",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "DialogCustom",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.Dialog(gui.DialogCfg{
				DialogType: gui.DialogCustom,
				// CustomView runs on every frame while the dialog shows, so
				// the count below reads the current state after each click.
				CustomView: func(w *gui.Window) gui.View {
					app := gui.State[App](w)
					return gui.Column(gui.ContainerCfg{
						HAlign: gui.HAlignCenter,
						VAlign: gui.VAlignMiddle,
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text: fmt.Sprintf("Custom Content: %d clicks", app.Clicks),
							}),
							gui.Button(gui.ButtonCfg{
								ID: "dlg_custom_count",
								Content: []gui.View{gui.Text(gui.TextCfg{
									Text: "Click Me",
								})},
								OnClick: func(ctx gui.EventCtx) {
									gui.State[App](ctx.Window).Clicks++
									ctx.Consume()
								},
							}),
							gui.Button(gui.ButtonCfg{
								ID: "dlg_custom_close",
								Content: []gui.View{gui.Text(gui.TextCfg{
									Text: "Close Me",
								})},
								OnClick: func(ctx gui.EventCtx) {
									ctx.Window.DialogDismiss()
									ctx.Consume()
								},
							}),
						},
					})
				},
			})
		},
	})
}

func nativeOpenButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_native_open",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "NativeOpenDialog",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.NativeOpenDialog(gui.NativeOpenDialogCfg{
				Title:         "Open Files",
				AllowMultiple: true,
				Filters: []gui.NativeFileFilter{
					{Name: "Images", Extensions: []string{
						"png", "jpg", "jpeg",
					}},
					{Name: "Docs", Extensions: []string{
						"txt", "md",
					}},
				},
				OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
					showNativeResult("NativeOpenDialog", r, w)
				},
			})
		},
	})
}

func nativeSaveButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_native_save",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "NativeSaveDialog",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.NativeSaveDialog(gui.NativeSaveDialogCfg{
				Title:            "Save As",
				DefaultName:      "untitled",
				DefaultExtension: "txt",
				Filters: []gui.NativeFileFilter{
					{Name: "Text", Extensions: []string{"txt"}},
				},
				OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
					showNativeResult("NativeSaveDialog", r, w)
				},
			})
		},
	})
}

func nativeFolderButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_native_folder",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "NativeFolderDialog",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.NativeFolderDialog(gui.NativeFolderDialogCfg{
				Title: "Choose Folder",
				OnDone: func(r gui.NativeDialogResult, w *gui.Window) {
					showNativeResult("NativeFolderDialog", r, w)
				},
			})
		},
	})
}

func nativeMessageButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_native_message",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "NativeMessageDialog",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.NativeMessageDialog(gui.NativeMessageDialogCfg{
				Title: "Native Message",
				Body:  "This is a native OS message dialog.",
				Level: gui.AlertInfo,
				OnDone: func(r gui.NativeAlertResult, w *gui.Window) {
					showAlertResult("NativeMessageDialog", r, w)
				},
			})
		},
	})
}

func nativeConfirmButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:     "dlg_native_confirm",
		Sizing: gui.FillFit,
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: "NativeConfirmDialog",
		})},
		OnClick: func(ctx gui.EventCtx) {
			ctx.Window.NativeConfirmDialog(gui.NativeConfirmDialogCfg{
				Title: "Native Confirm",
				Body:  "Do you want to proceed?",
				Level: gui.AlertWarning,
				OnDone: func(r gui.NativeAlertResult, w *gui.Window) {
					showAlertResult("NativeConfirmDialog", r, w)
				},
			})
		},
	})
}

func showAlertResult(kind string, r gui.NativeAlertResult,
	w *gui.Window) {
	var body string
	switch r.Status {
	case gui.DialogOK:
		body = "OK / Yes"
	case gui.DialogCancel:
		body = "Canceled / No"
	case gui.DialogError:
		switch {
		case r.ErrorCode != "" && r.ErrorMessage != "":
			body = r.ErrorCode + ": " + r.ErrorMessage
		case r.ErrorMessage != "":
			body = r.ErrorMessage
		default:
			body = "Unknown error."
		}
	default:
		body = fmt.Sprintf("Status %d.", r.Status)
	}
	w.Dialog(gui.DialogCfg{Title: kind, Body: body})
}

func showNativeResult(kind string, r gui.NativeDialogResult,
	w *gui.Window) {
	var body string
	switch r.Status {
	case gui.DialogOK:
		paths := r.PathStrings()
		if len(paths) == 0 {
			body = "No paths returned."
		} else {
			body = strings.Join(paths, "\n")
		}
	case gui.DialogCancel:
		body = "Canceled."
	case gui.DialogError:
		switch {
		case r.ErrorCode != "" && r.ErrorMessage != "":
			body = r.ErrorCode + ": " + r.ErrorMessage
		case r.ErrorMessage != "":
			body = r.ErrorMessage
		default:
			body = "Unknown error."
		}
	default:
		body = fmt.Sprintf("Status %d.", r.Status)
	}
	w.Dialog(gui.DialogCfg{Title: kind, Body: body})
}

func toggleTheme(app *App, theme gui.Theme) gui.View {
	return gui.Row(gui.ContainerCfg{
		HAlign:  gui.HAlignEnd,
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Checkbox(gui.CheckboxCfg{
				ID:           "dialogs_toggle_theme",
				TextSelect:   gui.IconMoon,
				TextUnselect: gui.IconSunnyO,
				TextStyle:    theme.TextStyleIconMedium,
				Padding:      gui.PaddingSmall,

				Selected: app.LightTheme,
				OnClick: func(ctx gui.EventCtx) {
					a := gui.State[App](ctx.Window)
					a.LightTheme = !a.LightTheme
					if a.LightTheme {
						ctx.Window.SetTheme(gui.ThemeLight)
					} else {
						ctx.Window.SetTheme(gui.ThemeDark)
					}
				},
			}),
		},
	})
}
