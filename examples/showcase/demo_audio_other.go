//go:build js || android || ios

package main

import "github.com/go-gui-org/go-gui/gui"

func demoAudio(_ *gui.Window) gui.View {
	return platformNotice("Audio not available on this platform.")
}

// widgetSoundControls has no audio backend on these targets, so the
// Sound Feedback page shows why rather than a dead switch.
func widgetSoundControls(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Text(gui.TextCfg{
		Text:      "Widget sound is not available on this platform.",
		TextStyle: t.TextStyleBodySmall,
		Mode:      gui.TextModeWrap,
	})
}
