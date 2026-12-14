package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestPlatformNoticeOnWeb: on the web the Multi-Window, Print and Window
// Opacity demos have controls that do nothing (#1531). There each demo
// must show a plain notice and none of its controls. On desktop the
// controls stay.
func TestPlatformNoticeOnWeb(t *testing.T) {
	cases := []struct {
		name     string
		demo     func(*gui.Window) gui.View
		notice   string
		controls []string
	}{
		{"multi_window", demoMultiWindow, "Multiple windows are not available on the web",
			[]string{"btn-open-child-window"}},
		{"printing", demoPrinting, "Print and PDF export are not available on the web",
			[]string{"btn-export-pdf", "btn-print"}},
		{"window_opacity", demoWindowOpacity, "Window opacity is not available on the web",
			[]string{"showcase-window-opacity"}},
	}
	for _, web := range []bool{true, false} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/web=%v", tc.name, web), func(subT *testing.T) {
				saved := onWeb
				onWeb = web
				subT.Cleanup(func() { onWeb = saved })

				w := gui.NewTestWindow(subT, gui.WindowCfg{State: newShowcaseApp()})
				layout := gui.GenerateViewLayout(tc.demo(w), w)
				ids, texts := collectIDsAndTexts(&layout)

				hasNotice := strings.Contains(texts, tc.notice)
				if hasNotice != web {
					subT.Errorf("onWeb=%v: notice shown = %v, want %v", web, hasNotice, web)
				}
				for _, id := range tc.controls {
					if ids[id] == web {
						subT.Errorf("onWeb=%v: control %q present = %v, want %v",
							web, id, ids[id], !web)
					}
				}
			})
		}
	}
}

// collectIDsAndTexts walks a layout tree and returns the set of shape
// IDs and all text content joined by newlines.
func collectIDsAndTexts(root *gui.Layout) (map[string]bool, string) {
	ids := map[string]bool{}
	var sb strings.Builder
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if l.Shape != nil {
			if l.Shape.ID != "" {
				ids[l.Shape.ID] = true
			}
			if l.Shape.TC != nil {
				sb.WriteString(l.Shape.TC.Text)
				sb.WriteByte('\n')
			}
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(root)
	return ids, sb.String()
}
