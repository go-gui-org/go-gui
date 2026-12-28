package gui

// Character constants used in event handling.
const (
	charBSP    = 0x08 // backspace
	charDel    = 0x7F // delete
	charSpace  = 0x20
	charEscape = 0x1B
	charLF     = 0x0A
	charCR     = 0x0D
	charCmdA   = 0x61
	charCmdC   = 0x63
	charCmdV   = 0x76
	charCmdX   = 0x78
	charCmdZ   = 0x7A
	charCtrlA  = 0x01
	charCtrlC  = 0x03
	charCtrlV  = 0x16
	charCtrlX  = 0x18
	charCtrlZ  = 0x1A
)

const reservedDialogID = "___dialog_reserved_do_not_use___"

// EventType identifies the kind of input event.
type EventType uint8

// EventType values.
const (
	EventInvalid EventType = iota
	EventKeyDown
	EventKeyUp
	EventChar
	EventMouseDown
	EventMouseUp
	EventMouseScroll
	EventMouseMove
	EventMouseEnter
	EventMouseLeave
	EventTouchesBegan
	EventTouchesMoved
	EventTouchesEnded
	EventTouchesCancelled
	EventResized
	// EventIconified, EventRestored, EventSuspended and EventResumed
	// are reserved: no backend sends them. For a minimized window or
	// an app in the background, use EventVisibilityChanged.
	EventIconified
	EventRestored
	EventFocused
	EventUnfocused
	EventSuspended
	EventResumed
	EventQuitRequested
	EventClipboardPasted
	EventFileDropped
	EventIMEComposition
	EventGesture     // gesture recognized from touch input
	EventScrollBegan // trackpad finger touch (zero-delta phase begin)
	// EventSoftKeyboard reports that the OS soft keyboard covers a
	// new height of the window: Event.SoftKeyboardInset carries it,
	// 0 when the keyboard went down (issue #770).
	EventSoftKeyboard
	// EventVisibilityChanged reports that the window went from shown
	// to not shown, or back (issue #1170). Shown means
	// Window.IsVisible() && !Window.IsOccluded(); read the two getters
	// for the new state. One event per change: a Hide that the OS also
	// reports as an occlusion still sends one. It reaches
	// Window.OnEvent, also while the window has no focus.
	EventVisibilityChanged
	// EventScreensChanged reports that the result of Window.Screens
	// changed: a monitor was added, removed, moved or rescaled, or a
	// work area changed. A window that moves to another monitor sends
	// nothing. The event carries no data: read Window.Screens. It
	// reaches Window.OnEvent, also while the window has no focus. On
	// X11 under a bare window manager with several monitors, a new
	// panel that changes no root window property sends nothing.
	EventScreensChanged
)

// MouseButton identifies which mouse button was pressed/released.
type MouseButton uint16

// MouseButton values.
const (
	MouseLeft    MouseButton = 0
	MouseRight   MouseButton = 1
	MouseMiddle  MouseButton = 2
	MouseInvalid MouseButton = 256
)

// MouseCursor represents the shape of the mouse cursor.
type MouseCursor uint8

// MouseCursor values.
const (
	CursorDefault MouseCursor = iota
	CursorArrow
	CursorIBeam
	CursorCrosshair
	CursorPointingHand
	CursorResizeEW
	CursorResizeNS
	CursorResizeNWSE
	CursorResizeNESW
	CursorResizeAll
	CursorNotAllowed
	// CursorGrab is the open hand over a draggable surface.
	// CursorGrabbing is the closed hand while the drag runs.
	// Appended, never inserted: backends index tables by value.
	CursorGrab
	CursorGrabbing
)

// Modifier is a bitmask of keyboard/mouse modifier flags.
type Modifier uint32

// Modifier values.
// exportaudit:keep — one member of a public enum; the set ships whole.
const (
	ModNone  Modifier = 0
	ModShift Modifier = 1
	ModCtrl  Modifier = 2
	ModAlt   Modifier = 4
	ModSuper Modifier = 8
	// ModAltGr is set while ISO level 3 is active: AltGr on layouts
	// that type extra characters with it. It is not Ctrl+Alt.
	ModAltGr Modifier = 0x10
	ModLMB   Modifier = 0x100
	ModRMB   Modifier = 0x200
	ModMMB   Modifier = 0x400

	ModCtrlShift    Modifier = ModCtrl | ModShift
	ModCtrlAlt      Modifier = ModCtrl | ModAlt
	ModCtrlAltShift Modifier = ModCtrl | ModAlt | ModShift
	ModCtrlSuper    Modifier = ModCtrl | ModSuper
	ModAltShift     Modifier = ModAlt | ModShift
	ModAltSuper     Modifier = ModAlt | ModSuper
	ModSuperShift   Modifier = ModSuper | ModShift
)

// Has checks if the modifier bitmask contains the given flag.
func (m Modifier) Has(mod Modifier) bool {
	return m&mod == mod
}

// HasAny checks if the modifier bitmask contains any of the
// given flags.
func (m Modifier) HasAny(mods ...Modifier) bool {
	for _, mod := range mods {
		if m&mod == mod {
			return true
		}
	}
	return false
}

// KeyCode identifies a keyboard key.
type KeyCode uint16

// KeyCode values. A printable ASCII key's value is its character code.
// exportaudit:keep — one member of a public enum; the set ships whole.
const (
	KeyInvalid      KeyCode = 0
	KeySpace        KeyCode = 32
	KeyExclamation  KeyCode = 33
	KeyQuotation    KeyCode = 34
	KeyNumberSign   KeyCode = 35
	KeyDollar       KeyCode = 36
	KeyPercent      KeyCode = 37
	KeyAmpersand    KeyCode = 38
	KeyApostrophe   KeyCode = 39
	KeyLeftParen    KeyCode = 40
	KeyRightParen   KeyCode = 41
	KeyAsterisk     KeyCode = 42
	KeyPlus         KeyCode = 43
	KeyComma        KeyCode = 44
	KeyMinus        KeyCode = 45
	KeyPeriod       KeyCode = 46
	KeySlash        KeyCode = 47
	Key0            KeyCode = 48
	Key1            KeyCode = 49
	Key2            KeyCode = 50
	Key3            KeyCode = 51
	Key4            KeyCode = 52
	Key5            KeyCode = 53
	Key6            KeyCode = 54
	Key7            KeyCode = 55
	Key8            KeyCode = 56
	Key9            KeyCode = 57
	KeyColon        KeyCode = 58
	KeySemicolon    KeyCode = 59
	KeyLess         KeyCode = 60
	KeyEqual        KeyCode = 61
	KeyGreater      KeyCode = 62
	KeyQuestion     KeyCode = 63
	KeyAt           KeyCode = 64
	KeyA            KeyCode = 65
	KeyB            KeyCode = 66
	KeyC            KeyCode = 67
	KeyD            KeyCode = 68
	KeyE            KeyCode = 69
	KeyF            KeyCode = 70
	KeyG            KeyCode = 71
	KeyH            KeyCode = 72
	KeyI            KeyCode = 73
	KeyJ            KeyCode = 74
	KeyK            KeyCode = 75
	KeyL            KeyCode = 76
	KeyM            KeyCode = 77
	KeyN            KeyCode = 78
	KeyO            KeyCode = 79
	KeyP            KeyCode = 80
	KeyQ            KeyCode = 81
	KeyR            KeyCode = 82
	KeyS            KeyCode = 83
	KeyT            KeyCode = 84
	KeyU            KeyCode = 85
	KeyV            KeyCode = 86
	KeyW            KeyCode = 87
	KeyX            KeyCode = 88
	KeyY            KeyCode = 89
	KeyZ            KeyCode = 90
	KeyLeftBracket  KeyCode = 91
	KeyBackslash    KeyCode = 92
	KeyRightBracket KeyCode = 93
	KeyCircumflex   KeyCode = 94
	KeyUnderscore   KeyCode = 95
	KeyGraveAccent  KeyCode = 96
	KeyLeftBrace    KeyCode = 123
	KeyBar          KeyCode = 124
	KeyRightBrace   KeyCode = 125
	KeyTilde        KeyCode = 126
	KeyWorld1       KeyCode = 161
	KeyWorld2       KeyCode = 162
	KeyEscape       KeyCode = 256
	KeyEnter        KeyCode = 257
	KeyTab          KeyCode = 258
	KeyBackspace    KeyCode = 259
	KeyInsert       KeyCode = 260
	KeyDelete       KeyCode = 261
	KeyRight        KeyCode = 262
	KeyLeft         KeyCode = 263
	KeyDown         KeyCode = 264
	KeyUp           KeyCode = 265
	KeyPageUp       KeyCode = 266
	KeyPageDown     KeyCode = 267
	KeyHome         KeyCode = 268
	KeyEnd          KeyCode = 269
	KeyCapsLock     KeyCode = 280
	KeyScrollLock   KeyCode = 281
	KeyNumLock      KeyCode = 282
	KeyPrintScreen  KeyCode = 283
	KeyPause        KeyCode = 284
	KeyF1           KeyCode = 290
	KeyF2           KeyCode = 291
	KeyF3           KeyCode = 292
	KeyF4           KeyCode = 293
	KeyF5           KeyCode = 294
	KeyF6           KeyCode = 295
	KeyF7           KeyCode = 296
	KeyF8           KeyCode = 297
	KeyF9           KeyCode = 298
	KeyF10          KeyCode = 299
	KeyF11          KeyCode = 300
	KeyF12          KeyCode = 301
	KeyF13          KeyCode = 302
	KeyF14          KeyCode = 303
	KeyF15          KeyCode = 304
	KeyF16          KeyCode = 305
	KeyF17          KeyCode = 306
	KeyF18          KeyCode = 307
	KeyF19          KeyCode = 308
	KeyF20          KeyCode = 309
	KeyF21          KeyCode = 310
	KeyF22          KeyCode = 311
	KeyF23          KeyCode = 312
	KeyF24          KeyCode = 313
	KeyF25          KeyCode = 314
	KeyKP0          KeyCode = 320
	KeyKP1          KeyCode = 321
	KeyKP2          KeyCode = 322
	KeyKP3          KeyCode = 323
	KeyKP4          KeyCode = 324
	KeyKP5          KeyCode = 325
	KeyKP6          KeyCode = 326
	KeyKP7          KeyCode = 327
	KeyKP8          KeyCode = 328
	KeyKP9          KeyCode = 329
	KeyKPDecimal    KeyCode = 330
	KeyKPDivide     KeyCode = 331
	KeyKPMultiply   KeyCode = 332
	KeyKPSubtract   KeyCode = 333
	KeyKPAdd        KeyCode = 334
	KeyKPEnter      KeyCode = 335
	KeyKPEqual      KeyCode = 336
	KeyLeftShift    KeyCode = 340
	KeyLeftControl  KeyCode = 341
	KeyLeftAlt      KeyCode = 342
	KeyLeftSuper    KeyCode = 343
	KeyRightShift   KeyCode = 344
	KeyRightControl KeyCode = 345
	KeyRightAlt     KeyCode = 346
	KeyRightSuper   KeyCode = 347
	KeyMenu         KeyCode = 348
)

// GestureType identifies a recognized gesture from touch input.
// exportaudit:keep — collides with the gestureState's gestureType field
type GestureType uint8

// GestureType values.
const (
	GestureNone      GestureType = iota
	GestureTap                   // single finger tap
	GestureDoubleTap             // two taps in quick succession
	GestureLongPress             // finger held without movement
	GesturePan                   // single finger drag
	GestureSwipe                 // fast pan ending with high velocity
	GesturePinch                 // two-finger spread/squeeze
	GestureRotate                // two-finger twist
)

// GesturePhase tracks the lifecycle of a continuous gesture.
// Exported so app code can name the type of Event.GesturePhase.
// The lowercase spelling stays as an alias for internal code.
// exportaudit:keep — public enum for app and consumer code.
type GesturePhase uint8

// gesturePhase is an alias for GesturePhase for internal code.
type gesturePhase = GesturePhase

// GesturePhase values.
// exportaudit:keep — one member of a public enum; the set ships whole.
const (
	GesturePhaseBegan     GesturePhase = iota // first recognition
	GesturePhaseChanged                       // ongoing update
	GesturePhaseEnded                         // final event
	GesturePhaseCancelled                     // cancelled
)

// Lowercase aliases for internal code.
const (
	gesturePhaseBegan     = GesturePhaseBegan
	gesturePhaseEnded     = GesturePhaseEnded
	gesturePhaseCancelled = GesturePhaseCancelled
)

// TouchToolType identifies the input device type for touch events.
// Exported so app code can name the type of TouchPoint.ToolType.
// exportaudit:keep — public enum for app and consumer code.
type TouchToolType uint8

// TouchToolType values.
// exportaudit:keep — one member of a public enum; the set ships whole.
const (
	TouchToolUnknown TouchToolType = iota
	TouchToolFinger
	TouchToolStylus
	TouchToolMouse
	TouchToolEraser
	TouchToolPalm
)

// TouchPoint holds data for a single touch event point.
type TouchPoint struct {
	Identifier uint64
	PosX       float32
	PosY       float32
	ToolType   TouchToolType
	Changed    bool
}

// Event holds input event data.
//
// CharCode carries only the FIRST rune of the typed text. An IME
// commit routinely delivers several runes in one event (CJK), and the
// full string lives only in IMEText — read IMEText whenever the text
// may come from an input method.
//
// IMEStart and IMELength delimit the selected clause within IMEText, in
// characters. They are an absolute range, not a caret plus a length:
// IMEStart is where the clause begins, which a backend must not assume
// is the insertion point. IMELength == 0 means no clause is selected,
// and IMEStart is then whatever the platform calls the cursor.
//
// IMEDeleteCount, on a KeyBackspace or KeyDelete key-down, is a deletion
// an input method asked for (Android deleteSurroundingText): that many
// units before (Backspace) or after (Delete) the selection, which itself
// stays. The units are UTF-16 code units, or code points when
// IMEDeleteInCodePoints is set; one emoji is two of the first and one of
// the second. 0 means an ordinary key press, which deletes the selection
// or one character. A handler that ignores the count deletes one.
type Event struct {
	IMEText    string
	FilePath   string
	Touches    [8]TouchPoint
	FrameCount uint64
	NumTouches int
	// ClickCount numbers a pointer press within a run of quick presses:
	// 1 for a single click, 2 for a double-click, 3 for a triple-click,
	// and so on without limit. It is 0 on every other event, and on a
	// keyboard or assistive activation.
	//
	// A run continues while the button is the same, the gap is at most
	// 500 ms and the pointer has moved at most 4 px (30 px for a touch).
	// A backend that reports the system's own count (macOS, web) wins
	// over that rule, so the user's settings apply there.
	//
	// The count belongs to the window and a position, not to a widget. A
	// handler that covers several targets, such as rows or cells, must
	// also check that both presses hit the same one, and with PressSeq
	// that no other press came between them.
	//
	// A nonzero value on a press is taken as the backend's count. A
	// caller of EventFn that sends one Event twice must reset it, so use
	// a new Event for each press.
	ClickCount int
	// PressSeq numbers the window's pointer presses that reach dispatch:
	// 1, 2, 3 and so on, whatever their button, place or target. It is 0
	// wherever ClickCount is. The core always sets it.
	//
	// A handler that remembers a press compares the numbers to know that
	// the next press it sees came directly after. A double-click on one
	// item is:
	//
	//	ev.ClickCount >= 2 && ev.PressSeq == lastSeq+1 && item == lastItem
	PressSeq       uint64
	WindowWidth    int
	WindowHeight   int
	GestureTouches int // touch count for this gesture
	WindowID       uint32
	MouseX         float32
	MouseY         float32
	MouseDX        float32
	MouseDY        float32
	// ScrollX and ScrollY carry scroll distance in LINES OF TEXT, which
	// a scroll container turns into pixels with Theme.ScrollMultiplier.
	// For a discrete mouse wheel (ScrollPrecise false) every backend
	// converts its native notch representation to the platform's
	// lines-per-notch, so one notch reports ~3 on all of them. A
	// precise/trackpad delta (ScrollPrecise true) is fractional lines: a
	// backend that gets points of finger travel converts them at 0.075
	// lines per point (macOS, Wayland), so under the default multiplier
	// a trackpad moves 1.5 px per point. The web backend keeps its one
	// ratio for every pixel delta, 17.7 CSS px a line (about 1.13 px per
	// px), so a web trackpad moves as far as it did before #1386 marked
	// it precise. Consumers that care about the
	// difference — a terminal grid scrolling whole rows, say — branch on
	// ScrollPrecise: a wheel arrives in whole notches, a trackpad in
	// small steps. A touch pan is not a scroll event; it moves the
	// content by the finger's distance (#1110).
	ScrollX   float32
	ScrollY   float32
	Modifiers Modifier
	// TypedModifiers, on a key down or up, is Modifiers without those the
	// key's translation used up: Shift for Shift+7 typing "/" on a German
	// layout. It goes with TypedKey; see docs/specs/keyboard-layouts.md.
	TypedModifiers  Modifier
	CharCode        uint32
	IMEStart        int32
	IMELength       int32
	IMEDeleteCount  int32
	GestureDX       float32 // pan/swipe delta from previous
	GestureDY       float32
	VelocityX       float32 // px/s at gesture end
	VelocityY       float32
	PinchScale      float32 // cumulative scale (1.0 = unchanged)
	GestureRotation float32 // cumulative radians
	CentroidX       float32 // center of active touches
	CentroidY       float32
	KeyCode         KeyCode
	// TypedKey, on a key down or up, is the key the press produced with
	// Shift, AltGr and NumLock applied: KeySlash for Shift+7 on a German
	// layout, while KeyCode stays Key7. It equals KeyCode when the press
	// produced the same key (Shift+A is KeyA) or one with no KeyCode.
	// A shortcut matches it with TypedModifiers when no shortcut matches
	// KeyCode with Modifiers. KeyInvalid on backends that do not set it.
	TypedKey     KeyCode
	MouseButton  MouseButton
	Type         EventType
	GestureType  GestureType
	GesturePhase GesturePhase
	KeyRepeat    bool
	IsHandled    bool
	// IMEDeleteInCodePoints sets the unit of IMEDeleteCount.
	IMEDeleteInCodePoints bool
	// dragPanReplay marks a tap replay synthesized by the
	// drag-to-scroll release path (issue #783). The replay runs
	// the press through normal dispatch, but the DragScroll
	// container must not claim its own replay, so the
	// pre-order intercept skips events carrying this mark.
	dragPanReplay bool
	// fromTouch marks a mouse event that the gesture layer made from
	// a touch (synthMouse). It travels with a copy of the event, so a
	// tap that a DragScroll container replays keeps it.
	fromTouch bool
	// a11yPress marks the press an assistive technology's activate
	// action synthesizes (a11yActionCallback). No pointer is involved:
	// MouseButton reads MouseLeft only because that is its zero value,
	// and MouseX/MouseY are 0, not where anyone pointed. A handler that
	// places something at the pointer or takes a mouse lock checks this.
	a11yPress bool
	// panMoved reports the touch-pan fallback scrolled a container on
	// one of the move's axes (panScrollFallback).
	panMoved bool
	// ScrollPrecise is true for high-res / trackpad scroll deltas
	// (already carrying OS momentum). False for discrete mouse-wheel
	// notches, which the gui side eases via scrollSmoothAnimation.
	ScrollPrecise bool

	// SoftKeyboardInset is the logical-pixel height of the window the
	// soft keyboard covers, set on EventSoftKeyboard. Read it through
	// Window.SoftKeyboardInset, which clamps it.
	SoftKeyboardInset float32
}
