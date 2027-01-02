//go:build windows && !js

package gl

import (
	"bytes"
	"sync"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/hicon"
)

var (
	pLoadImageW       = user32.NewProc("LoadImageW")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")

	exeClassIconsOnce sync.Once
	exeClassIconBig   uintptr
	exeClassIconSmall uintptr

	// loadExeIconsFunc and hasExeClassIconsFunc are overridable in tests
	// to simulate an executable with or without an embedded icon resource
	// (ID 1).
	loadExeIconsFunc     = loadExeIconsAtDPI
	hasExeClassIconsFunc = hasExeClassIcons
)

const (
	smCxIcon       = 11
	smCyIcon       = 12
	smCxSmIcon     = 49
	smCySmIcon     = 50
	imageIcon      = 1
	lrDefaultColor = 0x0000

	// maxWindowIconDim caps the window icon size. 512x512 icons are
	// common (app artwork); anything beyond that is a mistake.
	maxWindowIconDim = 1024
)

// systemIconSize returns the Windows big or small icon extent at dpi.
func systemIconSize(dpi uint32, smX, smY uintptr, fallback int) (int, int) {
	var cx, cy uintptr
	if pGetSystemMetricsForDpi.Find() == nil {
		cx, _, _ = pGetSystemMetricsForDpi.Call(smX, uintptr(dpi))
		cy, _, _ = pGetSystemMetricsForDpi.Call(smY, uintptr(dpi))
	} else {
		cx, _, _ = pGetSystemMetrics.Call(smX)
		cy, _, _ = pGetSystemMetrics.Call(smY)
	}
	if cx == 0 || cy == 0 {
		return fallback, fallback
	}
	return int(cx), int(cy)
}

// loadExeIconsAtDPI loads the executable's embedded icon resource at
// integer ID 1 (the convention used by cmd/buildapp) at system big and
// small sizes for dpi. Tools that store icons under a string name (such
// as go-winres "APP") or place a manifest at ID 1 (akavel/rsrc) are not
// matched here and fall back to gui.DefaultIconPNG.
//
// LR_SHARED is intentionally omitted: Microsoft documents that LR_SHARED
// returns the first cached image for the resource name regardless of the
// requested cx/cy, which would hand the big icon handle to hIconSm. The
// caller owns both returned handles and destroys them with hicon.Destroy
// (or keeps them for process lifetime in WNDCLASSEXW).
func loadExeIconsAtDPI(hInstance uintptr, dpi uint32) (big, small uintptr) {
	bigW, bigH := systemIconSize(dpi, smCxIcon, smCyIcon, 32)
	smallW, smallH := systemIconSize(dpi, smCxSmIcon, smCySmIcon, 16)
	big, _, _ = pLoadImageW.Call(hInstance, 1, imageIcon,
		uintptr(bigW), uintptr(bigH), lrDefaultColor)
	small, _, _ = pLoadImageW.Call(hInstance, 1, imageIcon,
		uintptr(smallW), uintptr(smallH), lrDefaultColor)
	return big, small
}

// loadExeClassIcons loads the executable's embedded icon resource (ID 1)
// once per process at system DPI for WNDCLASSEXW (without LR_SHARED, so
// hIcon and hIconSm keep their distinct sizes). Both handles live for
// the lifetime of the registered window classes; a partial load releases
// the lone handle and falls back to gui.DefaultIconPNG.
func loadExeClassIcons(hInstance uintptr) (big, small uintptr) {
	exeClassIconsOnce.Do(func() {
		b, s := loadExeIconsAtDPI(hInstance, dpiForSystem())
		if b != 0 && s != 0 {
			exeClassIconBig, exeClassIconSmall = b, s
			return
		}
		if b != 0 {
			hicon.Destroy(b)
		}
		if s != 0 {
			hicon.Destroy(s)
		}
	})
	return exeClassIconBig, exeClassIconSmall
}

func hasExeClassIcons() bool {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	big, small := loadExeClassIcons(hInst)
	return big != 0 && small != 0
}

func replaceWindowIcons(hwnd, hBig, hSmall uintptr, p *platformState) {
	oldBig, oldSmall := p.hIcon, p.hIconSmall
	if hwnd != 0 {
		pSendMessageW.Call(hwnd, wmSetIcon, iconBig, hBig)
		pSendMessageW.Call(hwnd, wmSetIcon, iconSmall, hSmall)
	}
	p.hIcon = hBig
	p.hIconSmall = hSmall
	if oldBig != 0 {
		hicon.Destroy(oldBig)
	}
	if oldSmall != 0 {
		hicon.Destroy(oldSmall)
	}
}

func setPNGWindowIconAtDPI(
	hwnd uintptr, icon []byte, dpi uint32, p *platformState, warn func(error),
) bool {
	bigW, bigH := systemIconSize(dpi, smCxIcon, smCyIcon, 32)
	smallW, smallH := systemIconSize(dpi, smCxSmIcon, smCySmIcon, 16)

	hBig, hSmall, err := hicon.FromPNGPair(icon, maxWindowIconDim, bigW, bigH, smallW, smallH)
	if err != nil {
		warn(err)
		return false
	}
	replaceWindowIcons(hwnd, hBig, hSmall, p)
	p.iconDPI = dpi
	return true
}

// setWindowIcon installs cfg.IconPNG as the window's big and small icons
// via WM_SETICON at DPI-matched system icon metrics. Precedence when
// choosing the icon source is:
//
//  1. cfg.IconPNG (when non-empty)
//  2. The executable's embedded icon resource at ID 1 (loaded once onto
//     WNDCLASSEXW; preserved at system DPI and re-loaded per DPI on
//     monitors with a different scale)
//  3. gui.DefaultIconPNG
//
// Both HICONs owned by p are released in destroy. A bad icon goes to
// warn, not to the log: a GL attempt that falls back decodes the icon
// too, and only the attempt that opens the window may report it
// (windowReports).
func setWindowIcon(hwnd uintptr, cfg gui.WindowCfg, p *platformState, warn func(error)) {
	dpi := dpiForWindow(hwnd)
	p.iconPNG = bytes.Clone(cfg.IconPNG)
	p.iconFailed = false
	if len(p.iconPNG) == 0 {
		if hasExeClassIconsFunc() {
			p.usesExeIcon = true
			p.iconDPI = dpiForSystem()
			// WNDCLASSEXW already holds the system-DPI handles; only
			// install per-window handles when the window opened on a
			// monitor with a different DPI than the system DPI.
			if hwnd != 0 && dpi != p.iconDPI {
				refreshWindowIconForDPI(hwnd, dpi, p)
			}
			return
		}
		p.usesExeIcon = false
		if !setPNGWindowIconAtDPI(hwnd, gui.DefaultIconPNG, dpi, p, warn) {
			p.iconFailed = true
		}
		return
	}
	p.usesExeIcon = false
	if !setPNGWindowIconAtDPI(hwnd, p.iconPNG, dpi, p, warn) {
		p.iconFailed = true
	}
}

// refreshWindowIconForDPI re-scales the window's ICON_BIG and ICON_SMALL
// handles when WM_DPICHANGED (or attachWin32) observes a new monitor DPI.
func refreshWindowIconForDPI(hwnd uintptr, dpi uint32, p *platformState) {
	if p == nil || p.iconFailed {
		return
	}
	if dpi == 0 {
		dpi = dpiForWindow(hwnd)
	}
	if p.iconDPI != 0 && dpi == p.iconDPI {
		return
	}
	if p.usesExeIcon {
		hInst, _, _ := pGetModuleHandleW.Call(0)
		hBig, hSmall := loadExeIconsFunc(hInst, dpi)
		if hBig != 0 && hSmall != 0 {
			replaceWindowIcons(hwnd, hBig, hSmall, p)
			p.iconDPI = dpi
		} else {
			if hBig != 0 {
				hicon.Destroy(hBig)
			}
			if hSmall != 0 {
				hicon.Destroy(hSmall)
			}
		}
		return
	}
	icon := p.iconPNG
	if len(icon) == 0 {
		icon = gui.DefaultIconPNG
	}
	setPNGWindowIconAtDPI(hwnd, icon, dpi, p, func(error) {})
}
