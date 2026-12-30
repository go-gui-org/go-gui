package main

import (
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/highlight"
)

func demoDialog(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Wrap(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-msg",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Message", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Dialog(gui.DialogCfg{
								Title:      "Information",
								Body:       "This is a message dialog.",
								DialogType: gui.DialogMessage,
								OnOkYes: func(w *gui.Window) {
									appState(w).DialogResult = "OK"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-confirm",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Confirm", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Dialog(gui.DialogCfg{
								Title:      "Confirm Action",
								Body:       "Are you sure you want to proceed?",
								DialogType: gui.DialogConfirm,
								OnOkYes: func(w *gui.Window) {
									appState(w).DialogResult = "Yes"
								},
								OnCancelNo: func(w *gui.Window) {
									appState(w).DialogResult = "No"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-prompt",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Prompt", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Dialog(gui.DialogCfg{
								Title:      "Input Required",
								Body:       "Enter your name:",
								DialogType: gui.DialogPrompt,
								OnReply: func(reply string, w *gui.Window) {
									appState(w).DialogResult = "Reply: " + reply
								},
								OnCancelNo: func(w *gui.Window) {
									appState(w).DialogResult = "Cancelled"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-custom",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Custom", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Dialog(gui.DialogCfg{
								Title:      "Custom Dialog",
								DialogType: gui.DialogCustom,
								CustomView: func(*gui.Window) gui.View {
									return gui.Column(gui.ContainerCfg{
										Sizing:  gui.FillFit,
										Spacing: gui.SpacingMedium,
										Padding: gui.PaddingSmall,
										Content: []gui.View{
											gui.Text(gui.TextCfg{
												Text:      "This dialog has custom content.",
												TextStyle: t.TextStyleBody,
											}),
											gui.ProgressBar(gui.ProgressBarCfg{
												ID:       "showcase-dialog-pb",
												Percent:  0.65,
												TextShow: true,
												Sizing:   gui.FillFit,
											}),
										},
									})
								},
								OnOkYes: func(w *gui.Window) {
									appState(w).DialogResult = "Custom OK"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-alert-warn",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Alert", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Alert(gui.AlertCfg{
								Title: "Disk almost full",
								Body:  "Free space before you save.",
								Level: gui.AlertWarning,
								OnDismiss: func(w *gui.Window) {
									appState(w).DialogResult = "Alert closed"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-dialog-alert-crit",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Critical alert", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Alert(gui.AlertCfg{
								Title: "Disk almost full",
								Body:  "The file could not be written.",
								Level: gui.AlertCritical,
								OnDismiss: func(w *gui.Window) {
									appState(w).DialogResult = "Alert closed"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-drawer-start",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Drawer", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Drawer(gui.DrawerCfg{
								Title: "Filters",
								Content: func(*gui.Window) gui.View {
									return gui.Text(gui.TextCfg{
										Text: "Click the dimmed window or press Escape to close.",
										Mode: gui.TextModeWrap,
									})
								},
								OnDismiss: func(_ gui.DismissReason, dw *gui.Window) {
									appState(dw).DialogResult = "Drawer closed"
								},
							})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-drawer-bottom",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Bottom drawer", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Drawer(gui.DrawerCfg{
								Title: "Details",
								Edge:  gui.DrawerBottom,
								Size:  240,
								Content: func(*gui.Window) gui.View {
									return gui.Text(gui.TextCfg{Text: "A panel on the bottom edge."})
								},
							})
						},
					}),
				},
			}),
			line(),
			sectionLabel(t, "Native File Dialogs"),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-open-file",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconFolder, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Open", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							np := ctx.Window.NativePlatformBackend()
							if np == nil {
								appState(ctx.Window).DialogResult = "No native platform"
								ctx.Consume()
								return
							}
							r := np.ShowOpenDialog("Open File", "", nil, false)
							a := appState(ctx.Window)
							if len(r.Paths) > 0 {
								a.DialogResult = "Opened: " + r.Paths[0].Path
							} else {
								a.DialogResult = "Open cancelled"
							}
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-save-file",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconDownload, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Save", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							np := ctx.Window.NativePlatformBackend()
							if np == nil {
								appState(ctx.Window).DialogResult = "No native platform"
								ctx.Consume()
								return
							}
							r := np.ShowSaveDialog("Save File", "", "untitled.txt", ".txt", nil, true)
							a := appState(ctx.Window)
							if len(r.Paths) > 0 {
								a.DialogResult = "Save: " + r.Paths[0].Path
							} else {
								a.DialogResult = "Save cancelled"
							}
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-folder",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconFolder, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Folder", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							np := ctx.Window.NativePlatformBackend()
							if np == nil {
								appState(ctx.Window).DialogResult = "No native platform"
								ctx.Consume()
								return
							}
							r := np.ShowFolderDialog("Select Folder", "")
							a := appState(ctx.Window)
							if len(r.Paths) > 0 {
								a.DialogResult = "Folder: " + r.Paths[0].Path
							} else {
								a.DialogResult = "Folder cancelled"
							}
						},
					}),
				},
			}),
			line(),
			sectionLabel(t, "In-Window File Browser"),
			gui.Text(gui.TextCfg{
				Text: "The same browser Native*Dialog shows when the OS has no picker. " +
					"These buttons force it on every OS.",
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-inwindow-open",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconFolder, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Open", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.InWindowOpenDialog(gui.NativeOpenDialogCfg{
								Title:         "Open File",
								AllowMultiple: true,
								Filters: []gui.NativeFileFilter{
									{Name: "Go", Extensions: []string{"go"}},
									{Name: "Markdown", Extensions: []string{"md"}},
								},
								OnDone: inWindowDialogDone("Opened"),
							})
							ctx.Consume()
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-inwindow-save",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconDownload, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Save", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							// Only reports the path. The demo writes nothing.
							ctx.Window.InWindowSaveDialog(gui.NativeSaveDialogCfg{
								Title:            "Save File",
								DefaultName:      "untitled",
								DefaultExtension: "txt",
								ConfirmOverwrite: true,
								OnDone:           inWindowDialogDone("Save"),
							})
							ctx.Consume()
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-inwindow-folder",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconFolder, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Folder", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.InWindowFolderDialog(gui.NativeFolderDialogCfg{
								Title:  "Select Folder",
								OnDone: inWindowDialogDone("Folder"),
							})
							ctx.Consume()
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Result: " + app.DialogResult,
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}

// inWindowDialogDone writes an in-window file dialog result to the
// shared result line. verb names the action ("Opened", "Save", ...).
func inWindowDialogDone(verb string) func(gui.NativeDialogResult, *gui.Window) {
	return func(r gui.NativeDialogResult, w *gui.Window) {
		a := appState(w)
		switch r.Status {
		case gui.DialogOK:
			a.DialogResult = verb + ": " + strings.Join(r.PathStrings(), ", ")
		case gui.DialogCancel:
			a.DialogResult = verb + " cancelled"
		default:
			a.DialogResult = "Error: " + r.ErrorMessage
		}
	}
}

func demoNotification(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Button(gui.ButtonCfg{
				ID: "btn-notify",
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: gui.IconBell, TextStyle: t.TextStyleIconMedium}),
					gui.Text(gui.TextCfg{Text: "Send Notification", TextStyle: t.TextStyleBody}),
				},
				OnClick: func(ctx gui.EventCtx) {
					ctx.Window.NativeNotification(gui.NativeNotificationCfg{
						Title: "showcase",
						Body:  "Hello from go-gui showcase!",
						OnDone: func(r gui.NativeNotificationResult, w *gui.Window) {
							a := appState(w)
							switch r.Status {
							case gui.NotificationOK:
								a.NotifyResult = "Notification sent"
							case gui.NotificationDenied:
								a.NotifyResult = "Permission denied"
							default:
								a.NotifyResult = "Error: " + r.ErrorMessage
							}
						},
					})
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      app.NotifyResult,
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}

func demoInspector(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	inspectorStyle := gui.DefaultMarkdownStyle()
	inspectorStyle.CodeHighlighter = highlight.Default()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			w.Markdown(gui.MarkdownCfg{
				ID:      "inspector-info",
				Padding: gui.NoPadding,
				Style:   inspectorStyle,
				Source: `Press **F12** to toggle the inspector. ` +
					`Excluded in prod builds (` + "`-tags prod`" + `).

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| F12 | Toggle inspector on/off |
| Alt+Left / Alt+Right | Resize panel |
| Alt+Up | Move panel to opposite side |

## Features

- **Layout tree** — navigable tree of every node with type, size, and ID
- **Property detail** — select a node to see position, size, sizing, ` +
					`padding, spacing, color, radius, focus, scroll, alignment, ` +
					`float, clip, opacity, events, and child count
- **Wireframe highlight** — selected node outlined in cyan; ` +
					`padding area in green`,
			}),
			sectionLabel(t, "Try It"),
			gui.Text(gui.TextCfg{
				Text:      "Press F12 to open the inspector now.",
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}

func demoContextMenu(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)

	action := func(id string, ctx gui.EventCtx) {
		appState(ctx.Window).ContextMenuResult = id
		ctx.Consume()
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			sectionLabel(t, "Basic Context Menu"),
			gui.ContextMenu(w, gui.ContextMenuCfg{
				ID:     "ctx-basic",
				Sizing: gui.FillFit,
				Items: []gui.MenuItemCfg{
					{ID: "cut", Text: "Cut"},
					{ID: "copy", Text: "Copy"},
					{ID: "paste", Text: "Paste"},
					gui.MenuSeparator(),
					{ID: "delete", Text: "Delete"},
				},
				Action: action,
				Content: []gui.View{
					gui.Column(gui.ContainerCfg{
						Sizing:  gui.FillFit,
						Color:   t.ColorPanel,
						Padding: gui.PaddingLarge,
						Radius:  gui.RadiusMedium,
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text:      "Right-click here for a basic menu",
								TextStyle: t.TextStyleBody,
							}),
						},
					}),
				},
			}),
			line(),
			sectionLabel(t, "With Submenus and Subtitles"),
			gui.ContextMenu(w, gui.ContextMenuCfg{
				ID:     "ctx-sub",
				Sizing: gui.FillFit,
				Items: []gui.MenuItemCfg{
					gui.MenuSubtitle("Edit"),
					{ID: "cut2", Text: "Cut"},
					{ID: "copy2", Text: "Copy"},
					{ID: "paste2", Text: "Paste"},
					gui.MenuSeparator(),
					gui.MenuSubmenu("format", "Format", []gui.MenuItemCfg{
						{ID: "bold", Text: "Bold"},
						{ID: "italic", Text: "Italic"},
						{ID: "underline", Text: "Underline"},
					}),
					gui.MenuSeparator(),
					gui.MenuSubtitle("View"),
					{ID: "zoom_in", Text: "Zoom In"},
					{ID: "zoom_out", Text: "Zoom Out"},
				},
				Action: action,
				Content: []gui.View{
					gui.Column(gui.ContainerCfg{
						Sizing:  gui.FillFit,
						Color:   t.ColorPanel,
						Padding: gui.PaddingLarge,
						Radius:  gui.RadiusMedium,
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text:      "Right-click here for submenus",
								TextStyle: t.TextStyleBody,
							}),
						},
					}),
				},
			}),
			line(),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + app.ContextMenuResult,
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}

func demoTooltip(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.WithTooltip(w, gui.WithTooltipCfg{
				Text: "This is a tooltip!",
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-tooltip",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Hover me", TextStyle: t.TextStyleBody}),
						},
					}),
				},
			}),
			gui.WithTooltip(w, gui.WithTooltipCfg{
				Text: "Another tooltip with more text",
				Content: []gui.View{
					gui.Badge(gui.BadgeCfg{
						Label:   "Tip",
						Variant: gui.BadgeInfo,
					}),
				},
			}),
			// A card with its own content. Text stays the accessible
			// description.
			gui.WithTooltip(w, gui.WithTooltipCfg{
				Text: "Save, Ctrl+S",
				Card: func(*gui.Window) []gui.View {
					return []gui.View{
						gui.Text(gui.TextCfg{Text: "Save", TextStyle: t.TextStyleBody}),
						gui.Text(gui.TextCfg{Text: "Ctrl+S", TextStyle: t.TextStyleSecondary}),
					}
				},
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{ID: "btn-tooltip-card", Label: "Custom card"}),
				},
			}),
			// A toolbar: after the first card, its neighbors open at once.
			gui.Row(gui.ContainerCfg{
				Sizing: gui.FitFit, SizeBorder: gui.NoBorder, Padding: gui.NoPadding,
				Spacing: gui.SpacingSmall,
				Content: []gui.View{
					tooltipToolButton(w, "tool-cut", "Cut"),
					tooltipToolButton(w, "tool-copy", "Copy"),
					tooltipToolButton(w, "tool-paste", "Paste"),
				},
			}),
		},
	})
}

// tooltipToolButton is one button of the tooltip demo's toolbar.
func tooltipToolButton(w *gui.Window, id, label string) gui.View {
	return gui.WithTooltip(w, gui.WithTooltipCfg{
		Text:    label + " the selection",
		Content: []gui.View{gui.Button(gui.ButtonCfg{ID: id, Label: label})},
	})
}

// demoPopover shows a Popover opened from a Button. The trigger wires
// toggle into its own OnClick, because a Button handles its own press.
func demoPopover(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	// The demo sits in the detail pane's scope, so the popover's
	// effective ID is the pane's joined to its leaf. Open and Dismiss
	// take that effective ID.
	popID := gui.ScopeID(scrollDetail, "pop-basic")

	trigger := func(label string, toggle func(gui.EventCtx)) gui.View {
		return gui.Button(gui.ButtonCfg{
			Content: []gui.View{gui.Text(gui.TextCfg{Text: label})},
			OnClick: func(ctx gui.EventCtx) {
				toggle(ctx)
				ctx.Consume()
			},
		})
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			sectionLabel(t, "Basic Popover"),
			gui.Popover(w, gui.PopoverCfg{
				ID: "pop-basic",
				Trigger: func(toggle func(gui.EventCtx)) gui.View {
					return trigger("Open popover", toggle)
				},
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      "Any content goes here.",
						TextStyle: t.TextStyleBody,
					}),
					gui.Button(gui.ButtonCfg{
						Content: []gui.View{gui.Text(gui.TextCfg{Text: "Close"})},
						OnClick: func(ctx gui.EventCtx) {
							gui.PopoverDismiss(popID, ctx.Window)
							ctx.Consume()
						},
					}),
				},
			}),
			// Code can open the popover too, and ask whether it is open.
			gui.Button(gui.ButtonCfg{
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: "Open from code",
				})},
				OnClick: func(ctx gui.EventCtx) {
					if !gui.PopoverIsOpen(popID, ctx.Window) {
						gui.PopoverShow(popID, ctx.Window)
					}
					ctx.Consume()
				},
			}),
			line(),
			sectionLabel(t, "Placement Right, with a field"),
			gui.Popover(w, gui.PopoverCfg{
				ID:         "pop-right",
				OverlayCfg: gui.OverlayCfg{Placement: gui.PlacementRightCenter},
				Trigger: func(toggle func(gui.EventCtx)) gui.View {
					return trigger("Rename", toggle)
				},
				Content: []gui.View{
					gui.Input(gui.InputCfg{
						ID:          "pop-right-name",
						Placeholder: "New name",
						// Input is controlled: it shows Text, so keep what
						// the user types.
						Text: appState(w).PopoverName,
						OnTextChanged: func(s string, ctx gui.EventCtx) {
							appState(ctx.Window).PopoverName = s
						},
						Sizing: gui.FixedFit,
						Width:  180,
					}),
				},
			}),
		},
	})
}

// demoMenuButton shows a MenuButton. The app keeps what the user chose,
// because the widget only reports the item ID.
func demoMenuButton(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	st := appState(w)
	items := []gui.MenuItemCfg{
		{ID: "mb-new", Text: "New"},
		{ID: "mb-open", Text: "Open"},
		gui.MenuSeparator(),
		gui.MenuSubmenu("mb-export", "Export", []gui.MenuItemCfg{
			{ID: "mb-export-pdf", Text: "PDF"},
			{ID: "mb-export-png", Text: "PNG"},
		}),
	}
	pick := func(id string, ctx gui.EventCtx) {
		appState(ctx.Window).MenuButtonPick = id
	}
	label := "Nothing chosen yet."
	if st.MenuButtonPick != "" {
		label = "Chose: " + st.MenuButtonPick
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			sectionLabel(t, "Menu Button"),
			gui.MenuButton(w, gui.MenuButtonCfg{
				ID:     "mb-basic",
				Label:  "File",
				Items:  items,
				Action: pick,
			}),
			gui.Text(gui.TextCfg{Text: label, TextStyle: t.TextStyleBody}),
			// Code can open and close the menu too. The demo sits in the
			// detail pane's scope, so the effective ID is the pane's joined
			// to the leaf.
			gui.Button(gui.ButtonCfg{
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "Toggle from code"})},
				OnClick: func(ctx gui.EventCtx) {
					id := gui.ScopeID(scrollDetail, "mb-basic")
					if gui.MenuButtonIsOpen(id, ctx.Window) {
						gui.MenuButtonDismiss(id, ctx.Window)
					} else {
						gui.MenuButtonShow(id, ctx.Window)
					}
					ctx.Consume()
				},
			}),
			line(),
			sectionLabel(t, "Check and radio items"),
			gui.MenuButton(w, gui.MenuButtonCfg{
				ID:    "mb-view",
				Label: "View",
				Items: menuViewItems(st),
				Action: func(id string, ctx gui.EventCtx) {
					// The app owns the marks: flip them here. The items keep
					// the menu open, so it shows the new state at once.
					s := appState(ctx.Window)
					switch id {
					case "mb-wrap":
						s.MenuViewWrap = !s.MenuViewWrap
					case "mb-small", "mb-medium", "mb-large":
						s.MenuViewSize = id
					}
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      menuViewSummary(st),
				TextStyle: t.TextStyleBody,
			}),
			line(),
			sectionLabel(t, "Placement Right, primary variant"),
			gui.MenuButton(w, gui.MenuButtonCfg{
				ID:         "mb-right",
				Label:      "More",
				Variant:    gui.ButtonPrimary,
				OverlayCfg: gui.OverlayCfg{Placement: gui.PlacementRightStart},
				Items:      items,
				Action:     pick,
			}),
		},
	})
}

// menuViewItems builds the View menu of the check and radio demo from the
// app state. The widget keeps no mark of its own.
func menuViewItems(st *ShowcaseApp) []gui.MenuItemCfg {
	size := st.MenuViewSize
	if size == "" {
		size = "mb-medium"
	}
	// The view settings stay open, so one visit can set several.
	wrap := gui.MenuItemCheck("mb-wrap", "Word wrap", st.MenuViewWrap)
	wrap.KeepOpen = true
	wrap.Icon = gui.IconCfg{Glyph: gui.IconEdit}
	radio := func(id, text string) gui.MenuItemCfg {
		item := gui.MenuItemRadio(id, text, size == id)
		item.KeepOpen = true
		return item
	}
	return []gui.MenuItemCfg{
		wrap,
		gui.MenuSeparator(),
		radio("mb-small", "Small"),
		radio("mb-medium", "Medium"),
		radio("mb-large", "Large"),
	}
}

func menuViewSummary(st *ShowcaseApp) string {
	size := st.MenuViewSize
	if size == "" {
		size = "mb-medium"
	}
	wrap := "off"
	if st.MenuViewWrap {
		wrap = "on"
	}
	return "Word wrap " + wrap + ", size " + size[len("mb-"):] + "."
}
