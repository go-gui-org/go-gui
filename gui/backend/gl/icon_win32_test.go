//go:build windows && !js

package gl

import (
	"archive/zip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/hicon"
	"golang.org/x/sys/windows"
)

func TestSetWindowIconPreservesEmbeddedExeIcon(t *testing.T) {
	origHas := hasExeClassIconsFunc
	t.Cleanup(func() { hasExeClassIconsFunc = origHas })

	var queried bool
	hasExeClassIconsFunc = func() bool {
		queried = true
		return true
	}

	var p platformState
	var warned error
	setWindowIcon(0, gui.WindowCfg{}, &p, func(err error) { warned = err })
	if warned != nil {
		t.Fatalf("unexpected warn: %v", warned)
	}
	if !p.usesExeIcon {
		t.Fatal("usesExeIcon = false, want true when executable has embedded icon resource")
	}
	if p.hIcon != 0 || p.hIconSmall != 0 {
		t.Fatalf("hIcon=(%x,%x), want (0,0) so WNDCLASSEXW embedded icon is not overwritten by DefaultIconPNG",
			p.hIcon, p.hIconSmall)
	}
	if !queried {
		t.Fatal("hasExeClassIconsFunc was not queried")
	}
}

func TestSetWindowIconFallbackAndDPIRefresh(t *testing.T) {
	origHas := hasExeClassIconsFunc
	t.Cleanup(func() { hasExeClassIconsFunc = origHas })

	// Simulate an executable with no embedded icon resource.
	hasExeClassIconsFunc = func() bool { return false }

	var p platformState
	t.Cleanup(func() { p.destroy() })
	var warned error
	setWindowIcon(0, gui.WindowCfg{}, &p, func(err error) { warned = err })
	if warned != nil {
		t.Fatalf("unexpected warn: %v", warned)
	}
	if p.usesExeIcon {
		t.Fatal("usesExeIcon = true without embedded exe icon")
	}
	if p.hIcon == 0 || p.hIconSmall == 0 {
		t.Fatalf("fallback DefaultIconPNG handles = (%x, %x), want both non-zero", p.hIcon, p.hIconSmall)
	}

	// Simulate WM_DPICHANGED moving to 192 DPI (200%): icons must be rebuilt.
	oldBig, oldSmall := p.hIcon, p.hIconSmall
	b := &Backend{plat: p}
	b.plat.w = gui.NewTestWindow(t, gui.WindowCfg{})
	// Pass lparam=0 so dpiChangedBounds is a no-op while wparam carries 192 DPI.
	b.handleMessage(wmDPIChanged, (192<<16)|192, 0)
	p = b.plat
	if p.hIcon == 0 || p.hIconSmall == 0 {
		t.Fatalf("post-DPI-change handles = (%x, %x), want both non-zero", p.hIcon, p.hIconSmall)
	}
	if p.hIcon == oldBig || p.hIconSmall == oldSmall {
		t.Fatalf("WM_DPICHANGED did not rebuild HICON handles (still %x, %x)", p.hIcon, p.hIconSmall)
	}
}

func TestRefreshWindowIconForDPIPartialExeLoadPreservesExisting(t *testing.T) {
	orig := loadExeIconsFunc
	t.Cleanup(func() { loadExeIconsFunc = orig })

	oldBig, oldSmall, err := hicon.FromPNGPair(gui.DefaultIconPNG, maxWindowIconDim, 32, 32, 16, 16)
	if err != nil {
		t.Fatalf("FromPNGPair initial: %v", err)
	}
	p := platformState{
		usesExeIcon: true,
		hIcon:       oldBig,
		hIconSmall:  oldSmall,
	}
	t.Cleanup(func() { p.destroy() })

	for _, tc := range []struct {
		name     string
		bigOnly  bool
		targetPx int
	}{
		{"partial big only", true, 64},
		{"partial small only", false, 32},
	} {
		h, herr := hicon.FromPNGSized(gui.DefaultIconPNG, maxWindowIconDim, tc.targetPx, tc.targetPx)
		if herr != nil {
			t.Fatalf("%s: FromPNGSized: %v", tc.name, herr)
		}
		loadExeIconsFunc = func(_ uintptr, _ uint32) (uintptr, uintptr) {
			if tc.bigOnly {
				return h, 0
			}
			return 0, h
		}
		refreshWindowIconForDPI(0, 192, &p)
		if p.hIcon != oldBig || p.hIconSmall != oldSmall {
			t.Fatalf("%s clobbered existing icons: got (%x, %x), want (%x, %x)",
				tc.name, p.hIcon, p.hIconSmall, oldBig, oldSmall)
		}
	}
}

func TestAttachWin32RefreshesIconsOnDPIChange(t *testing.T) {
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	// Pin GOGUI_DEVICE_SCALE to verify icon refresh still triggers when
	// monitor DPI differs from iconDPI even though windowScale is pinned.
	t.Setenv("GOGUI_DEVICE_SCALE", "1.0")

	origHas := hasExeClassIconsFunc
	t.Cleanup(func() { hasExeClassIconsFunc = origHas })
	hasExeClassIconsFunc = func() bool { return false }

	w := gui.NewTestWindow(t, gui.WindowCfg{Width: 320, Height: 200})
	w.Hide()
	var rep windowReports
	b, err := newSoftWin32(w, &rep, nil)
	if err != nil {
		t.Skipf("newSoftWin32 unavailable: %v", err)
	}
	t.Cleanup(func() { b.Destroy() })

	oldBig, oldSmall := b.plat.hIcon, b.plat.hIconSmall
	if oldBig == 0 || oldSmall == 0 {
		t.Fatalf("initial handles = (%x, %x), want both non-zero", oldBig, oldSmall)
	}
	b.plat.iconDPI = dpiForWindow(b.plat.hwnd) + 24 // force pre-attach DPI mismatch

	b.attachWin32(w)
	if b.plat.hIcon == 0 || b.plat.hIconSmall == 0 {
		t.Fatalf("post-attach handles = (%x, %x), want both non-zero", b.plat.hIcon, b.plat.hIconSmall)
	}
	if b.plat.hIcon == oldBig || b.plat.hIconSmall == oldSmall {
		t.Fatalf("attachWin32 did not refresh icons on DPI mismatch (still %x, %x)",
			b.plat.hIcon, b.plat.hIconSmall)
	}
	if b.plat.iconDPI != dpiForWindow(b.plat.hwnd) {
		t.Fatalf("iconDPI = %d, want %d", b.plat.iconDPI, dpiForWindow(b.plat.hwnd))
	}

	// Corrupt cfg.IconPNG warns once and skips futile DPI retries.
	var bad platformState
	var warned error
	setWindowIcon(0, gui.WindowCfg{IconPNG: []byte("not-a-png")}, &bad, func(err error) { warned = err })
	if warned == nil || !bad.iconFailed {
		t.Fatalf("corrupt iconPNG: warned=%v iconFailed=%v, want non-nil err and true", warned, bad.iconFailed)
	}
	refreshWindowIconForDPI(0, 192, &bad)
	if bad.hIcon != 0 || bad.hIconSmall != 0 {
		t.Fatalf("failed iconPNG unexpectedly installed fallback on DPI change: (%x, %x)", bad.hIcon, bad.hIconSmall)
	}
}

// TestLoadExeIconsAtDPIRealResource embeds a real icon at resource ID 1
// via cmd/buildapp, loads the resulting PE image as a datafile module,
// calls the production loadExeIconsAtDPI, and inspects both returned
// HICON handles with GetIconInfo/GetObjectW to verify distinct big and
// small dimensions (guarding against LR_SHARED cache collisions).
func TestLoadExeIconsAtDPIRealResource(t *testing.T) {
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "tiny")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "go.mod"), []byte("module tiny\n\ngo 1.21\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tinyExe := filepath.Join(tmp, "tiny.exe")
	build := exec.Command("go", "build", "-o", tinyExe, ".")
	build.Dir = srcDir
	build.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0", "GOOS=windows", "GOARCH="+runtime.GOARCH)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build tiny.exe: %v\n%s", err, out)
	}

	iconFile := filepath.Join(tmp, "icon.png")
	if err := os.WriteFile(iconFile, gui.DefaultIconPNG, 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(tmp, "out")
	pack := exec.Command("go", "run", "../../../cmd/buildapp",
		"-platform", "windows", "-name", "iconcheck", "-version", "1.0.0",
		"-icon", iconFile, "-o", outDir, tinyExe)
	pack.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := pack.CombinedOutput(); err != nil {
		t.Fatalf("cmd/buildapp: %v\n%s", err, out)
	}

	zipPath := filepath.Join(outDir, "iconcheck-1.0.0-windows-"+runtime.GOARCH+".zip")
	patchedExe := extractSingleZipFile(t, zipPath, tmp)

	const (
		loadLibraryAsDatafile      = 0x00000002
		loadLibraryAsImageResource = 0x00000020
	)
	pLoadLibraryExW := kernel32.NewProc("LoadLibraryExW")
	pFreeLibrary := kernel32.NewProc("FreeLibrary")
	hMod, _, err := pLoadLibraryExW.Call(
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(patchedExe))),
		0, loadLibraryAsDatafile|loadLibraryAsImageResource,
	)
	if hMod == 0 {
		t.Fatalf("LoadLibraryExW(%s): %v", patchedExe, err)
	}
	t.Cleanup(func() { pFreeLibrary.Call(hMod) })

	for _, dpi := range []uint32{96, 192} {
		wantBigW, wantBigH := systemIconSize(dpi, smCxIcon, smCyIcon, 32)
		wantSmW, wantSmH := systemIconSize(dpi, smCxSmIcon, smCySmIcon, 16)

		hBig, hSmall := loadExeIconsAtDPI(hMod, dpi)
		t.Cleanup(func() {
			hicon.Destroy(hBig)
			hicon.Destroy(hSmall)
		})
		if hBig == 0 || hSmall == 0 {
			t.Fatalf("dpi=%d: loadExeIconsAtDPI returned (%x, %x), want both non-zero", dpi, hBig, hSmall)
		}
		if hBig == hSmall {
			t.Fatalf("dpi=%d: big and small HICON handles collide (%x)", dpi, hBig)
		}
		bigW, bigH := iconBitmapSize(t, hBig)
		smW, smH := iconBitmapSize(t, hSmall)
		if bigW != wantBigW || bigH != wantBigH {
			t.Errorf("dpi=%d: big icon bitmap = %dx%d, want %dx%d", dpi, bigW, bigH, wantBigW, wantBigH)
		}
		if smW != wantSmW || smH != wantSmH {
			t.Errorf("dpi=%d: small icon bitmap = %dx%d, want %dx%d", dpi, smW, smH, wantSmW, wantSmH)
		}
	}
}

func extractSingleZipFile(t *testing.T, zipPath, dstDir string) string {
	t.Helper()
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("open zip %s: %v", zipPath, err)
	}
	defer func() { _ = zr.Close() }()
	if len(zr.File) != 1 {
		t.Fatalf("zip %s has %d entries, want 1", zipPath, len(zr.File))
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatalf("open zip entry: %v", err)
	}
	defer func() { _ = rc.Close() }()
	outPath := filepath.Join(dstDir, "patched.exe")
	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o700)
	if err != nil {
		t.Fatalf("create %s: %v", outPath, err)
	}
	_, copyErr := io.Copy(f, io.LimitReader(rc, 64<<20))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		t.Fatalf("extract %s: copy=%v close=%v", outPath, copyErr, closeErr)
	}
	return outPath
}

func iconBitmapSize(t *testing.T, hIcon uintptr) (int, int) {
	t.Helper()
	type winIconInfo struct {
		fIcon    int32
		xHotspot uint32
		yHotspot uint32
		hbmMask  uintptr
		hbmColor uintptr
	}
	type winBitmap struct {
		bmType       int32
		bmWidth      int32
		bmHeight     int32
		bmWidthBytes int32
		bmPlanes     uint16
		bmBitsPixel  uint16
		bmBits       uintptr
	}
	pGetIconInfo := user32.NewProc("GetIconInfo")
	pGetObjectW := gdi32.NewProc("GetObjectW")
	pDeleteObject := gdi32.NewProc("DeleteObject")

	var ii winIconInfo
	ok, _, err := pGetIconInfo.Call(hIcon, uintptr(unsafe.Pointer(&ii)))
	if ok == 0 {
		t.Fatalf("GetIconInfo(%x): %v", hIcon, err)
	}
	if ii.hbmColor != 0 {
		defer pDeleteObject.Call(ii.hbmColor)
	}
	if ii.hbmMask != 0 {
		defer pDeleteObject.Call(ii.hbmMask)
	}
	hbm := ii.hbmColor
	if hbm == 0 {
		hbm = ii.hbmMask
	}
	var bm winBitmap
	n, _, gerr := pGetObjectW.Call(hbm, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	if n == 0 {
		t.Fatalf("GetObjectW(%x): %v", hbm, gerr)
	}
	if ii.hbmColor == 0 {
		// Monochrome icon masks stack AND and XOR bitmaps vertically.
		bm.bmHeight /= 2
	}
	return int(bm.bmWidth), int(bm.bmHeight)
}
