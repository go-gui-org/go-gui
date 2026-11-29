package gui

import "testing"

// goldenScrollCullCases records a scroll column of clipped cards, most
// of them under the 100 px viewport (#1389). The offscreen cards record
// no commands, not an empty Clip pair each. Two cards far under the
// viewport paint into it and must still record: one casts a shadow up
// into view, one is translated into view. Run by its own test because
// golden_cases_test.go is past the file-size limit.
func goldenScrollCullCases() []goldenCase {
	return []goldenCase{{
		name: "scroll_cull",
		build: func(_ *Window) View {
			content := make([]View, 20)
			for i := range content {
				cfg := ContainerCfg{
					Sizing:     FillFixed,
					Height:     30,
					Clip:       true,
					SizeBorder: NoBorder,
					Color:      RGB(40, 60, uint8(80+i*8)),
				}
				switch i {
				case 12: // y=360, the shadow reaches y=60
					cfg.Shadow = &BoxShadow{
						Color: RGB(200, 40, 40), OffsetY: -300, BlurRadius: 4,
					}
				case 15: // y=450, drawn at y=30
					cfg.Transform = Translate(40, -420)
				}
				content[i] = Row(cfg)
			}
			return Column(ContainerCfg{
				ID:         "scroll",
				Sizing:     FillFixed,
				Height:     100,
				Scrollable: true,
				Padding:    PaddingNone,
				Spacing:    SpacingPx(0),
				SizeBorder: NoBorder,
				Content:    content,
			})
		},
	}}
}

func TestGoldenScrollCull(t *testing.T) {
	for _, c := range goldenScrollCullCases() {
		t.Run(c.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{
				State:  new(int),
				Width:  goldenWidth,
				Height: goldenHeight,
			})
			w.SetView(wrapGoldenRoot(c.build))
			w.TestGolden(t, GoldenCfg{Dir: "testdata", Name: c.name})
		})
	}
}
