package gui

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-gui-org/go-glyph"
	"github.com/go-gui-org/go-gui/gui/appinfo"
)

// TextMeasurer measures text dimensions. Set by the backend
// after initialization; nil in tests (placeholder fallback).
type TextMeasurer interface {
	TextWidth(text string, style TextStyle) float32
	TextHeight(text string, style TextStyle) float32
	FontHeight(style TextStyle) float32
	FontAscent(style TextStyle) float32
	// LayoutText uses wrapWidth > 0 for wrap-enabled block width and
	// wrapWidth < 0 for width-constrained no-wrap alignment/layout.
	LayoutText(text string, style TextStyle, wrapWidth float32) (glyph.Layout, error)
}

// FontLister is an optional capability on TextMeasurer backends.
// Backends that wrap a *glyph.TextSystem opt in; others need no change.
type fontLister interface {
	ListFontFamilies() []string
}

// ListSystemFonts returns font family names from the active text
// system's catalog, sorted case-insensitively. Returns nil for a nil
// window, before backend init, on WASM stub backends, or on backends
// that do not implement FontLister. Includes RegisterAppFont families
// once those paths have been added to the text system.
func ListSystemFonts(w *Window) []string {
	if w == nil {
		return nil
	}
	if fl, ok := w.textMeasurer.(fontLister); ok {
		return fl.ListFontFamilies()
	}
	return nil
}

// Window is the main application window — the root container for all UI
// state, layout, and rendering.
//
// # Lifecycle
//
// Created via [NewWindow], which accepts a [WindowCfg] with the initial
// view generator, user state, and window properties. The window is then
// handed to a backend for the event loop:
//
//	metal.Run(w)      // Metal-only (macOS)
//	gl.Run(w)         // OpenGL-only
//
// During the event loop, the backend calls the view generator each frame
// to produce a [Layout] tree, which is sized, positioned, and rendered.
// OnInit fires once after the first frame. WindowCleanup fires on close.
//
// # Goroutine model
//
// The backend runs the event loop on the main thread (OS requirement for
// most GUI frameworks). View functions and event callbacks execute on the
// calling goroutine — typically the main thread. View functions run
// without [Window.mu] held so the animation goroutine can tick during
// slow View generation. Layout and render phases hold [Window.mu].
// Use [Window.Ctx] for async operations that should abort on window close.
//
// # Key subsystems
//
//   - [Window.State] / [State] — typed per-window user data
//   - [Window.Now] — virtual-clock-aware time (supports time-travel debug)
//   - [Window.SetView] — request a full rebuild next frame
//   - [Window.SetTitle] — update the OS window title
//   - [Window.Close] — request window close (safe from any goroutine)
//   - [Window.Hide] / [Window.Show] — hide and re-show without destroying
//   - [Window.Backend] — access text measurement, clipboard, native dialogs
type Window struct {
	a11y a11y // Accessibility backend state.
	windowBackend
	windowInspector

	// File access / security-scoped bookmarks.
	fileAccess fileAccessState

	// App settings store (settings.go).
	settings settingsState

	// User state — accessed via State[T](w).
	state any

	// Lifecycle context — cancelled in WindowCleanup to abort
	// in-flight async goroutines (HTTP fetches, notifications, etc.).
	ctx context.Context

	// Multi-window: parent App and platform window ID. Atomic:
	// App.Register/Unregister publish from the main thread while
	// App() and PlatformID() may read from any goroutine.
	app atomic.Pointer[App]

	// View generator — produces the root View each frame.
	viewGenerator func(*Window) View

	// OnEvent is called for unhandled events. Nil-safe.
	OnEvent func(*Event, *Window)

	cancelCtx context.CancelFunc

	// Virtual clock — nil means live (time.Now). Non-nil means
	// Now() returns the stored instant. Set by time-travel scrub
	// so views that read w.Now() render with a past timestamp.
	virtualNow atomic.Pointer[time.Time]

	// Time-travel history. nil when disabled; hot-path checks
	// against nil to short-circuit with zero overhead. When
	// frozen is true, EventFn drops events (scrub read-only).
	history *snapshotRing

	// View state.
	viewState viewState

	// Config is the WindowCfg passed to NewWindow. Read-only after init.
	// Backends read Title, Width, Height, and other properties from this.
	Config WindowCfg

	// Layout tree — current frame.
	layout Layout

	// Command queue — flushed at frame start.
	commands []queuedCommand

	// Command registry — registered commands for shortcut
	// dispatch, menu/button integration. Guarded by cmdMu;
	// dispatch snapshots under RLock so user callbacks
	// (CanExecute/Execute) run without the lock held.
	cmdRegistry []Command
	cmdMu       sync.RWMutex

	// Scratch queue used to avoid reallocating command storage each frame.
	commandScratch []queuedCommand

	scratch scratchPools // Reusable per-frame scratch buffers.

	// Cached BoundedMap pointers for hot StateMap namespaces.
	// Bypasses StateRegistry map[string]any lookup + type assertion
	// on per-shape calls in the layout pipeline. Nil until first use;
	// lazily allocated by accessor methods. See §5 in
	// docs/specs/perf-optimizations.md.
	// hoverInsideMap holds, per shape, the arrange pass its bounds last
	// contained the pointer. A pass stamp rather than a flag so an
	// entry left by a shape that stopped being walked goes stale on its
	// own — see layoutMouseLeaveDepth.
	hoverInsideMap *BoundedMap[string, uint64]
	scrollXMap     *BoundedMap[string, float32]
	scrollYMap     *BoundedMap[string, float32]
	overflowMap    *BoundedMap[string, int]

	// idJoinCache memoizes (scope, leaf) -> joined identity, so the one
	// allocation a join costs is paid once per distinct identity rather
	// than once per widget per frame. See (*Window).joinLeaf.
	idJoinCache *BoundedMap[idJoinKey, string]

	// idScopeStack is the ancestor stack resolveFocusOwners walks with,
	// kept here so its backing array is reused frame to frame rather
	// than allocated per pipeline root. See gui/id_resolve.go.
	idScopeStack []idFrame

	// scrollSmooth eases discrete mouse-wheel scrolling toward a
	// target offset. Guarded by animMu (see gui/scroll_smooth.go).
	scrollSmooth *scrollSmoothAnimation

	// scrollAnchors holds pending one-shot scroll-anchoring requests,
	// consumed by the layout pipeline. See Window.ScrollAnchor.
	scrollAnchors []scrollAnchor

	// virtualScrolls holds pending index-addressed scroll requests for
	// lists whose height model was not registered yet, consumed by the
	// layout pipeline. See Window.ScrollToIndex.
	virtualScrolls []virtualScrollReq

	windowToast

	// Embedded concern groups.
	windowRender
	ime ime // Input Method Editor state.

	// Dialog state.
	dialogCfg DialogCfg
	// drawerSeq numbers the drawers shown, so a slide can tell its own drawer.
	drawerSeq uint64

	// nativeDialogVisible is true while a native (OS) modal dialog is
	// showing. Native dialogs block in runModal and never touch
	// dialogCfg, so this flag lets DialogIsVisible — and the quit/close
	// dedup that relies on it — see them too. Set/cleared on the command
	// goroutine around the blocking platform call (see native_dialog.go).
	nativeDialogVisible bool

	// fileBrowser is the in-window file browser shown when the platform
	// has no file picker (#831); nil while none is open. The window has
	// one dialog slot, so it has at most one browser.
	fileBrowser *fileBrowserState
	// fileBrowserFS is the file system the browser reads. Nil means the
	// real one (osFileBrowserFS); tests put a fake here.
	fileBrowserFS fileBrowserFS

	windowAnimation

	// Window dimensions (logical pixels).
	windowWidth  int
	windowHeight int

	// softKeyboardInset is the height the OS soft keyboard covers at
	// the bottom of the window, in logical pixels; 0 while it is down.
	// Written by EventFn from EventSoftKeyboard. See SoftKeyboardInset.
	softKeyboardInset float32
	// reveal holds the triggers that scroll the focused field above
	// the soft keyboard (issue #1109, gui/soft_keyboard_reveal.go).
	reveal revealState

	// windowOpacity is the whole-window fade set by SetWindowOpacity,
	// in [0, 1]. Seeded to 1 by NewWindow: the zero value would read as
	// an invisible window. Cached so WindowOpacity can answer, and so a
	// backend can replay it at window creation for a call made before
	// the native platform was attached.
	windowOpacity float32

	// headlessRender suppresses wall-clock-driven visuals so a
	// captured frame is reproducible. See gui/headless.go.
	headlessRender bool

	// Frame counter — incremented each FrameFn call, stamped
	// on events for frame-based timing (double-click detection).
	frameCount uint64

	// Render-pass counter — incremented per renderers rebuild, which
	// is a finer grain than frameCount (a render-only update rebuilds
	// without advancing the frame). A DrawCanvas cache entry stamps it
	// so a redraw can tell whether the buffers it is about to recycle
	// are still aliased by a command emitted in this same list.
	renderPass uint64

	// Window-wide half of the custom-shader built-in uniforms (time and
	// frame), advanced once per frame that draws a shader. See
	// shader_builtins.go.
	shaderBuiltinState shaderFrameState
	// shaderAnimateDrawn reports that the render pass in progress drew
	// a Shader.Animate shader; shaderAnimationOn that the window's
	// shader animation is registered. See syncShaderAnimation.
	shaderAnimateDrawn bool
	shaderAnimationOn  bool
	pixelSurfaces      surfaceSubscriptions // see syncPixelSurfaces

	// View-pass counter — incremented per full layout generation
	// (updateLocked). A text animation stamps it on its state so the
	// entries of texts that left the tree can be told apart and pruned.
	// frameCount does not serve: FrameFn advances it on frames that
	// generate no view.
	viewPass uint64

	// Cleanup guard.
	cleanupOnce sync.Once

	// Theme owned by this window. Unset until SetTheme pins one, in
	// which case the window follows the app default. Read from any
	// goroutine (Theme()), written by SetTheme — hence its own lock
	// rather than piggybacking on mu, which the frame pass holds.
	// Stored as a pointer to an immutable value: SetTheme publishes a
	// new one rather than writing through, so a hot read (themeRef, on
	// the scroll path) can take the pointer and skip copying a struct
	// that holds ~40 style structs and ~40 text styles.
	theme    *Theme
	themeSet bool
	themeMu  sync.RWMutex

	// Animated theme switch (issue #753, gui/theme_fade.go). Both are
	// frame-thread state, like the installed theme: set by
	// SetThemeTransition, read by pinTheme and installTheme. themeFade
	// is made on the first fade and reused, so a fade frame allocates
	// nothing.
	themeTransition time.Duration
	themeFade       *themeFade

	// System-appearance follow state (issue #752). Guarded by
	// appearanceMu, separate from themeMu: SetTheme clears the
	// follow flag under appearanceMu and releases it before
	// pinTheme takes themeMu, so the two locks never nest. The pair
	// is stored by pointer: Theme is ~12 KB and only a following
	// window pays for it.
	appearanceLight     *Theme
	appearanceDark      *Theme
	appearanceFollowing bool
	appearanceHook      func(Appearance)
	appearanceMu        sync.RWMutex

	// Mutexes.
	mu         sync.Mutex // guards layout/renderer state
	commandsMu sync.Mutex // guards command queue

	// platformID is the platform-native window ID (0 when
	// unregistered). Atomic for the same reason as app above.
	platformID atomic.Uint32
	closeReq   atomic.Bool

	// windowPlacement holds hidden, maximized and fullscreen.
	windowPlacement
	// destroyed latches in WindowCleanup. Hide/Show check it so a
	// Show after the backend tore the OS window down is a no-op
	// instead of a call into a dead handle (issue #779).
	destroyed atomic.Bool

	// BackingScale is the device pixel ratio set by the backend each frame
	// (e.g. 2.0 on Retina/HiDPI). Zero until the first frame is rendered.
	// Layout reads it to snap line widths ([SnapRule]), so a backend that
	// changes it also calls InvalidateLayout.
	BackingScale float32

	frozen atomic.Bool

	// refresh holds the pending rebuild requests as refreshReason bits
	// (refresh_reason.go). Atomic: InvalidateLayout and InvalidateRender
	// promise any-goroutine use while the frame loop reads and clears
	// it (see window_update.go). One word holds both the request and its
	// cause, so the frame loop takes both with one Swap.
	refresh atomic.Uint32
	// lastRefresh and lastRefreshFull record the reasons and kind of the
	// last pass that ran. Main-thread only. Read by noteRefresh to log
	// changes only, and by tests to check what caused a rebuild.
	lastRefresh     refreshReason
	lastRefreshFull bool
	// lastRefreshGen is the debug gate generation noteRefresh last logged
	// under, so a re-enabled DebugRebuilds reports the pass in front of it.
	lastRefreshGen uint64
	// idleMovesSkipped counts pointer moves that asked for no rebuild
	// because they changed nothing the arranged frame encodes
	// (window_idle_move.go, #973). idleMovesPending counts the ones since
	// the last pass, so DebugRebuilds can report them in front of it.
	// Main-thread only.
	idleMovesSkipped uint64
	idleMovesPending uint64
	// idleMove marks the event being dispatched as an idle move, so
	// EventFn asks for no rebuild. Set by skipIdleMove, cleared by
	// takeIdleMove.
	idleMove bool
	// arrangePass counts layoutArrange runs. OnMouseLeave compares
	// against it, not frameCount: a frame that runs no arrange pass (a
	// caret blink, an idle move) must not age the hover record.
	arrangePass uint64

	// caretCmd records the focused caret's RenderCmd position so a
	// blink tick can toggle its color in place instead of rebuilding
	// the whole render list (issue #404). Reset at the start of every
	// render rebuild; main-thread only.
	caretCmd caretCmdState

	// renderersDirty reports that the renderer list changed without a
	// rebuild (the caret-blink patch). FrameFn presents the frame and
	// clears it; backends treat it like a rebuild for present purposes.
	renderersDirty bool

	// pumping guards PumpFrame against re-entry: a nested platform
	// runloop can fire its frame timer again while the previous pump
	// is still inside FrameFn (a command callback that itself spins a
	// runloop, for instance). Main-thread only — no atomic needed.
	pumping bool

	// deferredCallbacks holds app callbacks raised during the frame
	// pass and run by flushDeferredCallbacks once w.mu is released.
	// Main-thread only, like the pass that fills it; the slice is
	// reused across frames. See window_deferred.go.
	deferredCallbacks []func(*Window)

	// inFramePass reports that some goroutine is inside the locked
	// region of the frame pass. Read by lockForAPI to tell a caller
	// re-entering from a frame-pass callback — which would otherwise
	// deadlock on the non-reentrant w.mu — from ordinary contention.
	// Atomic because lockForAPI may run on any goroutine.
	inFramePass atomic.Bool

	// Window focus state — backend sets false on unfocus event.
	focused bool

	// debug is warn-once state for the dev-mode diagnostics in
	// debug.go. Untouched unless Debug is on.
	debug debugState
}

// MouseLockCfg stores callbacks for mouse event handling in a
// locked state (drag operations). When mouse is locked, these
// callbacks intercept normal mouse event processing.
type MouseLockCfg struct {
	// No auto-consume: mouse lock already bypasses hit-testing and
	// normal propagation, so handled-marking is moot here. Note the
	// coordinates stay window-absolute, unlike the shape-relative
	// coords everywhere else. A lock taken while a press is dispatched
	// inside a view transform (ContainerCfg.Transform) gets them in that
	// view's own frame instead, the frame the press reached the widget
	// in, so a drag there tracks the pointer as drawn.
	//
	// When both MouseDown and mouseDown are set, MouseDown runs
	// and mouseDown is ignored. mouseDown stays for internal
	// code written before the field was exported.
	// exportaudit:keep — caller-facing config for external drag code.
	MouseDown func(EventCtx)
	mouseDown func(EventCtx)
	// MouseMove runs on each pointer move while the lock holds. Its
	// event has window coordinates, except for a lock taken inside a view
	// transform, which gets the frame of that view (see MouseDown).
	MouseMove func(EventCtx)
	// MouseUp gets the release of the button whose press took the
	// lock. While that button is down, other buttons' releases do not
	// reach it, and their presses reach no widget (#1099). A lock
	// taken with no button down gets every release.
	MouseUp func(EventCtx)

	// Cancel unwinds a drag that ended without a button release, so
	// no MouseUp will ever arrive: the platform revoked mouse capture
	// (a system modal, a lock screen, another process), or a touch
	// was cancelled or taken by a second finger (#1134). A MouseUp is
	// wrong: it *commits* a dock drop or a reorder; a cancel must not.
	//
	// It takes *Window, not EventCtx: there is no event to carry, and
	// the others read ctx.Event. Optional: MouseCancel unlocks either
	// way, so only a widget with state beyond the lock (a pending
	// drop, a pressed flag, a drag-scroll animation) needs one.
	Cancel func(*Window)

	// CursorPos is not read by the window.
	CursorPos int
}

// WindowSize returns cached window dimensions.
func (w *Window) WindowSize() (int, int) {
	return w.windowWidth, w.windowHeight
}

// windowRect returns the window as a drawClip.
func (w *Window) windowRect() drawClip {
	return drawClip{
		X: 0, Y: 0,
		Width:  float32(w.windowWidth),
		Height: float32(w.windowHeight),
	}
}

// PointerOverApp returns true if the mouse pointer is within
// the application window bounds.
func (w *Window) pointerOverApp(e *Event) bool {
	return e.MouseX >= 0 && e.MouseY >= 0 &&
		e.MouseX <= float32(w.windowWidth) &&
		e.MouseY <= float32(w.windowHeight)
}

// clearInputSelections zeros SelectBeg/SelectEnd for all
// input states.
func (w *Window) clearInputSelections() {
	imap := StateMapRead[string, inputState](w, nsInput)
	if imap == nil {
		return
	}
	imap.Range(func(key string, v inputState) bool {
		v.selectBeg = 0
		v.selectEnd = 0
		imap.Set(key, v)
		return true
	})
}

// inputCursorOn returns the input cursor blink state.
func (w *Window) inputCursorOn() bool {
	// A headless capture has no blink goroutine driving the atomic, so
	// the caret is already off in practice; the gate makes that a
	// guarantee instead of an accident of timing.
	if w.headlessRender {
		return false
	}
	return w.viewState.inputCursorOn.Load()
}

// MouseIsLocked returns true if the mouse is locked (drag).
func (w *Window) mouseIsLocked() bool {
	ml := &w.viewState.mouseLock
	return ml.MouseDown != nil || ml.mouseDown != nil ||
		ml.MouseMove != nil || ml.MouseUp != nil
}

// lockedMouseDown returns the active mouse-down lock callback:
// the exported MouseDown when set, else the internal mouseDown.
// Nil when the lock carries no mouse-down callback.
func (cfg MouseLockCfg) lockedMouseDown() func(EventCtx) {
	if cfg.MouseDown != nil {
		return cfg.MouseDown
	}
	return cfg.mouseDown
}

// MouseLock locks the mouse so all mouse events go to the
// handlers in MouseLockCfg.
func (w *Window) MouseLock(cfg MouseLockCfg) {
	w.viewState.mouseLock = cfg
	// The lock belongs to the press that took it (#1099): the press
	// being dispatched, so a right press that starts a drag with left
	// down owns it. A lock taken later, past a drag threshold, takes
	// the lowest held button: left wins, as in heldMouseButton. With
	// no button held it has no owner. A lock replaced from a locked
	// callback keeps its owner, as it keeps its frame below. A replayed
	// press (a drag-scroll tap) owns its lock even though its button is
	// already up: that owner is stale, so its release still gets in.
	if !w.viewState.lockCallback || w.viewState.mouseLockOwner == 0 {
		owner := w.viewState.pressDispatching
		if owner == 0 {
			owner = mouseButtonBit(w.heldMouseButton())
		}
		w.viewState.mouseLockOwner = owner
	}
	// A lock taken while a press is dispatched inside view transforms
	// gets its events in the frame the press was in: the inverse maps
	// the walk applied, outer one first.
	vs := &w.viewState
	if vs.lockCallback {
		// A lock replaced from a locked callback: that callback got its
		// event in the drag's frame, so the new lock keeps it.
		return
	}
	vs.mouseLockXfOn = len(vs.xfPress) > 0
	if vs.mouseLockXfOn {
		inv := xfIdentity
		for i := range vs.xfPress {
			inv = vs.xfPress[i].mul(&inv)
		}
		vs.mouseLockXf = inv
		// No point has mapped yet (see lockMouseMap).
		vs.mouseLockLastX, vs.mouseLockLastY = xfNowhere, xfNowhere
	}
}

// MouseUnlock returns mouse handling events to normal behavior.
func (w *Window) MouseUnlock() {
	w.viewState.mouseLock = MouseLockCfg{}
	w.viewState.mouseLockXfOn = false
	w.viewState.mouseLockOwner = 0
}

// MouseCancel aborts an in-flight drag: it unlocks the mouse and
// runs the lock's Cancel hook, if any. Backends call it when the
// platform takes mouse capture away without delivering a button
// release, which would otherwise leave the lock in place forever —
// every later move keeps driving the drag with no button held.
//
// No-op when the mouse is not locked. The lock is cleared before
// Cancel runs, so a hook that calls MouseUnlock itself (the
// escape-key cancel paths do) stays correct.
func (w *Window) MouseCancel() {
	// Capture loss means no mouse-up will ever arrive, so the held
	// button must be cleared here or the next hover pass would keep
	// reporting a button nobody is holding.
	w.clearHeldMouseButtons()
	w.cancelMouseLock()
}

// SetTextMeasurer sets the text measurement backend.
func (w *Window) SetTextMeasurer(tm TextMeasurer) {
	if tm != w.textMeasurer {
		// The optical-offset memo holds measurements from the old
		// measurer — or fallback guesses taken while there was none —
		// and nothing else would ever replace them.
		if m := StateMapRead[opticalKey, float32](w, nsOpticalOffset); m != nil {
			m.Clear()
		}
	}
	w.textMeasurer = tm
	w.applyTextHinting()
}

// TextMeasurer returns the window's text measurement backend, or nil
// if none has been set (e.g. headless tests without a backend).
func (w *Window) TextMeasurer() TextMeasurer {
	return w.textMeasurer
}

// FrameCount returns the monotonic frame counter for this window.
// Incremented once per FrameFn call. Useful for widgets that need
// to detect whether a callback is being invoked multiple times
// within the same render cycle. Must be called from the main thread;
// not safe for concurrent use.
func (w *Window) FrameCount() uint64 {
	return w.frameCount
}

// SetWakeMainFn sets the function called to wake the main event
// loop from WaitEventTimeout. The backend sets this at init time.
func (w *Window) SetWakeMainFn(fn func()) {
	w.wakeMainFn.Store(&fn)
}

// TextWidth measures the rendered width of text for the supplied style.
// When no backend measurer is available, it uses the same approximation
// as text layout generation.
func (w *Window) TextWidth(text string, style TextStyle) float32 {
	if style.Size == 0 {
		style.Size = sizeTextMedium
	}
	if w == nil || w.textMeasurer == nil {
		return float32(utf8RuneCount(text)) * style.Size * 0.6
	}
	return w.textMeasurer.TextWidth(text, style)
}

// allocShape returns a pooled *Shape initialized to src. The
// pointer is valid until the next frame's view-phase pool reset.
// Falls back to a heap allocation when w has no pool (tests).
func (w *Window) allocShape(src Shape) *Shape {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewShapes.alloc(src)
}

// allocEventHandlers returns a pooled *eventHandlers initialized
// to src. Pointer valid until the next view-phase pool reset.
func (w *Window) allocEventHandlers(src eventHandlers) *eventHandlers {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewEvents.alloc(src)
}

// allocEffects returns a pooled *shapeEffects initialized to src.
// Pointer valid until the next view-phase pool reset.
func (w *Window) allocEffects(src shapeEffects) *shapeEffects {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewEffects.alloc(src)
}

// allocTransform returns a pooled copy of src, like allocEffects.
func (w *Window) allocTransform(src shapeTransform) *shapeTransform {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewXforms.alloc(src)
}

// allocAccessInfo returns a pooled copy of src, like allocEffects. The
// shape that points at it comes from the same view-phase arena, so both
// stay valid for the same frame.
func (w *Window) allocAccessInfo(src accessInfo) *accessInfo {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewA11Y.alloc(src)
}

// allocTextConfig returns a pooled copy of src, like allocAccessInfo. A
// text shape's config is rebuilt every frame and carries no cache past
// it, so it lives in the view-phase arena with the shape rather than on
// the view, which is a heap object paid once per Text.
func (w *Window) allocTextConfig(src ShapeTextConfig) *ShapeTextConfig {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewTextCfgs.alloc(src)
}

// allocTextStyle returns a pooled copy of src for a text shape built
// during generation that has no view to hold its style, such as a
// group-box title.
func (w *Window) allocTextStyle(src TextStyle) *TextStyle {
	if w == nil {
		cp := src
		return &cp
	}
	return w.scratch.viewTextSty.alloc(src)
}

// SetTitleFn sets the function used to update the OS window title.
// Called by the backend at init.
func (w *Window) SetTitleFn(fn func(string)) {
	w.setTitleFn = fn
}

// maxTitleBytes caps SetTitle input to bound per-call allocation
// cost (the backend copies to a C string). Real window titles are
// rarely over ~100 bytes; 4 KiB is generous and forgiving.
const maxTitleBytes = 4096

// SetTitle updates the OS window title and Config.Title. No-op if
// the backend has not wired a title function (e.g. headless tests).
// Input is truncated to maxTitleBytes and stripped of embedded NUL
// bytes (which would silently cut the title in C.CString). Must be
// called from the main thread; window title updates are not
// thread-safe on macOS.
func (w *Window) SetTitle(title string) {
	title = sanitizeTitle(title)
	w.Config.Title = title
	if w.setTitleFn != nil {
		w.setTitleFn(title)
	}
}

// sanitizeTitle truncates overlong titles and strips NUL bytes.
func sanitizeTitle(title string) string {
	if len(title) > maxTitleBytes {
		// Truncate on a valid UTF-8 boundary to avoid producing
		// invalid sequences.
		cut := maxTitleBytes
		for cut > 0 && (title[cut]&0xC0) == 0x80 {
			cut--
		}
		title = title[:cut]
	}
	if strings.IndexByte(title, 0) < 0 {
		return title
	}
	// Rare path: strip NUL bytes.
	b := make([]byte, 0, len(title))
	for i := 0; i < len(title); i++ {
		if title[i] != 0 {
			b = append(b, title[i])
		}
	}
	return string(b)
}

// Renderers returns the current render command slice.
func (w *Window) Renderers() []RenderCmd {
	return w.renderers
}

// Timings returns the most recent frame's pipeline timings.
func (w *Window) Timings() FrameTimings { return w.frameTimings }

// MouseCursorState returns the current mouse cursor shape.
func (w *Window) MouseCursorState() MouseCursor {
	return w.viewState.mouseCursor
}

// AppInfo returns the app manifest given in WindowCfg.AppInfo. It is
// the zero Info when the window was created without one.
func (w *Window) AppInfo() appinfo.Info {
	return w.Config.AppInfo
}

// App returns the parent App, or nil for single-window mode.
// Safe to call from any goroutine.
func (w *Window) App() *App {
	if w == nil {
		return nil
	}
	return w.app.Load()
}

// PlatformID returns the platform-native window ID (0 if not yet registered).
// Safe to call from any goroutine.
func (w *Window) PlatformID() uint32 {
	if w == nil {
		return 0
	}
	return w.platformID.Load()
}

// Now returns the window's current time. When live, this is
// time.Now(); after TestStep it is the test's manual clock. When time-travel scrub has pinned a virtual
// instant, Now returns that instant so views relying on
// clock-driven rendering (elapsed counters, "N seconds ago"
// labels) match the scrubbed snapshot. Views that need the
// scrubbed clock should call w.Now() instead of time.Now().
// Safe to call from any goroutine.
func (w *Window) Now() time.Time {
	if w == nil {
		return time.Now()
	}
	if t := w.virtualNow.Load(); t != nil {
		return *t
	}
	return w.clockNow()
}

// setVirtualNow pins the window's virtual clock to t. Passing
// nil clears the pin and restores live time.Now(). Intended
// for time-travel scrub internals; not part of the public API.
// Safe to call from any goroutine.
func (w *Window) setVirtualNow(t *time.Time) {
	w.virtualNow.Store(t)
}

// CloseRequested returns true if Close() was called.
func (w *Window) CloseRequested() bool { return w.closeReq.Load() }
