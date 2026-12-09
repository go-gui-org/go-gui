//go:build android

// Package android provides an Android backend for go-gui using
// OpenGL ES 3.0 rendering with Kotlin/GLSurfaceView for
// windowing and events.
package android

/*
#cgo LDFLAGS: -lGLESv3 -lEGL -landroid -llog
#include "gles_android.h"
*/
import "C"

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
	"unsafe"

	"github.com/go-gui-org/go-glyph"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/ctxloss"
	"github.com/go-gui-org/go-gui/gui/backend/internal/framestate"
	"github.com/go-gui-org/go-gui/gui/backend/internal/imgpath"
	"github.com/go-gui-org/go-gui/gui/backend/internal/memtex"
	"github.com/go-gui-org/go-gui/gui/backend/internal/settingsdir"
	"github.com/go-gui-org/go-gui/gui/backend/internal/surfacecache"
	"github.com/go-gui-org/go-gui/gui/backend/internal/tempfont"
	"github.com/go-gui-org/go-gui/gui/backend/internal/texcache"
	"github.com/go-gui-org/go-gui/gui/svg"
)

// Pipeline IDs matching the C enum.
const (
	pipeSolid      = C.PIPE_SOLID
	pipeShadow     = C.PIPE_SHADOW
	pipeBlur       = C.PIPE_BLUR
	pipeGradient   = C.PIPE_GRADIENT
	pipeImageClip  = C.PIPE_IMAGE_CLIP
	pipeGlyphTex   = C.PIPE_GLYPH_TEX
	pipeGlyphColor = C.PIPE_GLYPH_COLOR
)

const maxCustomPipelines = 32

type cacheFontRegistrar struct{ *glyph.TextSystem }

// AddFontBytes keeps one cache file per font content instead of one
// temporary file per process launch. Android may kill the process
// without calling TextSystem.Free, so unique files would accumulate.
func (r cacheFontRegistrar) AddFontBytes(data []byte) error {
	sum := sha256.Sum256(data)
	name := fmt.Sprintf("go_gui_appfont_%x.ttf", sum[:])
	path, err := tempfont.WriteFixed(name, data)
	if err != nil {
		return err
	}
	return r.AddFontFile(path)
}

// Package-level singleton (Android has exactly one window).
var (
	androidBackend *Backend
	androidWindow  *gui.Window
)

// glesBridge implements framestate.Bridge with the GLES C calls.
type glesBridge struct{}

func (glesBridge) SetPipeline(pipe int, mvp *[16]float32) {
	C.glesSetPipeline(C.int(pipe))
	C.glesSetMVP((*C.float)(unsafe.Pointer(mvp)))
}

func (glesBridge) Resize(physW, physH int32) {
	C.glesResize(C.int(physW), C.int(physH))
}

// Backend is the Android GLES3 backend for go-gui.
// Embeds framestate.FrameState for all shared render-frame
// state; platform-specific resources stay on the Backend.
type Backend struct {
	framestate.FrameState

	textSys      *glyph.TextSystem
	textures     texcache.Cache[string, glesTexture]
	memSweep     memtex.Sweeper // when to check mem: textures (#1230)
	surfaces     surfacecache.Cache[glesTexture]
	channels     surfacecache.Cache[glesChannels]
	glyphBack    *glesGlyphBackend
	customCache  texcache.Cache[uint64, C.int]
	shaderHashes gui.ShaderHashCache // memoizes ShaderHash per draw
	// lost is set by SurfaceCreated when the GL resources died with
	// their EGL context (rebuildLostContext).
	lost ctxloss.Rebuilder

	maxImageBytes  int64
	maxImagePixels int64

	// textErrLogged warns once for a persistent DrawText failure
	// instead of spamming stderr every frame.
	textErrLogged bool
}

// --- Pattern B only (no Pattern A / Run) ---

// SetWindow sets the gui.Window for the Android backend.
// Must be called before Start.
func SetWindow(w *gui.Window) { androidWindow = w }

// settingsStore holds the app settings (gui.LoadSettings and
// gui.SaveSettings) under the directory SetFilesDir gives.
var settingsStore settingsdir.Store

// SetFilesDir gives the backend the app's private files directory,
// Context.getFilesDir().absolutePath in Kotlin, where gui.SaveSettings
// keeps the app's settings (issue #848). Call it before Start. Until it
// is called, LoadSettings and SaveSettings return an error.
func SetFilesDir(dir string) {
	settingsStore.SetDir(dir)
}

// SetCacheDir gives the backend Context.getCacheDir().absolutePath.
// Call it before Start. Below Android 13 Android does not export TMPDIR,
// so without this call the icon font and every other temp file fail to
// load. On newer versions the explicit directory is a harmless fallback.
func SetCacheDir(dir string) { setTempDir(dir) }

// Start initializes the backend. If already initialized, it resizes
// (idempotent for onSurfaceChanged). A host calls Start from every
// onSurfaceChanged, so a rotation or a split-screen change arrives here,
// not at Resize: the window must hear the new size too, or it keeps
// laying out at the size it started with.
func Start(w, h int, scale float32) {
	if androidWindow == nil {
		// A window without a view draws only the background, so say why.
		log.Print("android: Start before SetWindow; the window has no view")
		androidWindow = gui.NewWindow(gui.WindowCfg{})
	}
	replaySafeArea()
	if androidBackend == nil {
		initBackend(int32(w), int32(h), scale)
	} else {
		Resize(w, h, scale)
	}
}

// SurfaceCreated tells the backend that the GL thread has a new EGL
// context. Call it from GLSurfaceView.Renderer.onSurfaceCreated, on the
// GL thread. Android calls onSurfaceCreated for each new context, and
// only then: GLSurfaceView destroys its context while the app is in the
// background, unless it keeps it (setPreserveEGLContextOnPause), which
// Android does not promise. Every program, buffer and texture name from
// the old context is then dead, and the backend rebuilds them here.
//
// The first call, before Start, does nothing: Start builds the
// resources. A host that does not call SurfaceCreated draws only the
// clear color after a context loss.
func SurfaceCreated() {
	if androidBackend == nil {
		return
	}
	androidBackend.lost.MarkLost()
	androidBackend.rebuildLostContext()
}

// rebuildLostContext rebuilds the GL resources in the current context
// after SurfaceCreated reported a new one. When glesInit fails, it logs
// once, deletes what glesInit built, and Render tries again next frame.
//
// Nothing from the old context is deleted: an old name means nothing in
// the new context, or names an object the new context has made since.
// The caches are emptied and refill on first use; cached load and
// compile failures stay, as they hold no GL name. The window, its view
// and app state, and the text system with its fonts and cached layouts
// are kept; the atlas pages are uploaded again from their CPU copy.
// OnInit does not run again.
func (b *Backend) rebuildLostContext() {
	err := b.lost.Run(ctxloss.Steps{
		Forget: func() {
			// A texture entry with id 0 is a cached load failure.
			b.textures.DiscardAll(func(t glesTexture) bool { return t.id == 0 })
			// Surfaces upload again from their CPU copy on the next draw.
			b.surfaces.Forget()
			b.channels.Forget()
			// A negative idx is a cached compile failure.
			b.customCache.DiscardAll(func(idx C.int) bool { return idx < 0 })
			C.glesAbandon()
		},
		Init: func() error {
			if rc := C.glesInit(); rc != 0 {
				return fmt.Errorf("glesInit failed: %d", rc)
			}
			return nil
		},
		// The names glesInit made are in the current context, so
		// deleting them is safe.
		Undo: func() { C.glesDestroy() },
		Refill: func() {
			if b.glyphBack != nil {
				b.glyphBack.recreateTextures()
			}
			if b.textSys != nil && b.textSys.Renderer() != nil {
				ctxloss.ReuploadAtlas(b.textSys.Renderer().Atlas())
			}
			b.InvalidatePipelineState()
		},
	})
	if err != nil {
		log.Printf("android: rebuild after EGL context loss: %v", err)
	}
}

// Render runs one frame: layout + draw + present.
func Render() {
	if androidBackend == nil || androidWindow == nil {
		return
	}
	androidWindow.FrameFn()
	if androidBackend.lost.Pending() {
		// A rebuild in SurfaceCreated failed: try again, and draw
		// only the background until it works, as every GL name is dead.
		androidBackend.rebuildLostContext()
		if androidBackend.lost.Pending() {
			// GLSurfaceView swaps after onDrawFrame either way, so the
			// buffer must still be cleared, or it shows undefined
			// contents. glesBeginFrame uses no program or buffer.
			r, g, bl, a := androidBackend.FrameBg(androidWindow)
			C.glesBeginFrame(
				C.float(r), C.float(g), C.float(bl), C.float(a),
			)
			return
		}
	}
	androidBackend.renderFrame(androidWindow)
}

// TouchInput dispatches a touch event with a unique finger
// identifier for multi-touch support. Phase constants:
// 0=began, 1=moved, 2=ended, 3=cancelled.
// identifier is int64 (not uint64) for gomobile compatibility.
func TouchInput(phase int, identifier int64, x, y float32) {
	var typ gui.EventType
	switch phase {
	case 0:
		typ = gui.EventTouchesBegan
	case 1:
		typ = gui.EventTouchesMoved
	case 2:
		typ = gui.EventTouchesEnded
	case 3:
		typ = gui.EventTouchesCancelled
	default:
		return
	}
	touchEvent(typ, uint64(identifier), x, y)
}

// TouchBegan dispatches a single-touch began event with id 0.
//
// Deprecated: use TouchInput for multi-touch support.
func TouchBegan(x, y float32) {
	touchEvent(gui.EventTouchesBegan, 0, x, y)
}

// TouchMoved dispatches a single-touch moved event with id 0.
//
// Deprecated: use TouchInput for multi-touch support.
func TouchMoved(x, y float32) {
	touchEvent(gui.EventTouchesMoved, 0, x, y)
}

// TouchEnded dispatches a single-touch ended event with id 0.
//
// Deprecated: use TouchInput for multi-touch support.
func TouchEnded(x, y float32) {
	touchEvent(gui.EventTouchesEnded, 0, x, y)
}

// Resize updates the viewport after a layout change.
func Resize(w, h int, scale float32) {
	if androidBackend == nil {
		return
	}
	androidBackend.ResizeWindow(androidWindow, w, h, scale)
}

// CleanUp does nothing (issue #1246). The Go window and the backend live
// as long as the app's process.
//
// Android can close the app's activity and open a new one while the
// process keeps running: after Back on Android 11 and earlier, after
// finish(), after a configuration change the manifest does not handle,
// or with "Don't keep activities". The new activity reuses the window,
// with its view and state, and SurfaceCreated rebuilds the GL resources
// for its EGL context. The old activity's GL objects are freed with its
// context, so nothing has to delete them.
//
// Deprecated: a host does not need to call anything when an activity
// ends. CleanUp used to destroy the window from onDestroy while the
// process kept running. The next activity then drew only the
// background, and a call that came late from the old GL thread could
// even destroy the new activity's backend.
func CleanUp() {}

// --- Shared initialization ---

func initBackend(w, h int32, scale float32) {
	rc := C.glesInit()
	if rc != 0 {
		panic(fmt.Sprintf("android: glesInit failed: %d", rc))
	}

	cfg := androidWindow.Config
	b := &Backend{
		FrameState: *framestate.New(
			int(pipeSolid), int(pipeGlyphTex), glesBridge{}),
		textures: newGLESTexCacheLRU(128, cfg.MaxTextureBytes),
		customCache: texcache.New[uint64, C.int](
			maxCustomPipelines,
			func(idx C.int) {
				// A cached compile failure holds a negative
				// idx with no pipeline behind it.
				if idx >= 0 {
					C.glesDeleteCustomPipeline(idx)
				}
			},
		),
		maxImageBytes:  cfg.MaxImageBytes,
		maxImagePixels: cfg.MaxImagePixels,
	}
	b.surfaces.SetRelease(b.deleteSurfaceTexture)
	b.channels.SetRelease(b.deleteChannels)
	gui.SetWindowRendersShaders(androidWindow, true)
	b.AllowedImageRoots = imgpath.NormalizeRoots(
		cfg.AllowedImageRoots)
	b.HandleResize(int32(w), int32(h), scale)

	// Initialize glyph text system with GLES backend.
	b.glyphBack = newGLESGlyphBackend(scale)
	textSys, err := glyph.NewTextSystem(b.glyphBack)
	if err != nil {
		panic(fmt.Sprintf("android: NewTextSystem: %v", err))
	}
	b.textSys = textSys

	// Load embedded icon font.
	if data := gui.IconFontData; len(data) > 0 {
		tmp, err := tempfont.WriteFixed("go_gui_feathericon.ttf", data)
		if err != nil {
			log.Printf("android: write icon font: %v", err)
		} else if err = textSys.AddFontFile(tmp); err != nil {
			log.Printf("android: load icon font: %v", err)
			_ = os.Remove(tmp)
		}
	}
	gui.LoadAppFonts(cacheFontRegistrar{textSys}, "android")

	// Set injected interfaces on gui Window.
	androidWindow.SetTextMeasurer(
		&textMeasurer{textSys: textSys})
	androidWindow.SetSvgParser(svg.New())
	androidWindow.SetClipboardFn(func(_ string) {})
	androidWindow.SetClipboardGetFn(func() string { return "" })
	androidWindow.SetNativePlatform(&nativePlatform{})

	androidBackend = b

	// Fire initial resize so w.WindowSize() returns the
	// correct dimensions when the view function runs.
	evt := gui.Event{
		Type:         gui.EventResized,
		WindowWidth:  int(w),
		WindowHeight: int(h),
	}
	androidWindow.EventFn(&evt)

	// The host GLSurfaceView owns the EGL swap, and SurfaceFlinger paces
	// it to the display, so VSyncOff cannot be honored.
	if androidWindow.Config.VSyncOff {
		androidWindow.DebugWindowVSync("VSyncOff requested but Android paces frames with GLSurfaceView")
	}

	if androidWindow.Config.OnInit != nil {
		androidWindow.Config.OnInit(androidWindow)
	}
}

// renderFrame clears the screen, draws the current layout, and
// flushes the GL pipeline.
func (b *Backend) renderFrame(w *gui.Window) {
	r, g, bl, a := b.FrameBg(w)

	C.glesBeginFrame(
		C.float(r), C.float(g), C.float(bl), C.float(a),
	)

	b.InvalidatePipelineState()
	b.SetPipeline(b.SolidPipe)

	w.Lock()
	// Layout snaps line widths to this scale, so a new one makes the
	// layout stale (#1436). The surface callback gives the scale with no
	// check, and a NaN never equals itself: it would redraw forever.
	if b.DPIScale > 0 && w.BackingScale != b.DPIScale {
		w.BackingScale = b.DPIScale
		w.InvalidateLayout()
	}
	b.renderersDraw(w)
	w.Unlock()

	// Flush queued text.
	b.FlushText(b.textSys)

	C.glesEndFrame()
}

// Destroy releases all backend resources.
func (b *Backend) Destroy() {
	b.textures.DestroyAll()
	b.surfaces.Clear()
	b.channels.Clear()
	b.customCache.DestroyAll()
	if b.glyphBack != nil {
		b.glyphBack.destroy()
	}
	if b.textSys != nil {
		b.textSys.Free()
	}
	C.glesDestroy()
}

// --- OpenURI bridge ---

var (
	pendingURIMu sync.Mutex
	pendingURI   string
)

// setPendingURI stores a URI for Kotlin to pick up.
func setPendingURI(uri string) {
	pendingURIMu.Lock()
	pendingURI = uri
	pendingURIMu.Unlock()
}

// PendingURI returns and clears the pending URI. Kotlin polls
// this each frame and opens via Intent.ACTION_VIEW.
func PendingURI() string {
	pendingURIMu.Lock()
	uri := pendingURI
	pendingURI = ""
	pendingURIMu.Unlock()
	return uri
}

// --- IME bridge ---

// Pending IME actions for the Kotlin bridge to pick up.
const (
	pendingIMENone int32 = iota
	pendingIMEShow
	pendingIMEHide
)

var (
	pendingIMEMu     sync.Mutex
	pendingIMEAction int32 // pendingIMENone, pendingIMEShow, pendingIMEHide
	pendingIMERectX  int32
	pendingIMERectY  int32
	pendingIMERectW  int32
	pendingIMERectH  int32
	// pendingIMEKind and pendingIMESecure describe the keyboard the
	// next show asks for. Unlike the action they are not cleared on
	// read: onCreateInputConnection may read them again at any time.
	pendingIMEKind   gui.KeyboardKind
	pendingIMESecure bool
)

// setPendingIMEKeyboard records the keyboard kind for Kotlin.
func setPendingIMEKeyboard(kind gui.KeyboardKind, secure bool) {
	pendingIMEMu.Lock()
	pendingIMEKind = kind
	pendingIMESecure = secure
	pendingIMEMu.Unlock()
}

// PendingIMEKeyboardKind returns the gui.KeyboardKind of the focused
// field, as an int32 for gomobile: 0=text, 1=number, 2=decimal,
// 3=phone, 4=email, 5=url, 6=none. The Kotlin bridge maps it to an
// android.text.InputType class in onCreateInputConnection.
func PendingIMEKeyboardKind() int32 {
	pendingIMEMu.Lock()
	k := pendingIMEKind
	pendingIMEMu.Unlock()
	return int32(k)
}

// PendingIMEKeyboardSecure reports whether the focused field is a
// password field, so the bridge can add TYPE_TEXT_VARIATION_PASSWORD
// and turn off suggestions.
func PendingIMEKeyboardSecure() bool {
	pendingIMEMu.Lock()
	s := pendingIMESecure
	pendingIMEMu.Unlock()
	return s
}

// SoftKeyboardInset is called from Kotlin with the height, in logical
// pixels, that the soft keyboard covers at the bottom of the view, 0
// when it is down. Measure it against where the view ends, not by
// subtracting the navigation bar: on Android 15 the view reaches under
// the bar. Call it on the GL thread (queueEvent), like TouchInput. The
// gui side clamps the value.
func SoftKeyboardInset(h float32) {
	if androidWindow == nil {
		return
	}
	evt := gui.Event{Type: gui.EventSoftKeyboard, SoftKeyboardInset: h}
	androidWindow.EventFn(&evt)
}

// SafeAreaInsets is called from Kotlin with the space, in logical
// pixels, that the system bars and the display cutout cover along each
// edge of the view, without the soft keyboard (issue #1171). It feeds
// Window.SafeAreaPadding. A host that never calls it leaves the safe
// area at zero. Call it on the GL thread (queueEvent), like
// SoftKeyboardInset. The gui side clamps the values and ignores a
// repeat.
//
// A report that arrives before the window exists is kept and applied
// by the next Start, which runs on the GL thread too: the host sends a
// value only when it changes, so a dropped first report would never
// come back.
func SafeAreaInsets(top, right, bottom, left float32) {
	lastSafeArea = [4]float32{top, right, bottom, left}
	haveSafeArea = true
	replaySafeArea()
}

// lastSafeArea is the host's last SafeAreaInsets report, in the order
// top, right, bottom, left. GL thread only.
var (
	lastSafeArea [4]float32
	haveSafeArea bool
)

// replaySafeArea hands the last report to the current window, if both
// exist. GL thread only.
func replaySafeArea() {
	if !haveSafeArea || androidWindow == nil {
		return
	}
	a := lastSafeArea
	gui.DispatchSafeArea(androidWindow, a[0], a[1], a[2], a[3])
}

// setPendingIMEAction sets the IME action for Kotlin to pick up.
func setPendingIMEAction(action int32) {
	pendingIMEMu.Lock()
	pendingIMEAction = action
	pendingIMEMu.Unlock()
}

// setPendingIMERect sets the cursor rect for Kotlin.
func setPendingIMERect(x, y, w, h int32) {
	pendingIMEMu.Lock()
	pendingIMERectX = x
	pendingIMERectY = y
	pendingIMERectW = w
	pendingIMERectH = h
	pendingIMEMu.Unlock()
}

// PendingIMEAction returns and clears the pending IME action:
// pendingIMENone, pendingIMEShow (show keyboard) or pendingIMEHide
// (hide keyboard).
func PendingIMEAction() int32 {
	pendingIMEMu.Lock()
	a := pendingIMEAction
	pendingIMEAction = pendingIMENone
	pendingIMEMu.Unlock()
	return a
}

// PendingIMERectX returns the IME cursor rect X coordinate.
func PendingIMERectX() int32 {
	pendingIMEMu.Lock()
	v := pendingIMERectX
	pendingIMEMu.Unlock()
	return v
}

// PendingIMERectY returns the IME cursor rect Y coordinate.
func PendingIMERectY() int32 {
	pendingIMEMu.Lock()
	v := pendingIMERectY
	pendingIMEMu.Unlock()
	return v
}

// PendingIMERectW returns the IME cursor rect width.
func PendingIMERectW() int32 {
	pendingIMEMu.Lock()
	v := pendingIMERectW
	pendingIMEMu.Unlock()
	return v
}

// PendingIMERectH returns the IME cursor rect height.
func PendingIMERectH() int32 {
	pendingIMEMu.Lock()
	v := pendingIMERectH
	pendingIMEMu.Unlock()
	return v
}

// IMEComposition is called from Kotlin with preedit text.
func IMEComposition(text string, cursor, selLen int64) {
	imeComposition(text, int32(cursor), int32(selLen))
}

// IMECommit is called from Kotlin when text is committed.
func IMECommit(text string) {
	imeCommit(text)
}

// IMEDeleteSurrounding is called from Kotlin for an InputConnection range
// deletion. Lengths are UTF-16 code units unless inCodePoints is true.
func IMEDeleteSurrounding(before, after int64, inCodePoints bool) {
	imeDeleteSurrounding(before, after, inCodePoints)
}

// --- Notification bridge ---

var (
	pendingNotifMu    sync.Mutex
	pendingNotifTitle string
	pendingNotifBody  string
	notifResultCh     = make(chan gui.NativeNotificationResult, 1)
)

// setPendingNotification queues a notification for Kotlin and
// blocks until the result is reported back or timeout expires.
func setPendingNotification(title, body string) gui.NativeNotificationResult {
	pendingNotifMu.Lock()
	pendingNotifTitle = title
	pendingNotifBody = body
	pendingNotifMu.Unlock()

	select {
	case r := <-notifResultCh:
		return r
	case <-time.After(10 * time.Second):
		return gui.NativeNotificationResult{
			Status:       gui.NotificationError,
			ErrorCode:    "timeout",
			ErrorMessage: "notification result not received",
		}
	}
}

// PendingNotificationTitle returns and clears the pending
// notification title. Empty string means no pending notification.
func PendingNotificationTitle() string {
	pendingNotifMu.Lock()
	t := pendingNotifTitle
	pendingNotifTitle = ""
	pendingNotifMu.Unlock()
	return t
}

// PendingNotificationBody returns the pending notification body.
func PendingNotificationBody() string {
	pendingNotifMu.Lock()
	b := pendingNotifBody
	pendingNotifBody = ""
	pendingNotifMu.Unlock()
	return b
}

// NotificationResult is called from Kotlin to report the
// notification outcome. Status: 0=OK, 1=denied, 2=error.
func NotificationResult(status int64, errCode, errMsg string) {
	r := gui.NativeNotificationResult{
		Status:       gui.NativeNotificationStatus(status),
		ErrorCode:    errCode,
		ErrorMessage: errMsg,
	}
	select {
	case notifResultCh <- r:
	default:
	}
}
