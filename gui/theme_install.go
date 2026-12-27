package gui

import (
	"slices"
	"sync"
)

// Window-scoped theme installation.
//
// A window owns its theme; the frame pass installs that theme into the
// package-level style state (guiTheme + the default*Style mirrors) before
// the view function runs. Widget factories resolve their defaults at
// construction time, and construction happens inside the frame pass of the
// window being generated, so a factory-time read always sees the right
// window's theme.
//
// The invariant this rests on: every window's frame pass runs on the one
// main OS thread. Both desktop backends lock the thread in package init
// and drive all windows from a single sequential loop, so two windows can
// never generate layouts concurrently.

// liveWindows tracks every open window, so an app-wide change (SetTheme,
// SetLocale) can request a repaint. Registration happens in NewWindow;
// removal in WindowCleanup.
var (
	liveWindowsMu sync.Mutex
	liveWindows   []*Window
)

// registerWindow adds w to the live-window set.
func registerWindow(w *Window) {
	liveWindowsMu.Lock()
	liveWindows = append(liveWindows, w)
	liveWindowsMu.Unlock()
}

// unregisterWindow drops w from the live-window set.
func unregisterWindow(w *Window) {
	liveWindowsMu.Lock()
	for i := range liveWindows {
		if liveWindows[i] == w {
			copy(liveWindows[i:], liveWindows[i+1:])
			liveWindows[len(liveWindows)-1] = nil
			liveWindows = liveWindows[:len(liveWindows)-1]
			break
		}
	}
	liveWindowsMu.Unlock()
}

// snapshotLiveWindows returns the open windows. Callers request repaints
// from the copy, so no window code runs under liveWindowsMu.
func snapshotLiveWindows() []*Window {
	liveWindowsMu.Lock()
	defer liveWindowsMu.Unlock()
	return slices.Clone(liveWindows)
}

// invalidateAllWindows requests a rebuild of every open window. Safe from
// any goroutine, as InvalidateLayout is.
func invalidateAllWindows() {
	for _, w := range snapshotLiveWindows() {
		w.InvalidateLayout()
	}
}

// appUpdateWindows requests a rebuild on every window that follows the
// app-default theme. Called after the default changes. The refresh flag
// is frame-thread state, so the request goes through the command queue
// rather than being written from the caller's goroutine.
func appUpdateWindows() {
	for _, w := range snapshotLiveWindows() {
		if w.themePinned() {
			continue
		}
		w.QueueCommand(func(win *Window) { win.markLayoutRefresh(refreshTheme) })
	}
}

// themePinned reports whether the window set its own theme.
func (w *Window) themePinned() bool {
	w.themeMu.RLock()
	defer w.themeMu.RUnlock()
	return w.themeSet
}

// Theme returns the window's active theme: the one set with SetTheme, or
// the app default when the window has not pinned one.
func (w *Window) Theme() Theme {
	return *w.themeRef()
}

// themeRef is Theme without the copy. Theme is a large value (~40 style
// structs plus ~40 text styles), so the per-event reads on the scroll
// path must not copy it. The pointed-to value is published once and
// never written through, so the pointer stays valid after the lock is
// dropped. Callers must not mutate it.
func (w *Window) themeRef() *Theme {
	if w == nil {
		return currentDefaultThemeRef()
	}
	w.themeMu.RLock()
	pinned, t := w.themeSet, w.theme
	w.themeMu.RUnlock()
	if pinned && t != nil {
		return t
	}
	return currentDefaultThemeRef()
}

// SetTheme pins t as this window's theme and requests a rebuild. Other
// windows keep theirs. The install happens at the start of the next
// frame, which the requested rebuild guarantees.
//
// An explicit SetTheme ends system-appearance following until
// FollowSystemAppearance is called again (issue #752).
func (w *Window) SetTheme(t Theme) {
	w.appearanceMu.Lock()
	w.appearanceFollowing = false
	w.appearanceMu.Unlock()
	// Drop the watcher unless a hook still wants events: without
	// this an un-followed window keeps its OS subscription (and the
	// backend's watcher) alive for no-op callbacks.
	w.refreshAppearanceSubscription()
	w.pinTheme(t)
}

// pinTheme publishes t as this window's theme without touching the
// appearance-follow flag. Shared by SetTheme (which clears it first)
// and applySystemAppearance (which must keep it).
func (w *Window) pinTheme(t Theme) {
	// Publish a fresh value rather than writing through the pointer:
	// a reader may still hold the previous one.
	pinned := t
	prev := w.themeRef()
	w.themeMu.Lock()
	w.theme = &pinned
	w.themeSet = true
	w.themeMu.Unlock()
	// Installed eagerly for the same reason package SetTheme does it:
	// the common caller is an event handler on the frame thread, and
	// code running after it in that frame should already see t.
	//
	// Frame-thread only, like every other writer of the installed
	// theme. See the applyTheme doc comment for what an off-thread
	// call races with.
	//
	// With a transition set, the fade installs its first blended
	// frame instead (issue #753).
	if !w.startThemeFade(prev, &pinned) {
		applyTheme(&pinned)
	}
	w.InvalidateLayout()
}

// needsInstall reports whether t must be (re-)installed: its id is
// unset (built outside ThemeMaker, so it can never match the fast
// path) or it is not the theme currently installed.
//
// Takes a pointer because the answer is one word of t and Theme is
// ~12 KB: the steady-state frame does nothing but ask this question,
// so copying the theme to ask it is the whole cost of the no-op path.
func needsInstall(t *Theme) bool {
	return t.id == 0 || t.id != installedThemeID.Load()
}

// installTheme makes this window's theme the active one for the frame.
// Frame-thread only; a no-op when the same theme is already installed,
// which is the steady state for a single-window app.
//
// Reads the theme by reference: the steady state answers "already
// installed" from one atomic word, and copying ~12 KB per window per
// frame to reach that word made the no-op path cost 705 ns instead of
// the 9 ns the comparison actually takes.
func (w *Window) installTheme() {
	if w.installFadeTheme() {
		return
	}
	t := w.themeRef()
	if !needsInstall(t) {
		return
	}
	applyTheme(t)
}

// pushTheme installs t and returns the theme it displaced, for a later
// popTheme. Frame-thread only; used to scope a theme to a subtree.
func pushTheme(t *Theme) Theme {
	prev := CurrentTheme()
	if needsInstall(t) {
		applyTheme(t)
	}
	return prev
}

// popTheme restores the theme a matching pushTheme displaced.
func popTheme(prev Theme) {
	if !needsInstall(&prev) {
		return
	}
	applyTheme(&prev)
}

// CurrentTheme returns the active theme, for reading. The result is a
// copy, but a shadow, a text gradient or font features are shared with
// the installed theme: do not write through them. Change a theme with
// Theme.WithChanges.
func CurrentTheme() Theme {
	guiThemeMu.RLock()
	defer guiThemeMu.RUnlock()
	return guiTheme
}

// CurrentDataGridStyle returns the data grid style of the active theme.
// It is for reading. The result is a shallow copy: a size or a color
// written to it stays in the copy, but a gradient, a transform or font
// features of its text styles are shared with the installed theme, so do
// not write through them. Change a theme with Theme.WithChanges.
//
// The grid lives in its own package, and Theme keeps its widget styles
// private, so it reads its style here.
func CurrentDataGridStyle() DataGridStyle {
	guiThemeMu.RLock()
	defer guiThemeMu.RUnlock()
	return defaultDataGridStyle
}

// SetTheme sets the app-default theme: the theme every window follows
// until it pins its own with (*Window).SetTheme. Windows that never pin
// one pick this up on their next frame, so calling SetTheme from main or
// from an event handler rethemes the app as it always has.
func SetTheme(t Theme) {
	published := t
	defaultThemeMu.Lock()
	defaultTheme = &published
	defaultThemeMu.Unlock()
	// Install eagerly as well, so callers outside a frame pass — main
	// before Run, tests building views directly — see the change at
	// once. Each window's frame start re-installs its own theme, so
	// this cannot outlive the next frame of a window that pinned one.
	//
	// Frame-thread only: main before Run, or an event handler. See
	// applyTheme. From another goroutine, queue it instead —
	// w.QueueCommand(func(*Window) { gui.SetTheme(t) }).
	applyTheme(&published)
	appUpdateWindows()
}

// currentDefaultTheme returns the app-default theme.
func currentDefaultTheme() Theme {
	return *currentDefaultThemeRef()
}

// currentDefaultThemeRef is currentDefaultTheme without the copy. The
// value it points at is never written through, so the pointer stays
// valid after the lock is dropped. Callers must not mutate it.
func currentDefaultThemeRef() *Theme {
	defaultThemeMu.RLock()
	t := defaultTheme
	defaultThemeMu.RUnlock()
	if t == nil {
		// Before init's SetTheme-equivalent runs (a test constructing
		// a Window in an init of its own). A copy, for the same reason
		// init publishes one: the caller must not end up holding a
		// pointer into the exported ThemeDark var.
		fallback := ThemeDark
		return &fallback
	}
	return t
}

// applyTheme installs t as the active theme: guiTheme plus every
// default*Style mirror that widget factories read.
//
// Called at frame start ((*Window).installTheme), around a scoped
// subtree (Themed's push/pop), at package init, and eagerly from
// SetTheme so callers outside a frame pass see the change at once.
//
// Frame-thread only. The write side takes guiThemeMu, but the ~166
// factory-time reads of guiTheme and the default*Style mirrors take
// no lock at all — they rely on the single-frame-thread invariant at
// the top of this file. So a SetTheme from a timer or a network
// goroutine races every widget the current frame is building. Both
// exported entry points say so; nothing enforces it.
//
// Takes a pointer: Theme is ~12 KB and this is on the frame path.
// The value is read, never retained.
func applyTheme(t *Theme) {
	guiThemeMu.Lock()
	defer guiThemeMu.Unlock()
	guiTheme = *t
	defaultTextStyle = t.TextStyleDef
	defaultButtonStyle = t.buttonStyle
	defaultContainerStyle = t.containerStyle
	defaultInputStyle = t.inputStyle
	defaultScrollbarStyle = t.ScrollbarStyle
	defaultRadioStyle = t.radioStyle
	defaultSwitchStyle = t.switchStyle
	defaultToggleStyle = t.toggleStyle
	defaultSelectStyle = t.selectStyle
	defaultListboxStyle = t.listboxStyle
	defaultTreeStyle = t.treeStyle
	defaultDialogStyle = t.dialogStyle
	defaultToastStyle = t.toastStyle
	defaultTooltipStyle = t.tooltipStyle
	defaultBadgeStyle = t.badgeStyle
	defaultExpandPanelStyle = t.expandPanelStyle
	defaultProgressBarStyle = t.progressBarStyle
	defaultSliderStyle = t.sliderStyle
	defaultTabControlStyle = t.tabControlStyle
	defaultSegmentedControlStyle = t.segmentedStyle
	defaultBreadcrumbStyle = t.breadcrumbStyle
	defaultSplitterStyle = t.splitterStyle
	defaultTableStyle = t.tableStyle
	defaultComboboxStyle = t.comboboxStyle
	defaultCommandPaletteStyle = t.commandPaletteStyle
	defaultMenubarStyle = t.menubarStyle
	defaultDatePickerStyle = t.datePickerStyle
	defaultColorPickerStyle = t.colorPickerStyle
	defaultDataGridStyle = t.dataGridStyle
	defaultSkeletonStyle = t.skeletonStyle
	defaultSeparatorStyle = t.separatorStyle
	defaultInspectorStyle = t.inspectorStyle
	// Publish the id last, under the same lock as the mirrors: the
	// Store synchronizes with the Load in needsInstall, so a frame
	// that sees the new id also sees the new mirrors. Storing
	// before the lock let two concurrent applyTheme calls publish
	// id and mirrors in opposite orders, mixing one theme's id
	// with the other's mirrors for a frame.
	installedThemeID.Store(t.id)
}
