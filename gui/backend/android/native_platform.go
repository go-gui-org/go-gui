//go:build android

package android

import (
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/filedialog"
	"github.com/go-gui-org/go-gui/gui/backend/printdialog"
	"github.com/go-gui-org/go-gui/gui/backend/spellcheck"
)

// androidTrayIDs hands out unique positive tray IDs. Android has no
// tray; the no-op still reports success, so handles must stay distinct.
var androidTrayIDs atomic.Int64

// nativePlatform implements gui.NativePlatform for Android.
type nativePlatform struct{}

// maxOpenURILen caps the raw URI length, mirroring nativehost's
// limit for the desktop backends.
const maxOpenURILen = 8192

func (n *nativePlatform) OpenURI(uri string) error {
	if len(uri) > maxOpenURILen {
		return fmt.Errorf("URI too long: %d bytes (max %d)",
			len(uri), maxOpenURILen)
	}
	u, err := url.Parse(uri)
	if err != nil {
		return fmt.Errorf("invalid URI: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https", "mailto":
	default:
		return fmt.Errorf("unsupported URI scheme: %q",
			u.Scheme)
	}
	setPendingURI(uri)
	return nil
}

func (n *nativePlatform) ShowOpenDialog(title, startDir string, extensions []string, allowMultiple bool) gui.PlatformDialogResult {
	return filedialog.ShowOpenDialog(title, startDir, extensions, allowMultiple)
}

func (n *nativePlatform) ShowSaveDialog(title, startDir, defaultName, defaultExt string, extensions []string, confirmOverwrite bool) gui.PlatformDialogResult {
	return filedialog.ShowSaveDialog(title, startDir, defaultName, defaultExt, extensions, confirmOverwrite)
}

func (n *nativePlatform) ShowFolderDialog(title, startDir string) gui.PlatformDialogResult {
	return filedialog.ShowFolderDialog(title, startDir)
}

func (n *nativePlatform) ShowMessageDialog(title, body string, level gui.NativeAlertLevel) gui.NativeAlertResult {
	return filedialog.ShowMessageDialog(title, body, level)
}

func (n *nativePlatform) ShowConfirmDialog(title, body string, level gui.NativeAlertLevel) gui.NativeAlertResult {
	return filedialog.ShowConfirmDialog(title, body, level)
}

func (n *nativePlatform) ShowSaveDiscardDialog(title, body string, level gui.NativeAlertLevel) gui.NativeAlertResult {
	return filedialog.ShowSaveDiscardDialog(title, body, level)
}

func (n *nativePlatform) SendNotification(title, body string) gui.NativeNotificationResult {
	return setPendingNotification(title, body)
}

func (n *nativePlatform) ShowPrintDialog(cfg gui.NativePrintParams) gui.PrintRunResult {
	return printdialog.ShowPrintDialog(cfg)
}

// SettingsLoad and SettingsSave implement gui's optional settings hook.
// Without them gui would use os.UserConfigDir, which fails on Android
// because an app process has no HOME.
func (n *nativePlatform) SettingsLoad(appID string) ([]byte, error) {
	return settingsStore.Load(appID)
}

func (n *nativePlatform) SettingsSave(appID string, data []byte) error {
	return settingsStore.Save(appID, data)
}

// The settings hook in gui is unexported and found by a type assertion,
// so a changed method set here would silently drop Android back to the
// file store, which fails there. This assertion makes that a compile
// error.
var _ interface {
	SettingsLoad(appID string) ([]byte, error)
	SettingsSave(appID string, data []byte) error
} = (*nativePlatform)(nil)

func (n *nativePlatform) BookmarkLoadAll(_ string) []gui.BookmarkEntry { return nil }
func (n *nativePlatform) BookmarkPersist(_, _ string, _ []byte)        {}
func (n *nativePlatform) BookmarkStopAccess(_ []byte)                  {}

func (n *nativePlatform) A11yInit(cb func(action, index int)) { initA11y(cb) }
func (n *nativePlatform) A11ySync(nodes []gui.A11yNode, count, focusedIdx int) {
	syncA11y(nodes, count, focusedIdx)
}
func (n *nativePlatform) A11yDestroy()             { destroyA11y() }
func (n *nativePlatform) A11yAnnounce(text string) { setA11yAnnounce(text) }

// IMEStart and IMEStop do nothing here: the gui side follows IMEStart
// with ShowSoftKeyboard and precedes IMEStop with HideSoftKeyboard,
// which carry the keyboard kind the Kotlin bridge needs (issue #770).
// The InputConnection itself stays attached to the GL view.
func (n *nativePlatform) IMEStart() {}
func (n *nativePlatform) IMEStop()  {}

// ShowSoftKeyboard queues a show with the field's keyboard kind.
// KeyboardNone queues a hide instead: the field keeps focus and the
// InputConnection, so a hardware keyboard still types into it.
func (n *nativePlatform) ShowSoftKeyboard(kind gui.KeyboardKind, secure bool) {
	// Recorded for KeyboardNone too: onCreateInputConnection can run
	// for a hardware keyboard, and it must see this field's secure
	// flag, not the last shown field's.
	setPendingIMEKeyboard(kind, secure)
	if kind == gui.KeyboardNone {
		setPendingIMEAction(pendingIMEHide)
		return
	}
	setPendingIMEAction(pendingIMEShow)
}

func (n *nativePlatform) HideSoftKeyboard() { setPendingIMEAction(pendingIMEHide) }
func (n *nativePlatform) IMESetRect(x, y, w, h int32) {
	setPendingIMERect(x, y, w, h)
}
func (n *nativePlatform) TitlebarDark(_ bool) {}
func (n *nativePlatform) SpellCheck(text string) []gui.SpellRange {
	// Cap mirrors nativehost: pathological input must not reach
	// the spell engine uncapped.
	return spellcheck.Check(truncateUTF8(text, maxSpellTextLen))
}

func (n *nativePlatform) SetWindowVibrancy(_ gui.VibrancyMaterial) {}

func (n *nativePlatform) SetWindowOpacity(_ float32) {}

// No window manager to hand a move or resize gesture to.
func (n *nativePlatform) StartWindowDrag()                   {}
func (n *nativePlatform) StartWindowResize(_ gui.WindowEdge) {}

// No window manager to show or hide a window with on Android.
func (n *nativePlatform) ShowWindow() {}
func (n *nativePlatform) HideWindow() {}

// CanHideWindow tells gui that Hide cannot take the window off the
// screen, so Window.IsVisible stays true (issue #1170).
func (n *nativePlatform) CanHideWindow() bool { return false }

// No window to place on Android, only fullscreen (fullscreen.go).
func (n *nativePlatform) MinimizeWindow()                  {}
func (n *nativePlatform) MaximizeWindow()                  {}
func (n *nativePlatform) RestoreWindow()                   {}
func (n *nativePlatform) ResizeWindow(_, _ int)            {}
func (n *nativePlatform) MoveWindow(_, _ int)              {}
func (n *nativePlatform) WindowPosition() (int, int, bool) { return 0, 0, false }

// No monitor or frame to report here.
func (n *nativePlatform) WindowScreen() (gui.Screen, bool) { return gui.Screen{}, false }
func (n *nativePlatform) WindowScreens() []gui.Screen      { return nil }
func (n *nativePlatform) WindowFrameInsets() (gui.Insets, bool) {
	return gui.Insets{}, false
}

func (n *nativePlatform) SpellSuggest(text string, s, l int) []string {
	// Bounds handling mirrors nativehost.SpellSuggest so the spell
	// engine never sees out-of-range offsets.
	text = truncateUTF8(text, maxSpellTextLen)
	if s < 0 {
		s = 0
	}
	if s >= len(text) {
		return nil
	}
	// Written as a subtraction, not s+l: the sum overflows for a
	// hostile l near math.MaxInt and the bound check would pass.
	if l <= 0 || l > len(text)-s {
		l = len(text) - s
	}
	return spellcheck.Suggest(text, s, l)
}
func (n *nativePlatform) SpellLearn(word string) {
	spellcheck.Learn(truncateUTF8(word, maxSpellWordLen))
}

// maxSpellTextLen and maxSpellWordLen mirror nativehost's caps so
// pathological input cannot blow up the spell engine's allocations.
const (
	maxSpellTextLen = 64 << 10
	maxSpellWordLen = 256
)

// truncateUTF8 caps s at max bytes on a rune boundary, so the
// result stays valid UTF-8. A naive s[:max] can split a multi-byte
// rune and hand broken UTF-8 to the spell engine.
func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	end := max
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

// Native menubar — no-op on Android.
func (n *nativePlatform) SetNativeMenubar(_ gui.NativeMenubarCfg, _ func(string)) {}
func (n *nativePlatform) ClearNativeMenubar()                                     {}

// System tray — no-op on Android. Reports success with a unique
// handle so App bookkeeping stays consistent.
func (n *nativePlatform) CreateSystemTray(_ gui.SystemTrayCfg, _ func(string)) (int, error) {
	return int(androidTrayIDs.Add(1)), nil
}
func (n *nativePlatform) UpdateSystemTray(_ int, _ gui.SystemTrayCfg) {}
func (n *nativePlatform) RemoveSystemTray(_ int)                      {}

// --- Sound ---

// Beep is a no-op: this platform routes alerts through its own
// notification framework rather than an app-triggered system sound.
func (n *nativePlatform) Beep() {}

func (n *nativePlatform) BeepAvailable() bool { return false }
