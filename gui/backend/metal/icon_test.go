//go:build darwin && arm64 && !ios

package metal

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestActivateAppNoCrash verifies that activateApp() does not panic.
// On darwin this requires the Cocoa main thread; the real test runs
// in TestMain via runMainThreadTests. This function exists as a
// compile-time guard so the symbol is referenced in the test binary.
func TestActivateAppNoCrash(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Cocoa requires main thread; tested via TestMain")
	}
	activateApp()
}

// TestNewIncludesActivation verifies that New() calls activateApp
// before creating the window. The real test runs in TestMain.
func TestNewIncludesActivation(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Cocoa requires main thread; tested via TestMain")
	}
}

// runMainThreadTests executes Cocoa-dependent regression tests on the
// initial main thread (thread 0). Called from TestMain before m.Run()
// when GO_GUI_MAIN_THREAD_TESTS=1 is set.
//
// Panics on failure so the failure is reported clearly before the
// standard test runner output.
//
// It runs before m.Run and has no testing.T, so it cannot use
// gui.NewTestWindow. Each window it makes defers WindowCleanup instead,
// so no window stays live while the package tests run (#1529).
func runMainThreadTests() {
	// 0. A failed later window closes the earlier ones (#1706).
	runAppEFailureTest()

	// 1. activateApp must not crash — validates the ObjC function
	//    exists, compiles, links, and can be called.
	activateApp()

	// 2. activation policy must be Regular so the app appears in
	//    the Dock and can become active. Regression test for
	//    window not appearing on macOS (activation skipped).
	if !testActivationPolicyRegular() {
		panic("metalAppInit: activation policy not Regular")
	}

	// 2b. Press-and-hold must be registered off. With it on (the macOS
	//    default), AppKit stops calling insertText: for auto-repeat
	//    keyDown: events, so a held key types exactly one character and
	//    key repeat is dead everywhere in the toolkit.
	if got := testPressAndHoldRegistered(); got != 0 {
		panic("metalAppInit: ApplePressAndHoldEnabled not registered off " +
			"(key repeat delivers no characters)")
	}

	// 3. Menu bar must be fully wired — delegate, main menu, and
	//    Quit wired to delegate. Regression test for Cmd+Q silently
	//    failing.
	if !testDelegateSet() {
		panic("metalAppInit: delegate not set")
	}
	if !testMenuExists() {
		panic("metalAppInit: main menu not created")
	}
	if !testMenuQuitWired() {
		panic("metalAppInit: Quit menu not wired to delegate")
	}
	if !testMenuAboutExists() {
		panic("metalAppInit: About menu item not found")
	}
	if !testWindowsMenuExists() {
		panic("metalAppInit: Windows menu not registered")
	}

	// 3b. The delegate must route open requests (odoc / GURL) to the
	//    App RunApp registered: file URLs as paths, others verbatim.
	{
		app := gui.NewApp()
		var got []gui.OpenEvent
		app.OnOpen = func(_ *gui.App, ev gui.OpenEvent) { got = append(got, ev) }
		w := gui.NewWindow(gui.WindowCfg{State: new(int)})
		defer w.WindowCleanup()
		app.Register(1, w)
		openApp.Store(app)
		if !testDelegateOpenURLs() {
			panic("GoGuiAppDelegate: application:openURLs: not implemented")
		}
		openApp.Store(nil)
		w.FrameFn()
		if len(got) != 1 ||
			len(got[0].Files) != 1 || got[0].Files[0] != "/tmp/go gui.txt" ||
			len(got[0].URLs) != 1 || got[0].URLs[0] != "gogui-test://open?x=1" {
			panic(fmt.Sprintf("application:openURLs: delivered %+v", got))
		}
	}

	// 4. Delegate methods must set quit event AND _quitRequested —
	//    regression for menu-click quit and system termination.
	//    _quitRequested is how metalPollEvent surfaces the quit when
	//    the triggering event is not in NSDefaultRunLoopMode.
	if !testQuitActionSetsQuitEvent() {
		panic("GoGuiAppDelegate.quit: did not set quit event or _quitRequested")
	}
	if !testAppShouldTerminateCorrect() {
		panic("GoGuiAppDelegate.applicationShouldTerminate: wrong return or no quit event")
	}

	// 4b. metalPollEvent must return immediately when _quitRequested
	//    is set (before any event dequeue) — regression for menu-bar
	//    quit silently lost because no event lands in
	//    NSDefaultRunLoopMode.
	if !testPollReturnsOnQuitRequested() {
		panic("metalPollEvent: _quitRequested not consumed correctly")
	}

	// 5. New() must succeed with activation — creates a real window
	//    and Metal context, then tears down. Validates that
	//    metalAppInit + metalWindowCreate work end-to-end.
	//    Regression test for window opening behind terminal.
	w := gui.NewWindow(gui.WindowCfg{
		State:  new(int),
		Width:  200,
		Height: 200,
	})
	defer w.WindowCleanup()
	b, err := New(w)
	if err != nil {
		panic("metal.New with activation: " + err.Error())
	}

	// 5b. WindowCfg size limits must reach the NSWindow. Nothing on
	//     the Go side can observe this: AppKit enforces the bound
	//     inside the resize drag, so a wrong handle cast or a missed
	//     call is invisible until a user drags the window.
	lw := gui.NewWindow(gui.WindowCfg{
		State:  new(int),
		Width:  400,
		Height: 400,
		// Only MaxWidth is set, so the readback also proves an unset
		// axis is left unconstrained rather than pinned to zero.
		MinWidth: 300, MinHeight: 250, MaxWidth: 900,
	})
	defer lw.WindowCleanup()
	lb, err := New(lw)
	if err != nil {
		panic("metal.New with size limits: " + err.Error())
	}
	minW, minH, maxW, maxH := testSizeLimits(lb.window)
	if minW != 300 || minH != 250 {
		panic(fmt.Sprintf(
			"contentMinSize = %dx%d, want 300x250", minW, minH))
	}
	if maxW != 900 {
		panic(fmt.Sprintf("contentMaxSize width = %d, want 900", maxW))
	}
	if maxH != 0 {
		panic(fmt.Sprintf(
			"contentMaxSize height = %d, want unconstrained", maxH))
	}
	lb.Destroy()

	// 5c. A hidden-titlebar window reports a title bar strip with the
	//     traffic lights inside it. A default window reports none.
	tw := metalWindowCreate("titlebar", 400, 300, false,
		decorationHiddenTitlebar, false)
	if tw == nil {
		panic("metalWindowCreate hidden titlebar failed")
	}
	height, leading, trailing, ok := metalWindowTitlebarArea(tw)
	if !ok || height <= 0 || leading+trailing <= 0 {
		panic(fmt.Sprintf("hidden titlebar area = %v, %v, %v, %v; want a "+
			"strip with the traffic lights in it", height, leading, trailing, ok))
	}
	if _, _, _, ok := metalWindowTitlebarArea(b.window); ok {
		panic("default window reports a titlebar area")
	}
	metalWindowDestroy(tw)

	runTitlebarHeightTests()
	runFullscreenExitTests()

	// 5d. Screen and frame insets against real windows (issue #1417).
	runScreenTests()

	// 6. Window must have a delegate for close/resize/focus
	//    callbacks. Regression test for single-window close
	//    button not working.
	if !testWindowDelegateExists(b.window) {
		panic("metal.New: window delegate not set")
	}

	// 6b. The window must not carry MoveToActiveSpace. With it, macOS
	//     activates another app on a return to the window's Space and
	//     that app covers the window (issue #1502). This checks the
	//     configuration only: the Space switch itself cannot be driven
	//     from a test.
	if testCollectionBehavior(b.window)&nsWindowCollectionBehaviorMoveToActiveSpace != 0 {
		panic("metal.New: collectionBehavior has MoveToActiveSpace")
	}

	// 7. Verify the window is registered in the lookup table so
	//    C→Go callbacks (file drop, close, resize) can find it.
	//    Regression test for setAttachedWindow not being called.
	winID := testWindowID(b.window)
	if ws := lookupWindow(winID); ws == nil {
		panic("metal.New: window not registered in windowRegistry")
	}

	// 7b. NSTextInputClient must answer what an input method needs to
	//     commit converted text. selectedRange returning NSNotFound or
	//     attributedSubstringForProposedRange: returning nil makes the
	//     Japanese IME abandon the commit and strand the composition.
	if !testIMEClientConformance(b.window) {
		panic("NSTextInputClient: IME conformance check failed")
	}

	// 7c. A key the input method consumed must not also reach the
	//     widget: arrows move between conversion clauses, and a raw
	//     arrow would drag the field's caret out from under the
	//     preedit.
	if !testIMEKeySuppressedWhileComposing(b.window) {
		panic("IME key suppression: raw key leaked while composing")
	}

	// 7d. With no editable text widget focused, a dead-key preedit is
	//     not the input method's claim: Option+I is a circumflex on
	//     the US layout, and swallowing it killed every Option
	//     shortcut and composed the accent into the next keystroke.
	if !testIMEDeadKeyDeliveredWithoutTextContext(b.window) {
		panic("IME dead key: Option shortcut did not reach the app")
	}

	// 7e. And keys must reach the view without the input method: the
	//     IME activation path is what used to install the first
	//     responder, and it no longer runs for non-text widgets.
	if !testContentViewIsFirstResponder(b.window) {
		panic("first responder: content view does not receive keys")
	}

	// 8. metalAppFinishLaunch must not crash — validates the C function
	//    exists, links, and can be called from Go. Regression test
	//    for the activation call added before the event loop.
	testActivateNow()

	// 8b. metalFocusedGUIWindow must find the created window.
	//     Regression for app-switch focus when keyWindow is nil.
	if !testFocusedGUIWindowMatches(b.window) {
		panic("metalFocusedGUIWindow: did not find created window")
	}
	if !testApplicationDidBecomeActive() {
		panic("applicationDidBecomeActive: delegate not set")
	}

	// 8c. The OS appearance query must link and run: it reads
	//     NSApp.effectiveAppearance on the main thread (issue #752).
	//     Either value is correct; only "no setting" fails, since
	//     macOS always reports one.
	if _, ok := w.SystemAppearance(); !ok {
		panic("SystemAppearance: macOS reported no setting")
	}

	// 8c2. The KVO observer must deliver a change to Go. Since #1307 it
	//      is a class registered through purego, not Objective-C. An
	//      app-level NSApp.appearance moves effectiveAppearance without
	//      a change to the user's system setting. The last step clears
	//      the pin, so NSApp follows the system again.
	testAppearanceObserver()

	// 8c3. An assistive app sets AXEnhancedUserInterface on NSApp, then moves
	//      and sizes a window. AppKit must apply each change at once. With
	//      animated changes, the two requests overwrite each other and a window
	//      manager cannot restore the window.
	testAXWindowFrameNotAnimated()

	// 8c4. The NSApplication forward must return while the KVO observer has
	//      replaced the runtime class of NSApp.
	testAXForwardUnderKVO()

	// 8d. TitlebarDark must pin the NSWindow's appearance, and only
	//     once asked: a window never pinned follows the system. Light
	//     must pin Aqua, not clear the pin, or a dark desktop would
	//     keep the frame dark (#1207).
	if got := testWindowAppearance(b.window); got != -1 {
		panic(fmt.Sprintf("appearance before TitlebarDark = %d, want -1 (none)", got))
	}
	for _, dark := range []bool{true, false, true} {
		w.TitlebarDark(dark)
		want := 0
		if dark {
			want = 1
		}
		if got := testWindowAppearance(b.window); got != want {
			panic(fmt.Sprintf("TitlebarDark(%v): appearance = %d, want %d",
				dark, got, want))
		}
	}

	// 8e. A TitlebarDark made before New must reach the NSWindow when
	//     the backend attaches. This reads the window once New has
	//     returned, after it was ordered front, so it cannot tell which
	//     appearance the first frame on screen had. That is checked by
	//     hand (docs/specs/system-appearance.md).
	dw := gui.NewWindow(gui.WindowCfg{State: new(int), Width: 200, Height: 200})
	defer dw.WindowCleanup()
	dw.TitlebarDark(true)
	db, err := New(dw)
	if err != nil {
		panic("metal.New with TitlebarDark: " + err.Error())
	}
	if got := testWindowAppearance(db.window); got != 1 {
		panic(fmt.Sprintf("TitlebarDark before New: appearance = %d, want 1", got))
	}
	db.Destroy()

	// 8f. A window the app hid before New must stay off the screen, and
	//     Show must bring it up (issue #1270). The window from step 5
	//     was not hidden and is the control: it is on screen.
	if !testWindowVisible(b.window) {
		panic("metal.New: a window that was not hidden is not on screen")
	}
	hw := gui.NewWindow(gui.WindowCfg{State: new(int), Width: 200, Height: 200})
	defer hw.WindowCleanup()
	hw.Hide()
	hb, err := New(hw)
	if err != nil {
		panic("metal.New with Hide: " + err.Error())
	}
	if testWindowVisible(hb.window) {
		panic("Hide before New: the window is on screen")
	}
	hw.Show()
	if !testWindowVisible(hb.window) {
		panic("Show after a hidden start: the window is not on screen")
	}
	hw.Hide()
	if testWindowVisible(hb.window) {
		panic("Hide after Show: the window is still on screen")
	}
	hb.Destroy()

	b.Destroy()

	// 9. Destroy must unregister the window. Regression test for
	//    leaked entries in the windowRegistry after close.
	if ws := lookupWindow(winID); ws != nil {
		panic("metal.Destroy: window still in windowRegistry after destroy")
	}

	// 10. Frames must keep flowing while a nested AppKit runloop (modal
	//     dialog, open menu, live resize) blocks the Go event loop.
	runFramePumpMainThreadTests()

	// 11. The layer's presentation mode must follow the live-resize
	//     switch — async outside the drag, transaction mode during it,
	//     and back to async when it ends. Regression for the window
	//     latching into per-frame main-thread blocking after its first
	//     resize.
	runLiveResizePresentationTests()

	// 12. The idle poll must block and wake: metalPollEvent(-1) sleeps
	//     until a posted event arrives. Regression for issue #405 —
	//     the idle loop no longer polls at 100ms, so every path that
	//     dirties state must wake it with a posted event.
	if rc := testPollIdleWake(); rc != 0 {
		panic(fmt.Sprintf("metalPollEvent(-1): idle wait did not wake "+
			"on posted event (rc %d)", rc))
	}

	// 13. The poll must free what it autoreleases. The Go loop has no
	//     Cocoa run loop to drain a pool, so without one in the poll
	//     every wake NSEvent leaked: ~60 a second (~600 B each) under
	//     a repeating animation. 2000 cycles leaked ~1.2 MB.
	//     The 256 KB limit is a fifth of that leak, and the leak shows
	//     at any limit below it. 4000 warm-up cycles come first: the
	//     zones grow by up to ~270 KB while malloc and AppKit fill
	//     their caches, and that one-time growth is not a leak (issue
	//     #1392). After the warm-up, 2000 cycles grow ~50 to 80 KB.
	//     A negative result means a wake never arrived, so nothing
	//     was measured.
	grew := testPollWakeGrowth(4000, 2000)
	if grew < 0 {
		panic("metalPollEvent: wake event not delivered within 1s; " +
			"growth not measured")
	}
	if grew > 256<<10 {
		panic(fmt.Sprintf("metalPollEvent: malloc grew %d bytes over "+
			"2000 wake cycles; poll is not draining its autoreleases",
			grew))
	}
}
