package gui

// cloneBoxShadow returns a copy of s, or nil when s is nil. ThemeMaker
// isolates every built theme this way: the package-level shadow and
// focus-ring values are shared presets, and a caller that mutates
// its cfg after the build — or one theme's style through a shared
// pointer — must not move every other theme.
func cloneBoxShadow(s *BoxShadow) *BoxShadow {
	if s == nil {
		return nil
	}
	dup := *s
	return &dup
}

// isolateThemeShadows rebinds cfg's elevation pointers to isolated
// copies. The styles ThemeMaker builds below and the stored theme.Cfg
// then share one copy per theme that nothing else can write through.
func isolateThemeShadows(cfg *ThemeCfg) {
	cfg.ShadowPopover = cloneBoxShadow(cfg.ShadowPopover)
	cfg.ShadowDialog = cloneBoxShadow(cfg.ShadowDialog)
	cfg.FocusRing = cloneBoxShadow(cfg.FocusRing)
}
