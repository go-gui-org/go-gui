package gui

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// windowRender holds render-walk state reset each frame.
type windowRender struct {
	// Renderers — flat draw command list, reused via [:0].
	renderers []RenderCmd
	// Clip radius propagated during render walk.
	clipRadius float32
	// Stencil depth for nested ClipContents.
	stencilDepth uint8
	// Nesting guard for filter brackets.
	inFilter bool
	// renderOnlyPass is set while a render-only frame rebuilds the
	// renderers from the last layout. renderLayoutDepth then re-runs
	// the AmendLayout hooks that asked for it (amendOnRender).
	renderOnlyPass bool
	// Render guard — invalid kinds recorded once per kind
	// (bitmask over RenderKind). Diagnostic only; nothing is
	// logged on the render path.
	renderGuardWarned uint32
	// OnDraw panic warning, emitted once. A panicking canvas would
	// otherwise log on every frame.
	drawPanicWarned bool
	// VersionFn panic warning, emitted once. Its own flag, so a
	// panicking VersionFn cannot silence a later OnDraw panic.
	versionFnPanicWarned bool
	// TransformFn panic warning, emitted once.
	transformFnPanicWarned bool
	// xfStack holds the transform brackets open in the render walk,
	// innermost last. emitClipCmd maps each scissor out through the top
	// one. Reused across frames; every Begin pops itself in a defer.
	xfStack []xfFrame
}

// windowAnimation holds animation lifecycle state.
type windowAnimation struct {
	animMu sync.Mutex // guards animations, animViewBound, caretBlinkParked
	// Active animations keyed by ID.
	animations map[string]Animation
	// animTickIDs is animationTick's sorted ID scratch, guarded by animMu.
	animTickIDs []string
	// caretBlinkParked is set when the caret blink hit its idle timeout
	// (blinkCursorIdleTimeout, issue #929). While set, applyBlinkCursor
	// leaves the animation unregistered and the caret draws solid.
	// Caret activity, a focus change and window refocus clear it.
	caretBlinkParked bool
	// View-bound animation heartbeats: animID → last-seen time.
	// time.Time (not UnixNano) so the monotonic reading survives wall
	// clock steps; see viewBoundNow. Nil until first view-bound
	// animation is registered.
	animViewBound map[string]time.Time
	// Animation loop lifecycle.
	animationStop     chan struct{}
	animationDone     chan struct{}
	animationResumeCh chan struct{} // buffered(1), resumes ticker
	// animationPulseCh carries one frame pulse per presented frame
	// (#1018). Buffered(1): FrameFn sends without blocking, and a pulse
	// the loop has not taken yet already covers the next one.
	animationPulseCh chan struct{}
	// animationWatchdog is the time the loop waits for a pulse before it
	// ticks on its own. Zero means animationCycle; read it through
	// animationWatchdogCycle. Only a test sets it, to move the watchdog
	// out of the way so that a pulse is the only source of a tick (#1331).
	animationWatchdog time.Duration
	// presentedLast records that the previous FrameFn asked the backend
	// to present. Main thread only.
	presentedLast      bool
	animationStopOnce  sync.Once
	animationStartOnce sync.Once
	animationStarted   bool
	// occluded is set by the backend while the window is minimized or fully
	// covered (DispatchWindowOccluded, issue #943). The animation loop reads
	// it from its own goroutine, so it is atomic, not guarded by animMu.
	occluded atomic.Bool
	// Manual clock (TestStep, #1262). Once manualClock is set, clockNow
	// returns manualBase plus manualOffset nanoseconds instead of
	// time.Now(), and the animation goroutine no longer runs: TestStep
	// ticks the animations itself. One-way: nothing clears the flag.
	// manualBase is written once, before manualClock is stored, and is
	// read only after the flag reads true.
	manualClock  atomic.Bool
	manualOffset atomic.Int64
	manualBase   time.Time
	// TestStep's reusable tick scratch, the same three values the loop
	// goroutine keeps on its stack. Built on the first step.
	stepDeferred []queuedCommand
	stepStopped  []string
	stepAC       AnimationCommands
	// Per-frame pipeline timings.
	frameTimings FrameTimings
}

// windowBackend holds backend-injected dependencies. All fields
// are set once at init by the backend and nil in tests.
type windowBackend struct {
	textMeasurer TextMeasurer
	// textHintingOn is the app's text-hinting choice (#1334). The zero
	// value is off, which is the default. It is not set by the backend:
	// NewWindow seeds it from WindowCfg.EnableTextHinting and
	// SetTextHinting changes it. SetTextMeasurer gives it to each
	// measurer that is installed.
	textHintingOn  bool
	svgParser      SvgParser
	nativePlatform NativePlatform
	// titlebarDark is the variant last asked of TitlebarDark, and
	// titlebarDarkSet whether one was. SetNativePlatform replays it, so
	// a call made before the backend attaches is not lost.
	titlebarDark    bool
	titlebarDarkSet bool
	// rendersShaders is set by a backend that runs custom shaders;
	// see RendersShaders.
	rendersShaders atomic.Bool
	// importsDMABuf is set by a backend that draws frames lent by
	// PixelSurface.UpdateDMABuf; see ImportsDMABuf.
	importsDMABuf atomic.Bool
	// soundPlayer renders widget sound cues. Unlike the three above
	// the backend installs none: the app opts in with
	// SetSoundPlayer, so the default is silence (issue #446).
	soundPlayer SoundPlayer
	// soundVolume is the gain handed to soundPlayer, 0..1. Read
	// through SoundVolume, which reports 1 until soundVolumeSet — a
	// zero-value window is full volume, not muted.
	soundVolume    float32
	soundVolumeSet bool
	// soundMu guards soundPlayer, soundVolume and soundVolumeSet.
	// SetSoundPlayer and SetSoundVolume write from any goroutine
	// while playSoundCue reads on event dispatch — hence their own
	// lock rather than piggybacking on mu, which the frame pass
	// holds, the same split themeMu gives the window theme.
	soundMu        sync.RWMutex
	clipboardSetFn func(string)
	clipboardGetFn func() string
	// killBuffer holds the text the last macOS Ctrl+K cut, for Ctrl+Y
	// to paste back. Cocoa keeps it apart from the clipboard, so a
	// kill never overwrites what the user copied (#969). Read and
	// written only by key dispatch, which is serialized.
	killBuffer string
	// primarySetFn/primaryGetFn drive the X11 PRIMARY selection — the
	// implicit, select-to-copy / middle-click-to-paste buffer that is
	// independent of CLIPBOARD. Only the X11 backend wires these; every
	// other platform leaves them nil, so GetPrimary yields "" there.
	primarySetFn func(string)
	primaryGetFn func() string
	// clipEmu, when non-nil, replaces all four clipboard functions above
	// (GOGUI_EMULATE_CLIPBOARD, #971). Set once in NewWindow.
	clipEmu *emulatedClipboard
	// setTitleFn updates the OS window title. Set by backend; nil-safe.
	setTitleFn func(string)
	// wakeMainFn wakes the main thread from WaitEventTimeout.
	// Set by backend; nil-safe. Atomic: other goroutines (QueueCommand,
	// a forwarded launch through App.DispatchOpen) read it, and an open
	// event can arrive while the backend is still setting it (#1106).
	wakeMainFn atomic.Pointer[func()]
}

// windowToast holds toast notification state.
type windowToast struct {
	toasts       []toastNotification
	toastCounter uint64
}

// windowInspector holds dev-tools inspector state.
type windowInspector struct {
	inspectorPropsCache map[string]inspectorNodeProps
	inspectorTreeCache  []TreeNodeCfg
	inspectorEnabled    bool
}

// ViewState holds per-window UI state.
// exportaudit:keep — collides with the window's viewState state field
type viewState struct {
	gesture gestureState

	// wheelLatch is the container the current wheel stream is latched to
	// (scroll_latch.go).
	wheelLatch wheelLatch
	// wheelLatchGen counts latch clears. A scroll callback that runs while
	// a wheel event is applied may clear the latch (SetView); the caller
	// compares the count to see that, and does not take the latch back.
	wheelLatchGen uint32

	// hold is the hold-to-action button press in progress, at most one
	// per window (view_button_hold.go).
	hold holdState
	// holdSeq numbers the holds and drains of this window. A tween's
	// callbacks capture the number they started under and do nothing once
	// it moved on (view_button_hold.go). It lives outside holdState
	// because that struct is reset whole.
	holdSeq uint32

	mouseLock MouseLockCfg
	// xfPress holds the inverse maps the press walk has applied to the
	// pointer, outer first: view transforms and quarter turns. MouseLock
	// composes them into mouseLockXf, so the lock's events arrive in the
	// frame the press was dispatched in.
	xfPress        []xfMat
	mouseLockXf    xfMat
	mouseLockXfOn  bool
	mouseLockLastX float32
	mouseLockLastY float32
	// lockRawX/Y is the window position of the locked event being
	// dispatched, before lockMouseMap; pressRawX/Y that of the press
	// being dispatched. Drag to scroll replays a tap from the root with
	// them.
	lockRawX, lockRawY   float32
	pressRawX, pressRawY float32
	// lockCallback is set while a locked callback runs. A MouseLock from
	// there replaces the lock mid drag, so it keeps the drag's frame.
	lockCallback bool
	dragPan      dragPanState
	// clickRun is the last pointer press, for Event.ClickCount.
	clickRun clickRun
	// titlebarPress is what TitlebarPress compares the next press with.
	titlebarPress titlebarPress
	registry      stateRegistry
	markdownCache *BoundedMap[markdownCacheKey, markdownCacheEntry]
	diagramCache  *boundedDiagramCache

	// activeDownloads holds the image URLs with a live download goroutine
	// (image_download.go); nil until the first download. An entry must live
	// exactly as long as its goroutine, or the next view pass starts the
	// same download again (#1599). So this is not a StateMap: a StateMap
	// evicts entries at its cap, and SetView clears the registry. It needs
	// no cap, because every exit path of the goroutine removes its entry.
	// Main thread only: the goroutine removes its entry through
	// QueueCommand.
	activeDownloads map[string]struct{}

	// mouseLockOwner is the bit (mouseButtonBit) of the button whose
	// press took the lock, or 0 when no button was held. Only that
	// button's release reaches the lock, and only while it is held
	// do other buttons' presses and releases get dropped (#1099). A
	// bit, not a MouseButton, so the zero value means no owner:
	// MouseButton's zero is MouseLeft.
	mouseLockOwner uint16
	// pressDispatching is the bit of the button whose press is being
	// dispatched, or 0 outside a press dispatch. A lock taken there
	// belongs to that press, even with another button already down.
	pressDispatching uint16
	// droppedPresses holds the bits of buttons whose press the lock
	// dropped. Their release is dropped too, even after the lock
	// ends: no widget saw the press (#1099).
	droppedPresses uint16

	// RTF layout cache — avoids re-shaping unchanged content.
	// rtfLayoutPass is the last view pass the cache saw; a new pass
	// drops the pieces no recent pass used (rtfLayoutCacheSync).
	rtfLayoutCache map[uint64]rtfLayoutEntry
	rtfLayoutPass  uint64
	tooltip        tooltipState
	// inputMenu is the Input context menu, at most one per window
	// (input_context_menu.go).
	inputMenu inputMenuState

	// Markdown caches (lazy-init: nil until first use). Keyed on
	// Theme.id, not Theme.Name: a derived or scoped theme can carry the
	// same name with different text styles, which a name key would serve
	// stale layouts for.
	markdownTheme     uint64
	rtfLayoutTheme    uint64
	diagramRequestSeq uint64
	// focusID is the focused widget's effective ID, held as a string
	// in an atomic.Value. Atomic, like inputCursorOn below: SetFocus
	// writes under w.mu while FocusID and IsFocus read lock-free from
	// dispatch and AmendLayout, so a plain string would race a
	// worker-goroutine reader against the main thread. The zero value
	// (no Store yet) reads as unfocused.
	focusID atomic.Value

	// focusSetCount bumps on every SetFocus call, even a re-assert of
	// the widget that already holds focus. Mouse dispatch snapshots it
	// around the press walk: unchanged means no generic take and no
	// widget callback claimed focus, so a press on non-focusable space
	// blurs. A plain counter is enough — every writer runs on the main
	// thread under w.mu or in EventFn.
	focusSetCount uint64

	// imeEditFocusID is the focus ID syncIMEEditContext last activated
	// the input method for. Moving between two text fields must cycle
	// the platform context so a composition left live in the engine
	// does not commit into the field that just took focus.
	imeEditFocusID string

	// idScope is the effective ID of the innermost ID-bearing shape
	// currently being generated. Maintained by generateViewLayout and
	// read by (*Window).EffID; empty outside the view phase.
	idScope string

	// textDir is the nearest explicit TextDir among the containers
	// currently being generated, or Auto when none sets one. Saved and
	// restored beside idScope in appendChildViews, and read by
	// (*Window).TextDir. The layout passes have Shape.inheritedDir
	// instead, which does not exist yet at generation (#1515).
	textDir TextDirection

	// autoCounts and autoLeaves back the generated leaves of widgets
	// with an empty ID; see id_auto.go.
	autoCounts map[autoCountKey]uint32
	autoLeaves map[autoLeafKey]string

	// genDepth counts the generateViewLayout frames currently on the
	// stack, so EffID can tell an empty scope at the top of the tree
	// from an empty scope because no tree is being generated. The two
	// produce the same answer, which is why the second went unnoticed
	// in four widgets; see issue #520.
	genDepth  int
	mousePosX float32
	mousePosY float32
	// mouseButtonsHeld has one bit per mouse button that is down, set
	// on press and cleared on that button's release. A set, not one
	// button: a second button pressed during a drag must not replace
	// the first, and its release must not end the first (#1098).
	// The zero value is "no button", so no seed is needed.
	mouseButtonsHeld uint16
	mouseCursor      MouseCursor
	inputCursorOn    atomic.Bool
	menuKeyNav       bool
	// pointerInput is true when the last input that counts was a mouse or
	// touch press, false when it was a key (#1720). It hides the focus cue
	// of non-text controls (focus_ring.go). The zero value means keyboard,
	// so focus set at startup shows its ring.
	pointerInput             bool
	externalAPIWarningLogged bool
	// imeEditContext is the last IME activation pushed to the
	// platform: true while the focused widget is an editable text
	// context. Kept so syncIMEEditContext pushes transitions only.
	imeEditContext bool
	// imeEditKind and imeEditSecure are the soft-keyboard hint last
	// pushed for the edit target (issue #770): its KeyboardKind and
	// whether it is a password field. Kept so ShowSoftKeyboard can
	// repeat the request, and so a kind change on the same field
	// re-requests without cycling the input method.
	imeEditKind   KeyboardKind
	imeEditSecure bool

	// hoverTargetID is the effective ID of the enabled, ID-bearing shape
	// under the pointer in the last arranged frame; "" when nothing is.
	// Recorded by layoutArrange (recordHoverTarget), read by IsHovered
	// during the next generation. pressTargetID is the same for the
	// shape a left press landed on, held until release. Both reference
	// strings the stamping pass already built, so recording allocates
	// nothing. See docs/specs/build-time-interaction-state.md (#587).
	hoverTargetID string
	pressTargetID string
	// releasedPressTargetID is pressTargetID kept for the length of
	// the left release's dispatch, which clears pressTargetID first
	// (releaseMouseButton). An OnMouseUp handler reads it through
	// releasedFromPressOn to act only on a release whose press went
	// down on it (a menu item).
	releasedPressTargetID string
	// keyPressTargetID is the effective ID of the focused ClickOnSpace
	// shape a Space key down pressed, held until the key up clicks it
	// or a focus change, window blur or Escape cancels it. Kept apart
	// from pressTargetID so a mouse release does not end a held key,
	// and a key release does not end a held mouse press (#658).
	keyPressTargetID string
	// pointerInWindow is false until the first mouse move or touch and
	// again after the pointer leaves the window or a touch lifts, so the
	// (0,0) start position and a lift point do not read as hover.
	pointerInWindow bool
	// pointerX/Y is where the hover target is recorded from: the last
	// mouse move or held touch. Kept apart from mousePosX/Y, which
	// touches do not move, so a held finger hovers without changing
	// OnHover dispatch.
	pointerX, pointerY float32
	// arrangedMouseX/Y is mousePosX/Y as the last arrange pass saw it:
	// where OnHover and OnMouseLeave last ran. An idle move compares the
	// new position against it (window_idle_move.go, #973).
	arrangedMouseX, arrangedMouseY float32
	// inArrange is true while layoutArrange runs. arrangeSetCursor
	// records whether that pass set the cursor (OnHover, AmendLayout).
	// arrangedCursor is the cursor a real move would end with: the one
	// the last pass set, or the arrow. An idle move keeps the cursor
	// only when it is that one (window_idle_move.go, #973).
	inArrange        bool
	arrangeSetCursor bool
	arrangedCursor   MouseCursor
	// mousePosKnown is true once a mouse move has set mousePosX/Y. Both
	// start at the zero value, which lies inside the client resize band,
	// and a touch sets pointerInWindow without writing them, so neither
	// can tell "the mouse is at (0, 0)" from "the mouse never entered".
	mousePosKnown bool
	// hoverAboveDialog is true while layoutArrange's hover pass walks a
	// layer above the modal dialog (a toast, the Input menu, the
	// inspector).
	// Those layers get events (dialogRoute), so they get hover too,
	// though no shape in them has the dialog as an ancestor.
	hoverAboveDialog bool
}

// State returns a typed pointer to the user-supplied state.
//
// Panics if the window holds a different state type. That is a
// programmer error discoverable on the first frame, not a runtime
// condition worth threading through every view function.
func State[T any](w *Window) *T {
	s, ok := w.state.(*T)
	if !ok {
		var want *T
		panic(fmt.Sprintf(
			"gui: State[%T] requested but window holds %T", want, w.state))
	}
	return s
}

// SetState sets the user state for the window.
func (w *Window) setState(state any) {
	w.state = state
}

// Ctx returns the window's lifecycle context. The context is
// cancelled when WindowCleanup runs. Use for async operations
// that should abort on window destruction.
func (w *Window) Ctx() context.Context {
	if w.ctx == nil {
		return context.Background()
	}
	return w.ctx
}

// clearViewState resets all view state.
func (w *Window) clearViewState() {
	w.lockForAPI("clearViewState")
	defer w.mu.Unlock()
	w.clearViewStateLocked()
}

// clearViewStateLocked resets view state. Caller must hold w.mu.
//
// Registry maps, hot-map caches, focus and the hover/press targets
// reset. Content caches (markdown, diagram, RTF layout) are kept:
// keyed by content hash and Theme.id, they stay valid across view
// changes. activeDownloads is kept too: the download goroutines run on
// across a view change, and each one removes its own entry.
func (w *Window) clearViewStateLocked() {
	w.viewState.registry.Clear()
	w.clearHotMaps()
	w.viewState.focusID.Store("")
	w.viewState.hoverTargetID = ""
	w.viewState.pressTargetID = ""
	w.viewState.keyPressTargetID = ""
}

// ClearDrawCanvasCache drops all cached tessellation data,
// forcing every DrawCanvas widget to re-render next frame.
func (w *Window) ClearDrawCanvasCache() {
	w.lockForAPI("ClearDrawCanvasCache")
	defer w.mu.Unlock()
	w.viewState.registry.clearNamespace(nsDrawCanvas)
}

// Lock locks the window's mutex. Panics rather than hanging when the
// frame lock is already held — see lockForAPI.
func (w *Window) Lock() {
	w.lockForAPI("Lock")
}

// Unlock unlocks the window's mutex.
func (w *Window) Unlock() {
	w.mu.Unlock()
}
