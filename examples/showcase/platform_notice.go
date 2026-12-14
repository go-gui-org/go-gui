package main

import (
	"runtime"

	"github.com/go-gui-org/go-gui/gui"
)

// onWeb reports whether the showcase runs in a browser (WASM). It is a
// var, not a const, so tests on desktop can set it and check the web
// path of each demo.
var onWeb = runtime.GOOS == "js"

// platformNotice is the plain text a demo shows in place of controls
// that do nothing on the current platform.
func platformNotice(text string) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      text,
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
		},
	})
}
