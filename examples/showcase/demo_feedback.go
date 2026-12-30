package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func demoButton(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Clicks: %d", app.ButtonClicks),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
			gui.Column(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: buttonFeatureRows(w),
			}),
		},
	})
}

func buttonFeatureRows(w *gui.Window) []gui.View {
	app := appState(w)
	buttonText := fmt.Sprintf("%d Clicks Given", app.ButtonClicks)
	buttonWidth := float32(160)
	progress := float32(math.Mod(float64(app.ButtonClicks)/25.0, 1.0))
	copyLabel := "Copy to clipboard"
	// Expiry is driven by the copy-reset animation below, not by
	// polling the wall clock here.
	if !app.ButtonCopyUntil.IsZero() {
		copyLabel = "Copied ✓"
	}

	return []gui.View{
		buttonFeatureRow("Plain ole button", gui.Button(gui.ButtonCfg{
			ID:         "showcase-button-plain",
			MinWidth:   buttonWidth,
			MaxWidth:   buttonWidth,
			SizeBorder: gui.NoBorder,
			Content:    []gui.View{gui.Text(gui.TextCfg{Text: buttonText})},
			OnClick:    showcaseButtonClick,
		})),
		buttonFeatureRow("Icon and label", gui.Button(gui.ButtonCfg{
			ID:      "showcase-button-icon",
			Label:   "Apply",
			Icon:    gui.IconCfg{Glyph: gui.IconCheck},
			OnClick: showcaseButtonClick,
		})),
		buttonFeatureRow("Disabled button", gui.Button(gui.ButtonCfg{
			ID:       "showcase-button-disabled",
			MinWidth: buttonWidth,
			MaxWidth: buttonWidth,
			Disabled: true,
			Content:  []gui.View{gui.Text(gui.TextCfg{Text: buttonText})},
		})),
		buttonFeatureRow("With border", gui.Button(gui.ButtonCfg{
			ID:         "showcase-button-border",
			MinWidth:   buttonWidth,
			MaxWidth:   buttonWidth,
			SizeBorder: gui.BorderPx(2), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
			Content:    []gui.View{gui.Text(gui.TextCfg{Text: buttonText})},
			OnClick:    showcaseButtonClick,
		})),
		buttonFeatureRow("With other content", gui.Button(gui.ButtonCfg{
			ID:         "showcase-button-progress",
			MinWidth:   200,
			MaxWidth:   200,
			Color:      gui.RGB(195, 105, 0),
			Colors:     gui.ColorSet{Hover: gui.RGB(195, 105, 0), Click: gui.RGB(205, 115, 0), Border: gui.RGB(160, 160, 160)},
			SizeBorder: gui.BorderPx(2), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
			Padding:    gui.CurrentTheme().PaddingMedium,

			VAlign: gui.Some(gui.VAlignMiddle),
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: strconv.Itoa(app.ButtonClicks), MinWidth: 25}),
				gui.ProgressBar(gui.ProgressBarCfg{
					// Distinct from the enclosing button's ID: the two
					// are separate widgets and must not share identity.
					ID:      "showcase-button-progress-bar",
					Percent: progress,
					Width:   75,
					Height:  gui.CurrentTheme().TextStyleDef.Size,
				}),
			},
			OnClick: showcaseButtonClick,
		})),
		buttonFeatureRow("Variants", gui.Row(gui.ContainerCfg{
			Sizing:  gui.FitFit,
			Spacing: gui.SpacingMedium,
			Content: []gui.View{
				gui.TextButtonVariant("Secondary", gui.ButtonSecondary, showcaseButtonClick),
				gui.TextButtonVariant("Primary", gui.ButtonPrimary, showcaseButtonClick),
				gui.TextButtonVariant("Ghost", gui.ButtonGhost, showcaseButtonClick),
				gui.TextButtonVariant("Danger", gui.ButtonDanger, showcaseButtonClick),
			},
		})),
		buttonFeatureRow("Copy feedback", gui.Button(gui.ButtonCfg{
			ID:       "showcase-button-copy",
			MinWidth: buttonWidth,
			MaxWidth: buttonWidth,
			Content:  []gui.View{gui.Text(gui.TextCfg{Text: copyLabel})},
			OnClick: func(ctx gui.EventCtx) {
				incrementButtonClicks(ctx.Window)
				appState(ctx.Window).ButtonCopyUntil = time.Now().Add(2 * time.Second)
				// The expiry is time-based, so nothing re-renders on its
				// own when it passes. Wake the frame loop after the
				// delay; re-adding the same ID restarts the timer when
				// the button is clicked again.
				ctx.Window.AnimationAdd(&gui.Animate{
					AnimID: "showcase-button-copy-reset",
					Delay:  2 * time.Second,
					Callback: func(_ *gui.Animate, win *gui.Window) {
						appState(win).ButtonCopyUntil = time.Time{}
					},
				})
				ctx.Consume()
			},
		})),
		buttonFeatureRow("Loading", gui.Button(gui.ButtonCfg{
			ID:      "showcase-button-loading",
			Variant: gui.ButtonPrimary,
			Label:   "Save",
			// While Loading is true the button shows a spinner, keeps its
			// width and focus, and ignores clicks (#1264).
			Loading: app.ButtonLoading,
			OnClick: func(ctx gui.EventCtx) {
				appState(ctx.Window).ButtonLoading = true
				// Simulated slow work: a real app starts its job here
				// and sets the flag back to false when the job ends.
				ctx.Window.AnimationAdd(&gui.Animate{
					AnimID: "showcase-button-loading-done",
					Delay:  2 * time.Second,
					Callback: func(_ *gui.Animate, win *gui.Window) {
						appState(win).ButtonLoading = false
					},
				})
				ctx.Consume()
			},
		})),
		buttonFeatureRow("Hold", gui.Button(gui.ButtonCfg{
			ID:      "showcase-button-hold",
			Variant: gui.ButtonDanger,
			Label:   fmt.Sprintf("Hold to delete (%d)", app.ButtonHoldCount),
			// OnClick fires only after the button is held for
			// HoldDuration; releasing early cancels it.
			HoldDuration: 1200 * time.Millisecond,
			OnClick: func(ctx gui.EventCtx) {
				appState(ctx.Window).ButtonHoldCount++
				ctx.Consume()
			},
		})),
	}
}

func buttonFeatureRow(label string, button gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		VAlign:  gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: label, TextStyle: gui.CurrentTheme().TextStyleBody}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
			button,
		},
	})
}

func incrementButtonClicks(w *gui.Window) {
	appState(w).ButtonClicks++
}

func showcaseButtonClick(ctx gui.EventCtx) {
	incrementButtonClicks(ctx.Window)
	ctx.Consume()
}

func demoProgressBar(_ *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.ProgressBar(gui.ProgressBarCfg{ID: "showcase-pb-25", Percent: 0.25, TextShow: true, Sizing: gui.FillFit}),
			gui.ProgressBar(gui.ProgressBarCfg{ID: "showcase-pb-50", Percent: 0.50, TextShow: true, Sizing: gui.FillFit}),
			gui.ProgressBar(gui.ProgressBarCfg{ID: "showcase-pb-75", Percent: 0.75, TextShow: true, Sizing: gui.FillFit}),
			gui.ProgressBar(gui.ProgressBarCfg{ID: "showcase-pb-indef", Indefinite: true, Sizing: gui.FillFit}),
		},
	})
}

func demoPulsar(w *gui.Window) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		Spacing: gui.SpacingSmall,
		VAlign:  gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Loading", TextStyle: gui.CurrentTheme().TextStyleBody}),
			gui.Pulsar(gui.PulsarCfg{
				Text1:     gui.IconSmile,
				Text2:     gui.IconSmileAlt,
				TextStyle: gui.CurrentTheme().TextStyleIconXLarge,
			}, w),
		},
	})
}

func demoBadge(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	badgeRow := func(content []gui.View) gui.View {
		return gui.Row(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingSmall,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			VAlign:     gui.VAlignMiddle,
			Content:    content,
		})
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingSmall,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Variants", TextStyle: t.TextStyleBodySmall.Bold()}),
			badgeRow([]gui.View{
				gui.Badge(gui.BadgeCfg{Label: "5"}),
				gui.Badge(gui.BadgeCfg{Label: "3", Variant: gui.BadgeInfo}),
				gui.Badge(gui.BadgeCfg{Label: "12", Variant: gui.BadgeSuccess}),
				gui.Badge(gui.BadgeCfg{Label: "7", Variant: gui.BadgeWarning}),
				gui.Badge(gui.BadgeCfg{Label: "99", Variant: gui.BadgeError}),
			}),
			gui.Text(gui.TextCfg{Text: "Tinted", TextStyle: t.TextStyleBodySmall.Bold()}),
			badgeRow([]gui.View{
				gui.Badge(gui.BadgeCfg{Label: "Open", Variant: gui.BadgeInfo, Fill: gui.BadgeFillTinted}),
				gui.Badge(gui.BadgeCfg{Label: "Paid", Variant: gui.BadgeSuccess, Fill: gui.BadgeFillTinted}),
				gui.Badge(gui.BadgeCfg{Label: "Due", Variant: gui.BadgeWarning, Fill: gui.BadgeFillTinted}),
				gui.Badge(gui.BadgeCfg{Label: "Failed", Variant: gui.BadgeError, Fill: gui.BadgeFillTinted}),
				gui.Badge(gui.BadgeCfg{Label: "Draft", Color: gui.RGB(140, 80, 200), Fill: gui.BadgeFillTinted}),
			}),
			gui.Text(gui.TextCfg{Text: "Border", TextStyle: t.TextStyleBodySmall.Bold()}),
			badgeRow([]gui.View{
				gui.Badge(gui.BadgeCfg{Label: "5", SizeBorder: gui.BorderThin}),
				gui.Badge(gui.BadgeCfg{Label: "Open", Variant: gui.BadgeInfo, Fill: gui.BadgeFillTinted, SizeBorder: gui.BorderThin}),
				gui.Badge(gui.BadgeCfg{Label: "Paid", Variant: gui.BadgeSuccess, Fill: gui.BadgeFillTinted, SizeBorder: gui.BorderThin}),
				gui.Badge(gui.BadgeCfg{Label: "Failed", Variant: gui.BadgeError, Fill: gui.BadgeFillTinted, SizeBorder: gui.BorderThin}),
			}),
			gui.Text(gui.TextCfg{Text: "Max cap", TextStyle: t.TextStyleBodySmall.Bold()}),
			badgeRow([]gui.View{
				gui.Badge(gui.BadgeCfg{Label: "5", Max: 99}),
				gui.Badge(gui.BadgeCfg{Label: "150", Max: 99, Variant: gui.BadgeError}),
				gui.Badge(gui.BadgeCfg{Label: "1000", Max: 999, Variant: gui.BadgeInfo}),
			}),
			gui.Text(gui.TextCfg{Text: "Dot mode", TextStyle: t.TextStyleBodySmall.Bold()}),
			badgeRow([]gui.View{
				gui.Badge(gui.BadgeCfg{Dot: true}),
				gui.Badge(gui.BadgeCfg{Dot: true, Variant: gui.BadgeInfo}),
				gui.Badge(gui.BadgeCfg{Dot: true, Variant: gui.BadgeSuccess}),
				gui.Badge(gui.BadgeCfg{Dot: true, Variant: gui.BadgeWarning}),
				gui.Badge(gui.BadgeCfg{Dot: true, Variant: gui.BadgeError}),
			}),
		},
	})
}

func demoCommandButton(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Count: %d", app.CmdButtonCount),
				TextStyle: t.TextStyleBody,
			}),
			sectionLabel(t, "Auto-labeled with shortcut hint"),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.CommandButton("sc.greet", gui.ButtonCfg{ID: "cb-greet"}),
					gui.CommandButton("sc.count", gui.ButtonCfg{ID: "cb-count"}),
				},
			}),
			sectionLabel(t, "Auto-disabled via CanExecute"),
			gui.CommandButton("sc.disabled", gui.ButtonCfg{ID: "cb-disabled"}),
		},
	})
}

func demoThemePicker(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	result := app.ThemePickerResult
	if result == "" {
		result = "(none)"
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Palette icon that opens a dropdown of registered themes.",
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.ThemePicker(gui.ThemePickerCfg{
				ID:          "theme-picker-demo",
				FloatAnchor: gui.FloatBottomLeft,
				FloatTieOff: gui.FloatTopLeft,
				OnSelect: func(name string, ctx gui.EventCtx) {
					appState(ctx.Window).ThemePickerResult = name
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + result,
				TextStyle: t.TextStyleBody,
			}),
			gui.Text(gui.TextCfg{
				Text:      "Custom icon",
				TextStyle: t.TextStyleTitleSmall,
			}),
			gui.ThemePicker(gui.ThemePickerCfg{
				ID:          "theme-picker-icon-demo",
				Icon:        gui.IconCfg{Glyph: gui.IconMoon, Color: t.ColorAccent},
				FloatAnchor: gui.FloatBottomLeft,
				FloatTieOff: gui.FloatTopLeft,
			}),
			gui.Text(gui.TextCfg{
				Text:      "Theme switcher built from a plain Combobox",
				TextStyle: t.TextStyleTitleSmall,
			}),
			themeCombobox(t),
		},
	})
}

// themeCombobox switches the window theme from a Combobox of the
// registered theme names. No dedicated widget is needed: ThemeGet and
// SetTheme do the work.
func themeCombobox(t gui.Theme) gui.View {
	return gui.Combobox(gui.ComboboxCfg{
		ID:    "theme-combobox-demo",
		Value: t.Name,
		Items: gui.ThemeRegisteredNames(),
		OnSelect: func(name string, ctx gui.EventCtx) {
			if theme, ok := gui.ThemeGet(name); ok {
				ctx.Window.SetTheme(theme)
			}
		},
	})
}

// isLightGround reports whether t sits on a light ground: its text
// reads darker than its background. Demo-local polarity check for
// literals that must suit the ground; library code keys on Theme.id
// instead, since names are not unique.
func isLightGround(t gui.Theme) bool {
	fg := t.TextStyleDef.Color
	bg := t.ColorBackground
	fgSum := uint(fg.R) + uint(fg.G) + uint(fg.B)
	bgSum := uint(bg.R) + uint(bg.G) + uint(bg.B)
	return fgSum < bgSum
}

// skeletonCustomColors returns the demo's explicit skeleton pair for
// t. The dark slate suits a dark ground only — on a light theme it
// reads as a near-black slab — so a light ground takes the same hue
// lifted, with the shimmer step kept.
func skeletonCustomColors(t gui.Theme) (base, highlight gui.Color) {
	if isLightGround(t) {
		return gui.RGB(200, 205, 218), gui.RGB(240, 245, 255)
	}
	return gui.RGB(60, 60, 80), gui.RGB(100, 100, 140)
}

func demoSkeleton(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	customBase, customHighlight := skeletonCustomColors(t)
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingSmall,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			sectionLabel(t, "Text Lines"),
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Spacing:    gui.SpacingSmall,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Skeleton(gui.SkeletonCfg{ID: "sk-line1", Sizing: gui.FillFixed, Height: 14}),
					gui.Skeleton(gui.SkeletonCfg{ID: "sk-line2", Sizing: gui.FixedFixed, Width: 260, Height: 14}),
					gui.Skeleton(gui.SkeletonCfg{ID: "sk-line3", Sizing: gui.FixedFixed, Width: 180, Height: 14}),
				},
			}),

			line(),
			sectionLabel(t, "Circle Avatar"),
			gui.Skeleton(gui.SkeletonCfg{
				ID:      "sk-avatar",
				Variant: gui.SkeletonCircle,
				Width:   48,
				Height:  48,
			}),

			line(),
			sectionLabel(t, "Card Layout"),
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Spacing:    gui.SpacingMedium,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				VAlign:     gui.VAlignTop,
				Content: []gui.View{
					gui.Skeleton(gui.SkeletonCfg{
						ID:      "sk-card-avatar",
						Variant: gui.SkeletonCircle,
						Width:   48,
						Height:  48,
					}),
					gui.Column(gui.ContainerCfg{
						Sizing:     gui.FillFit,
						Spacing:    gui.SpacingSmall,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Content: []gui.View{
							gui.Skeleton(gui.SkeletonCfg{ID: "sk-card-l1", Sizing: gui.FillFixed, Height: 14}),
							gui.Skeleton(gui.SkeletonCfg{ID: "sk-card-l2", Sizing: gui.FixedFixed, Width: 200, Height: 14}),
							gui.Skeleton(gui.SkeletonCfg{ID: "sk-card-l3", Sizing: gui.FixedFixed, Width: 140, Height: 14}),
						},
					}),
				},
			}),

			line(),
			sectionLabel(t, "Custom Colors"),
			gui.Skeleton(gui.SkeletonCfg{
				ID:             "sk-custom",
				Sizing:         gui.FillFixed,
				Height:         24,
				Color:          customBase,
				ColorHighlight: customHighlight,
			}),
		},
	})
}

// toastAnchorOptions maps each radio value in the toast demo to its
// anchor. The order is the order on screen.
var toastAnchorOptions = []struct {
	label, value string
	anchor       gui.ToastAnchor
}{
	{"Top left", "top-left", gui.ToastTopLeft},
	{"Top right", "top-right", gui.ToastTopRight},
	{"Bottom left", "bottom-left", gui.ToastBottomLeft},
	{"Bottom right", "bottom-right", gui.ToastBottomRight},
}

// withToastAnchor returns t with anchor a. The anchor is part of
// ThemeCfg (#1103); the rest of the theme stays the same.
func withToastAnchor(t gui.Theme, a gui.ToastAnchor) gui.Theme {
	return t.With(func(c *gui.ThemeCfg) { c.ToastAnchor = gui.Some(a) })
}

// toastAnchorValue returns the radio value for the anchor of t. The
// theme is the only record of the anchor, so a theme change elsewhere
// in the showcase shows here at once. Unset is bottom right, the gui
// default.
func toastAnchorValue(t gui.Theme) string {
	a := t.Cfg.ToastAnchor.Get(gui.ToastBottomRight)
	for _, o := range toastAnchorOptions {
		if o.anchor == a {
			return o.value
		}
	}
	return "bottom-right"
}

func demoToast(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	options := make([]gui.RadioOption, 0, len(toastAnchorOptions))
	for _, o := range toastAnchorOptions {
		options = append(options, gui.NewRadioOption(o.label, o.value))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-toast",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Show Toast", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.Toast(gui.ToastCfg{Title: "showcase", Body: "Hello from showcase!"})
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-toast-dismiss",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Dismiss All", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.ToastDismissAll()
						},
					}),
				},
			}),
			gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
				ID:       "toast-anchor",
				Title:    "Anchor",
				TitleBG:  t.ColorBackground,
				Value:    toastAnchorValue(w.Theme()),
				Options:  options,
				OnSelect: selectToastAnchor,
			}),
		},
	})
}

// selectToastAnchor moves the toasts to the chosen corner and shows
// one there, so the change is visible at once.
func selectToastAnchor(value string, ctx gui.EventCtx) {
	for _, o := range toastAnchorOptions {
		if o.value != value {
			continue
		}
		ctx.Window.SetTheme(withToastAnchor(ctx.Window.Theme(), o.anchor))
		ctx.Window.Toast(gui.ToastCfg{Title: o.label, Body: "New toasts stack in this corner."})
		ctx.Consume()
		return
	}
}
