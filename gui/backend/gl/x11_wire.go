//go:build linux && !js && !android

package gl

import "encoding/binary"

// encodeCardinals packs 32-bit X11 property values in the little-endian
// wire byte order xgb negotiates: its connection setup request always
// declares LSBFirst, and xgb copies property data without conversion.
func encodeCardinals(words []uint32) []byte {
	buf := make([]byte, len(words)*4)
	for i, w := range words {
		binary.LittleEndian.PutUint32(buf[i*4:], w)
	}
	return buf
}
