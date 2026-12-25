package gui

// NativeDialogs provides native file and message dialogs.
// Blocking — call from command queue.
type nativeDialogs interface {
	ShowOpenDialog(title, startDir string, extensions []string, allowMultiple bool) PlatformDialogResult
	ShowSaveDialog(title, startDir, defaultName, defaultExt string, extensions []string, confirmOverwrite bool) PlatformDialogResult
	ShowFolderDialog(title, startDir string) PlatformDialogResult
	ShowMessageDialog(title, body string, level NativeAlertLevel) NativeAlertResult
	ShowConfirmDialog(title, body string, level NativeAlertLevel) NativeAlertResult
	ShowSaveDiscardDialog(title, body string, level NativeAlertLevel) NativeAlertResult
}

// NativeNotifier sends OS-level notifications.
type nativeNotifier interface {
	SendNotification(title, body string) NativeNotificationResult
}

// NativePrinter shows the native print dialog.
// Blocking — call from command queue.
type nativePrinter interface {
	ShowPrintDialog(cfg NativePrintParams) PrintRunResult
}

// NativeBookmarks manages security-scoped file bookmarks.
type nativeBookmarks interface {
	BookmarkLoadAll(appID string) []BookmarkEntry
	BookmarkPersist(appID, path string, data []byte)
	BookmarkStopAccess(data []byte)
}

// NativeAccessibility bridges the OS accessibility tree.
type nativeAccessibility interface {
	A11yInit(actionCallback func(action, index int))
	A11ySync(nodes []A11yNode, count, focusedIdx int)
	A11yDestroy()
	A11yAnnounce(text string)
}

// NativeIME controls the input method editor lifecycle.
type nativeIME interface {
	IMEStart()
	IMEStop()
	IMESetRect(x, y, w, h int32)
}

// NativeSoftKeyboard shows and hides the OS soft (on-screen) keyboard
// (issue #770). The framework calls ShowSoftKeyboard right after
// IMEStart when an editable text field takes focus, and
// HideSoftKeyboard right before IMEStop when it loses focus. kind picks
// the layout; secure is true for a password field, so the platform can
// turn off suggestions and learning. KeyboardNone means keep the
// keyboard down with the input method still live. No-op on platforms
// without a soft keyboard (desktop).
type nativeSoftKeyboard interface {
	ShowSoftKeyboard(kind KeyboardKind, secure bool)
	HideSoftKeyboard()
}

// NativeSpellChecker provides OS-level spell checking.
type nativeSpellChecker interface {
	SpellCheck(text string) []SpellRange
	SpellSuggest(text string, startByte, lenBytes int) []string
	SpellLearn(word string)
}

// NativeMenubar manages the native OS menubar.
type nativeMenubar interface {
	SetNativeMenubar(cfg NativeMenubarCfg, actionCb func(string))
	ClearNativeMenubar()
}

// nativeTitlebar is the optional hook a desktop backend adds to report
// the title bar strip of a DecorationHiddenTitlebar window. Window
// finds it by type assertion, like nativeWindowVisibility's
// CanHideWindow. A backend without it reports no strip.
//
// gui asks only for a non-fullscreen DecorationHiddenTitlebar window:
// the gates in Window.TitlebarArea run first, so an implementation may
// assume both. A backend that re-checks them anyway (metal does, to
// keep its helper safe to call alone) is free to.
type nativeTitlebar interface {
	TitlebarArea() TitlebarArea
}

// NativeSystemTray manages system tray icons and menus.
type nativeSystemTray interface {
	CreateSystemTray(cfg SystemTrayCfg, actionCb func(string)) (int, error)
	UpdateSystemTray(id int, cfg SystemTrayCfg)
	RemoveSystemTray(id int)
}

// NativeWindowVisibility shows and hides the OS window without
// destroying it. Hide keeps the window registered and framing; Show
// unhides and raises it (issue #779). No-op where there is no window
// manager to ask (web, iOS, Android), and not yet done on Wayland.
// Such a platform also has a
// method CanHideWindow() bool that returns false. Window.Hide then
// leaves the window marked visible, so IsVisible and
// EventVisibilityChanged do not report a hide that did not happen
// (issue #1170).
type nativeWindowVisibility interface {
	ShowWindow()
	HideWindow()
}

// NativeWindowState changes how the OS window sits on screen (issues
// #1171, #1220). A method must not deliver events before it returns:
// gui calls them from event handlers, so a backend whose OS answers a
// resize inline posts the request and applies it from its message pump
// (docs/specs/window-state.md). Sizes are logical content pixels.
// Positions are OS desktop units for the content area's top-left
// corner. No-op where there is no window manager to ask. A backend
// reports the result through DispatchWindowState.
type nativeWindowState interface {
	MinimizeWindow()
	MaximizeWindow()
	RestoreWindow()
	SetWindowFullscreen(fullscreen bool)
	ResizeWindow(width, height int)
	MoveWindow(x, y int)
	// WindowPosition returns the content area's position; ok is false
	// where the OS does not say.
	WindowPosition() (x, y int, ok bool)
}

// nativeScreen reports the monitor around the window and the window's frame
// (issue #1417, docs/specs/screen-information.md). Each asks the OS on each
// call. Where the OS does not say, ok is false, or the list is nil.
type nativeScreen interface {
	// WindowScreen returns the monitor the window is mostly on.
	WindowScreen() (Screen, bool)
	// WindowFrameInsets returns the frame around the content area.
	WindowFrameInsets() (Insets, bool)
	// WindowScreens lists all monitors.
	WindowScreens() []Screen
}

// NativeSound plays OS-level alert sounds.
type nativeSound interface {
	// Beep plays the user's configured system alert sound, honoring
	// their system-wide alert volume and mute settings. No-op on
	// platforms without such a sound. Non-blocking.
	Beep()
	// BeepAvailable reports whether Beep produces an audible sound on
	// this platform, so callers can fall back to a visual cue.
	BeepAvailable() bool
}

// NativeKeepAwake keeps the display on, and the computer out of sleep
// (issue #1172). gui counts the requests and calls SetKeepAwake only
// when the state of the whole app changes: on when some window with a
// request is on screen, off when none is. app and reason are set only
// when on is true; gui makes them non-empty, valid UTF-8 without NUL,
// and at most 128 characters long.
//
// The OS request belongs to the process, so a backend keeps it at
// package level: gui may end it through another window's platform than
// the one that began it, also from WindowCleanup. Called on the UI
// thread. A returned error is reported once under DebugWindowDegraded;
// after a failed on, gui asks again at the next change.
//
// The web backend is the exception: the browser answers later, through
// a promise, so a refusal (a power saver, a missing permission) goes to
// the browser console instead, and gui takes the request as held. It is
// asked for again after the next off, such as when the page is hidden
// and shown. A lock the browser drops while the page stays visible, the
// web backend asks for again itself.
type nativeKeepAwake interface {
	SetKeepAwake(on bool, app, reason string) error
}

// NativeAppearance reports the OS light/dark setting (issue #752).
// Noop where the OS has no setting; nil in tests reads as no setting.
type nativeAppearance interface {
	// SystemAppearance queries the current OS appearance. The second
	// result is false when the OS reports no setting, in which case
	// the app keeps its own theme.
	SystemAppearance() (Appearance, bool)
	// SetSystemAppearanceCallback registers cb for OS appearance
	// changes. The backend invokes cb on a watcher thread; the gui
	// side marshals to the frame thread with QueueCommand. A nil cb
	// unregisters and lets the backend stop its watcher.
	SetSystemAppearanceCallback(cb func(Appearance))
}

// NativePlatform composes all native OS sub-interfaces.
// Set by the backend; nil in tests (operations no-op / return error).
// exportaudit:keep — collides with the window's nativePlatform state field
type NativePlatform interface {
	nativeDialogs
	nativeNotifier
	nativePrinter
	nativeBookmarks
	nativeAccessibility
	nativeIME
	nativeSoftKeyboard
	nativeSpellChecker
	nativeMenubar
	nativeSystemTray
	nativeWindowVisibility
	nativeWindowState
	nativeScreen
	nativeSound
	nativeAppearance
	nativeKeepAwake
	OpenURI(uri string) error
	TitlebarDark(dark bool)
	SetWindowVibrancy(material VibrancyMaterial)
	SetWindowOpacity(opacity float32)
	StartWindowDrag()
	StartWindowResize(edge WindowEdge)
}

// SpellRange represents a misspelled byte range in text.
type SpellRange struct {
	StartByte int
	LenBytes  int
}

// PlatformDialogResult is the raw result from native file dialogs.
type PlatformDialogResult struct {
	ErrorCode    string
	ErrorMessage string
	Paths        []PlatformPath
	Status       NativeDialogStatus
}

// PlatformPath pairs a path with optional bookmark data.
type PlatformPath struct {
	Path         string
	BookmarkData []byte
}

// BookmarkEntry is a persisted bookmark loaded at startup.
type BookmarkEntry struct {
	Path string
	Data []byte
}

// NativePrintParams contains bridge-level print dialog parameters.
type NativePrintParams struct {
	Title        string
	JobName      string
	PDFPath      string
	PageRanges   string
	Orientation  int
	Copies       int
	DuplexMode   int
	ColorMode    int
	ScaleMode    int
	PaperWidth   float32
	PaperHeight  float32
	MarginTop    float32
	MarginRight  float32
	MarginBottom float32
	MarginLeft   float32
}

// SetNativePlatform sets the native platform backend.
func (w *Window) SetNativePlatform(np NativePlatform) {
	w.nativePlatform = np
	// Replay the appearance subscription: FollowSystemAppearance and
	// OnSystemAppearance are reachable before a backend attaches (in
	// OnInit, or before backend.Run), where refreshAppearanceSubscription
	// found no platform. A following window also applies the now-known
	// OS setting at once, like windowOpacity replays below 1.
	w.refreshAppearanceSubscription()
	w.appearanceMu.RLock()
	following := w.appearanceFollowing
	w.appearanceMu.RUnlock()
	applied := false
	if following {
		if a, ok := w.SystemAppearance(); ok {
			w.applySystemAppearance(a)
			applied = true
		}
	}
	// Replay a TitlebarDark made before the backend attached, like
	// windowOpacity. A following window that just applied the OS
	// setting got its titlebar from that instead.
	if !applied && w.titlebarDarkSet && np != nil {
		np.TitlebarDark(w.titlebarDark)
	}
	w.replayPlacement()
	w.reconcileHidden()
	// Ask for a keep-awake request made before the backend attached.
	w.reconcileKeepAwake()
	// A system menu outlives the windows. It missed a SetLocale made while
	// none was open, as in an app that only has its tray icon left.
	w.tellLocaleChanged()
}

// NativePlatformBackend returns the native platform backend (nil in tests).
func (w *Window) NativePlatformBackend() NativePlatform {
	return w.nativePlatform
}
