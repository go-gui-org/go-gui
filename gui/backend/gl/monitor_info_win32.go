//go:build windows

package gl

// The descriptive fields of gui.Screen on Windows (issue #1417,
// docs/specs/screen-information.md):
//
//  1. GetMonitorInfoW gives the GDI name of the monitor, for example
//     \\.\DISPLAY1.
//  2. The display configuration calls match that name to a target, which has
//     the friendly name, the connector and the device path.
//  3. SetupAPI opens the device's registry key from that path, which holds the
//     EDID block. It is the only source of the serial.

import (
	"math/bits"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/edid"
)

var (
	setupapi = windows.NewLazySystemDLL("setupapi.dll")

	pGetDisplayConfigBufferSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	pQueryDisplayConfig          = user32.NewProc("QueryDisplayConfig")
	pDisplayConfigGetDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")

	pSetupDiCreateDeviceInfoList      = setupapi.NewProc("SetupDiCreateDeviceInfoList")
	pSetupDiDestroyDeviceInfoList     = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
	pSetupDiOpenDeviceInterfaceW      = setupapi.NewProc("SetupDiOpenDeviceInterfaceW")
	pSetupDiGetDeviceInterfaceDetailW = setupapi.NewProc("SetupDiGetDeviceInterfaceDetailW")
	pSetupDiOpenDevRegKey             = setupapi.NewProc("SetupDiOpenDevRegKey")
)

const (
	qdcOnlyActivePaths = 2
	// DISPLAYCONFIG_DEVICE_INFO_TYPE values.
	displayConfigSourceName = 1
	displayConfigTargetName = 2
	// targetEdidIDsValid is the edidIdsValid bit of the target name flags.
	targetEdidIDsValid = 1 << 2
	// maxDisplayPaths caps the buffers. Windows drives far fewer displays.
	maxDisplayPaths = 256
	// displayQueryTries bounds the retry when the configuration changes
	// between the size call and the query.
	displayQueryTries = 4

	dicsFlagGlobal = 1
	diregDev       = 1
	// maxEDIDLen is the buffer for the EDID value: the base block and three
	// extension blocks. A longer value is not read.
	maxEDIDLen = 512
)

// displayPathInfo mirrors DISPLAYCONFIG_PATH_INFO: the source and the target
// of one path. Only the adapter and the ids are read.
type displayPathInfo struct {
	sourceAdapter windows.LUID
	sourceID      uint32
	_             [2]uint32
	targetAdapter windows.LUID
	targetID      uint32
	_             [9]uint32
	_             uint32 // flags
}

// displayModeInfo has the size and alignment of DISPLAYCONFIG_MODE_INFO.
// QueryDisplayConfig fills it; nothing is read.
type displayModeInfo [8]uint64

// displayDeviceHeader mirrors DISPLAYCONFIG_DEVICE_INFO_HEADER.
type displayDeviceHeader struct {
	typ, size uint32
	adapter   windows.LUID
	id        uint32
}

// displaySourceName mirrors DISPLAYCONFIG_SOURCE_DEVICE_NAME.
type displaySourceName struct {
	header  displayDeviceHeader
	gdiName [32]uint16
}

// displayTargetName mirrors DISPLAYCONFIG_TARGET_DEVICE_NAME.
type displayTargetName struct {
	header            displayDeviceHeader
	flags             uint32
	outputTechnology  uint32
	edidManufactureID uint16
	edidProductCodeID uint16
	connectorInstance uint32
	friendlyName      [64]uint16
	devicePath        [128]uint16
}

// spDeviceInterfaceData mirrors SP_DEVICE_INTERFACE_DATA.
type spDeviceInterfaceData struct {
	cbSize   uint32
	class    windows.GUID
	flags    uint32
	reserved uintptr
}

// spDevinfoData mirrors SP_DEVINFO_DATA.
type spDevinfoData struct {
	cbSize   uint32
	class    windows.GUID
	devInst  uint32
	reserved uintptr
}

// activeDisplayPaths lists the active display paths, or nil.
func activeDisplayPaths() []displayPathInfo {
	if pQueryDisplayConfig.Find() != nil {
		return nil
	}
	for range displayQueryTries {
		var numPaths, numModes uint32
		r, _, _ := pGetDisplayConfigBufferSizes.Call(qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&numPaths)),
			uintptr(unsafe.Pointer(&numModes)))
		if r != 0 || numPaths == 0 || numPaths > maxDisplayPaths ||
			numModes == 0 || numModes > 4*maxDisplayPaths {
			return nil
		}
		paths := make([]displayPathInfo, numPaths)
		modes := make([]displayModeInfo, numModes)
		r, _, _ = pQueryDisplayConfig.Call(qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&numPaths)),
			uintptr(unsafe.Pointer(&paths[0])),
			uintptr(unsafe.Pointer(&numModes)),
			uintptr(unsafe.Pointer(&modes[0])), 0)
		switch windows.Errno(r) {
		case windows.ERROR_SUCCESS:
			return paths[:min(int(numPaths), len(paths))]
		case windows.ERROR_INSUFFICIENT_BUFFER:
			// A display was added between the two calls.
		default:
			return nil
		}
	}
	return nil
}

// displayTarget finds the target shown on the monitor with the GDI name gdi.
// Mirrored targets share the name, and the first one is taken.
func displayTarget(paths []displayPathInfo, gdi string) (displayTargetName, bool) {
	for i := range paths {
		p := &paths[i]
		var src displaySourceName
		src.header = displayDeviceHeader{typ: displayConfigSourceName,
			size: uint32(unsafe.Sizeof(src)), adapter: p.sourceAdapter,
			id: p.sourceID}
		r, _, _ := pDisplayConfigGetDeviceInfo.Call(
			uintptr(unsafe.Pointer(&src)))
		if r != 0 || windows.UTF16ToString(src.gdiName[:]) != gdi {
			continue
		}
		var tgt displayTargetName
		tgt.header = displayDeviceHeader{typ: displayConfigTargetName,
			size: uint32(unsafe.Sizeof(tgt)), adapter: p.targetAdapter,
			id: p.targetID}
		r, _, _ = pDisplayConfigGetDeviceInfo.Call(
			uintptr(unsafe.Pointer(&tgt)))
		if r == 0 {
			return tgt, true
		}
	}
	return displayTargetName{}, false
}

// connectorText is the Screen.Connector of a target: the type, and the
// instance where the adapter has more than one connector of that type (it is
// zero otherwise). Empty for a type with no name here.
func connectorText(technology, instance uint32) string {
	var kind string
	// DISPLAYCONFIG_VIDEO_OUTPUT_TECHNOLOGY.
	switch technology {
	case 0:
		kind = "VGA"
	case 1:
		kind = "S-Video"
	case 2:
		kind = "Composite"
	case 3:
		kind = "Component"
	case 4:
		kind = "DVI"
	case 5:
		kind = "HDMI"
	case 6:
		kind = "LVDS"
	case 9:
		kind = "SDI"
	case 10:
		kind = "DP"
	case 11:
		kind = "eDP"
	case 12, 13:
		kind = "UDI"
	case 15:
		kind = "Miracast"
	case 0x80000000:
		kind = "Internal"
	default:
		return ""
	}
	if instance == 0 {
		return kind
	}
	return kind + "-" + strconv.FormatUint(uint64(instance), 10)
}

// deviceEDID reads the EDID value of the monitor at a device interface path,
// or nil.
func deviceEDID(path *uint16) []byte {
	if pSetupDiOpenDevRegKey.Find() != nil {
		return nil
	}
	set, _, _ := pSetupDiCreateDeviceInfoList.Call(0, 0)
	if windows.Handle(set) == windows.InvalidHandle {
		return nil
	}
	defer pSetupDiDestroyDeviceInfoList.Call(set)
	var iface spDeviceInterfaceData
	iface.cbSize = uint32(unsafe.Sizeof(iface))
	if r, _, _ := pSetupDiOpenDeviceInterfaceW.Call(set,
		uintptr(unsafe.Pointer(path)), 0,
		uintptr(unsafe.Pointer(&iface))); r == 0 {
		return nil
	}
	var dev spDevinfoData
	dev.cbSize = uint32(unsafe.Sizeof(dev))
	// With no detail buffer the call fails with ERROR_INSUFFICIENT_BUFFER and
	// still fills dev, which is all that is needed.
	var need uint32
	r, _, err := pSetupDiGetDeviceInterfaceDetailW.Call(set,
		uintptr(unsafe.Pointer(&iface)), 0, 0,
		uintptr(unsafe.Pointer(&need)), uintptr(unsafe.Pointer(&dev)))
	if r == 0 && err != windows.ERROR_INSUFFICIENT_BUFFER {
		return nil
	}
	key, _, _ := pSetupDiOpenDevRegKey.Call(set,
		uintptr(unsafe.Pointer(&dev)), dicsFlagGlobal, 0, diregDev,
		uintptr(windows.KEY_QUERY_VALUE))
	if windows.Handle(key) == windows.InvalidHandle {
		return nil
	}
	// The key was only read, so a failed close loses nothing.
	defer func() { _ = windows.RegCloseKey(windows.Handle(key)) }()
	buf := make([]byte, maxEDIDLen)
	n := uint32(len(buf))
	name, _ := windows.UTF16PtrFromString("EDID")
	if windows.RegQueryValueEx(windows.Handle(key), name, nil, nil,
		&buf[0], &n) != nil || int(n) > len(buf) {
		return nil
	}
	return buf[:n]
}

// describeMonitor fills the descriptive fields of the monitor mon. paths is
// the result of activeDisplayPaths.
func describeMonitor(mon uintptr, paths []displayPathInfo, s *gui.Screen) {
	var mi monitorInfoExW
	mi.cbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := pGetMonitorInfoW.Call(mon,
		uintptr(unsafe.Pointer(&mi))); r == 0 {
		return
	}
	tgt, ok := displayTarget(paths, windows.UTF16ToString(mi.szDevice[:]))
	if !ok {
		return
	}
	s.Name = windows.UTF16ToString(tgt.friendlyName[:])
	s.Connector = connectorText(tgt.outputTechnology, tgt.connectorInstance)
	if e, ok := edid.Parse(deviceEDID(&tgt.devicePath[0])); ok {
		s.Maker, s.Model, s.Serial = e.Maker, e.Model, e.Serial
		return
	}
	// No EDID in the registry: the target has the maker and model, and no
	// serial. Windows holds the maker id with its bytes swapped.
	if tgt.flags&targetEdidIDsValid != 0 {
		s.Maker = edid.Maker(bits.ReverseBytes16(tgt.edidManufactureID))
		s.Model = edid.Model(tgt.edidProductCodeID)
	}
}
