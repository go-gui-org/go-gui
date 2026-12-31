//go:build linux && !js && !android

package gl

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/jezek/xgb"

	"github.com/go-gui-org/go-gui/gui"
)

// Destroy releases all backend resources.
func (b *Backend) Destroy() {
	// A soft window (#1265) never loaded EGL or the GL function table, so
	// the GL teardown would call through nil function pointers.
	if b.plat.softMode {
		b.plat.soft.destroy()
		b.plat.soft = nil
	} else {
		b.destroyGLResources()
	}
	b.plat.destroy()
	b.plat.releaseThread()
}

// Run starts the event loop. Blocks until the window is closed.
func (b *Backend) Run(w *gui.Window) {
	if b.plat.wl != nil {
		b.runWayland(w)
		return
	}
	defer w.WindowCleanup()
	b.plat.w = w
	if w.Config.OnInit != nil {
		w.Config.OnInit(w)
	}
	w.SetWakeMainFn(b.plat.wake)

	events, release := startXPump(b.plat.conn)
	// The caller destroys the connection after this returns, and the pump may
	// still hold more events than the channel takes.
	defer release()

	var rendered bool
	running := true
	for running {
		if !b.drainXEvents(events) || w.CloseRequested() {
			break
		}
		rendered = w.FrameFn()
		if rendered {
			b.presentX11(w)
		}
		b.plat.setCursor(w.MouseCursorState())
		if !rendered {
			// Idle: block until an event or a wake arrives instead of
			// polling (issue #405). wake() posts a ClientMessage that
			// pumpXEvents forwards onto this channel.
			ev, ok := <-events
			if !ok {
				running = false
			} else {
				b.handleXEvent(ev)
			}
		}
	}
}

// Run initializes the backend, runs the event loop, and cleans up on
// exit. A GPU-context failure prints advice and exits non-zero; any
// other error panics. Call RunE for the error-returning variant.
func Run(w *gui.Window) {
	if err := RunE(w); err != nil {
		exitNoGPUOrPanic(err)
	}
}

// RunE initializes the backend, runs the event loop, and cleans up on
// exit. A startup failure is returned as a wrapped error, which is not
// printed, and nothing exits or panics. A normal close returns nil.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error {
	b, err := New(w)
	if err != nil {
		return fmt.Errorf("gl: %w", err)
	}
	defer b.Destroy()
	b.Run(w)
	return nil
}

// RunApp starts a multi-window event loop. A GPU-context failure
// prints advice and exits non-zero; any other error panics. Call
// RunAppE for the error-returning variant.
func RunApp(app *gui.App, initialWindows ...*gui.Window) {
	if err := RunAppE(app, initialWindows...); err != nil {
		exitNoGPUOrPanic(err)
	}
}

// waylandRequested reports whether to try the native Wayland backend
// (#919). Wayland is the default on a Wayland session (#1113), which WAYLAND_DISPLAY
// marks, as GTK, Qt and SDL also read it. GOGUI_WAYLAND=0 keeps X11, and
// GOGUI_WAYLAND=1 tries Wayland even with no WAYLAND_DISPLAY. Any other value
// is the same as none. Without WAYLAND_DISPLAY, libwayland would connect to
// "wayland-0", which can be a stray socket in an X11 session, so the default
// does not try.
//
// GOGUI_RENDERER does not enter into it: the CPU renderer presents on native
// Wayland through wl_shm (#1265 step 4), so the windowing backend and the
// renderer are chosen independently.
func waylandRequested() bool {
	switch os.Getenv("GOGUI_WAYLAND") {
	case "0":
		return false
	case "1":
		return true
	}
	return os.Getenv("WAYLAND_DISPLAY") != ""
}

// waylandForced reports whether the user set GOGUI_WAYLAND=1. Only then is a
// Wayland backend that cannot be used on this CPU worth a warning: on the
// default path, X11 is the expected result there.
func waylandForced() bool { return os.Getenv("GOGUI_WAYLAND") == "1" }

// drainXEvents processes every queued event. It blocks only for
// repeatPairWait, when a release is held. It returns false when the connection
// has closed.
func (b *Backend) drainXEvents(events <-chan xgb.Event) bool {
	for {
		var ev xgb.Event
		var ok bool
		select {
		case ev, ok = <-events:
		default:
			if !b.plat.holding {
				b.drainIME()
				return true
			}
			select {
			case ev, ok = <-events:
			case <-time.After(repeatPairWait):
				b.flushRelease()
				continue
			}
		}
		if !ok {
			return false
		}
		b.handleXEvent(ev)
	}
}

// taggedEvent carries an X event alongside the backend it belongs to so
// a single channel can multiplex several windows' event pumps.
type taggedEvent struct {
	b      *Backend
	ev     xgb.Event
	closed bool
}

// startXPump starts the event pump for Run's one window. release drops the
// events still to come, so that the pump can reach the closed connection and
// end after its reader has gone (#1706). The channel release returns closes
// when the pump has closed its channel and the drop loop has ended.
func startXPump(src xEventSource) (events <-chan xgb.Event, release func() <-chan struct{}) {
	ch := make(chan xgb.Event, 64)
	go pumpXEvents(src, ch)
	return ch, func() <-chan struct{} {
		drained := make(chan struct{})
		go func() {
			defer close(drained)
			for range ch {
			}
		}()
		return drained
	}
}

// forwardXEvents tags one connection's events with its backend and sends them
// to the loop. It ends when the connection closes. After done closes it drops
// the events instead, so a full channel cannot hold it, and it still drains
// the pump so that goroutine ends too.
func forwardXEvents(bk *Backend, src xEventSource, events chan<- taggedEvent,
	done <-chan struct{}) {
	ch := make(chan xgb.Event, 64)
	go pumpXEvents(src, ch)
	for ev := range ch {
		select {
		case events <- taggedEvent{b: bk, ev: ev}:
		case <-done:
		}
	}
	select {
	case events <- taggedEvent{b: bk, closed: true}:
	case <-done:
	}
}

// liveBackend reports whether te should be handed to its backend. Events
// queued before closeWindow ran still sit in the channel, and a destroyed
// backend has a nil conn that handlers such as setCursor or a selection
// reply would dereference (issue #701). closeWindow deletes the map entry
// and destroy() zeroes plat.window, so a closed backend is never the map
// entry for its id.
func liveBackend(backends map[uint32]*Backend, te taggedEvent) bool {
	return !te.closed && backends[uint32(te.b.plat.window)] == te.b
}

// flushExpiredReleases delivers each held release whose deadline has passed. It
// returns the time to the next deadline, or 0 when no window holds a release.
// The deadline is per release: another window's events must not extend it.
func flushExpiredReleases(backends map[uint32]*Backend, now time.Time) time.Duration {
	var next time.Duration
	for _, b := range backends {
		if !b.plat.holding {
			continue
		}
		left := b.plat.releaseDeadline.Sub(now)
		if left <= 0 {
			b.flushRelease()
		} else if next == 0 || left < next {
			next = left
		}
	}
	return next
}

// RunAppE starts a multi-window event loop. Each window is created and
// registered with app, keyed by its X window id. Blocks until the last
// window closes.
//
// A startup failure is returned as a wrapped error, which is not printed, and
// nothing exits or panics. When a later initial window fails, the windows
// already open are closed; their OnInit has run, so this is not a retry API.
// A lost Wayland connection is returned as well. A normal close returns nil.
// exportaudit:keep — error-returning entry point for app mains (#1706)
//
//nolint:gocyclo // backend event loop
func RunAppE(app *gui.App, initialWindows ...*gui.Window) error {
	runtime.LockOSThread()
	// Balanced for the same reason as New's lock (#827): a caller whose
	// goroutine returns after RunApp must not exit with its thread locked.
	defer runtime.UnlockOSThread()

	if waylandRequested() {
		if handled, err := runAppWayland(app, initialWindows); handled {
			return err
		}
	}

	backends := make(map[uint32]*Backend) // window XID → backend
	events := make(chan taggedEvent, 128)
	// done releases the forwarders on return: nothing reads events after that.
	done := make(chan struct{})
	defer close(done)

	open := func(w *gui.Window) error {
		b, err := newX11(w)
		if err != nil {
			return err
		}
		b.plat.w = w
		id := uint32(b.plat.window)
		backends[id] = b
		app.Register(id, w)
		w.SetWakeMainFn(b.plat.wake)
		if w.Config.OnInit != nil {
			w.Config.OnInit(w)
		}
		// The connection is read here, on the main goroutine, and handed
		// to the forwarder. Reading bk.plat.conn inside the goroutine
		// would race closeWindow's destroy(), which nils the field, and
		// could start the pump on a nil conn (issue #701).
		go forwardXEvents(b, b.plat.conn, events, done)
		return nil
	}

	closeWindow := func(b *Backend) bool {
		id := uint32(b.plat.window)
		if w := app.Window(id); w != nil {
			w.WindowCleanup()
		}
		b.Destroy()
		delete(backends, id)
		return app.Unregister(id)
	}

	// closeRest closes every window still open. A return to the caller, on a
	// failed start or after the main window closes, must leave none behind.
	closeRest := func() {
		for _, b := range backends {
			closeWindow(b)
		}
	}

	for _, w := range initialWindows {
		if err := open(w); err != nil {
			// The caller gets the error and can keep running, so the open
			// windows need the full close, not only Destroy (#1706).
			closeRest()
			return fmt.Errorf("gl: create window: %w", err)
		}
	}

	dispatch := func(te taggedEvent) {
		if liveBackend(backends, te) {
			te.b.handleXEvent(te.ev)
		}
	}

	var rendered bool
	for len(backends) > 0 {
		// Drain queued events + window opens.
		drained := false
		for !drained {
			select {
			case te := <-events:
				dispatch(te)
			case cfg := <-app.PendingOpen():
				if err := open(gui.NewWindow(cfg)); err != nil {
					log.Printf("gl: open window: %v", err)
				}
			default:
				// A held release waits for its repeat press (holdRelease).
				if wait := flushExpiredReleases(backends, time.Now()); wait > 0 {
					select {
					case te := <-events:
						dispatch(te)
					case <-time.After(wait):
					}
					continue
				}
				for _, b := range backends {
					b.drainIME()
				}
				drained = true
			}
		}

		// Handle close requests.
		for _, b := range backends {
			w := app.Window(uint32(b.plat.window))
			if w == nil || !w.CloseRequested() {
				continue
			}
			if closeWindow(b) {
				closeRest()
				return nil // the app is done (ExitMode)
			}
		}
		if len(backends) == 0 {
			return nil
		}

		// Frame + render each window.
		rendered = false
		for _, b := range backends {
			w := app.Window(uint32(b.plat.window))
			if w == nil {
				continue
			}
			if w.FrameFn() {
				b.presentX11(w)
				rendered = true
			}
			b.plat.setCursor(w.MouseCursorState())
		}

		if !rendered {
			// Idle: block until an event, a wake, or a pending window
			// arrives instead of polling (issue #405).
			select {
			case te := <-events:
				dispatch(te)
			case cfg := <-app.PendingOpen():
				if err := open(gui.NewWindow(cfg)); err != nil {
					log.Printf("gl: open window: %v", err)
				}
			}
		}
	}
	return nil
}
