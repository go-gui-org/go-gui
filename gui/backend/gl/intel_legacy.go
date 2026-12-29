//go:build !js

package gl

import "strings"

// oldIntelGLDriver reports whether GL_RENDERER and GL_VERSION name one of
// Intel's old Windows drivers, the 9.x and 10.x build lines. Such a driver
// places the OpenGL picture of a restored window inset by the resize border
// whenever the style has WS_THICKFRAME, even though WM_NCCALCSIZE left no
// non-client area: the content is shifted right and down, and cut off at the
// right and bottom. Seen on HD Graphics 4000, driver 10.18.10.4252, on
// Windows 10. Intel's Windows driver ends GL_VERSION in " - Build " and the
// driver version; Mesa does not, so Linux never matches.
func oldIntelGLDriver(renderer, version string) bool {
	if !strings.Contains(renderer, "Intel") {
		return false
	}
	_, build, ok := strings.Cut(version, " - Build ")
	return ok && (strings.HasPrefix(build, "9.") || strings.HasPrefix(build, "10."))
}
