// Package edid reads the fields of a monitor's EDID block that describe it
// (issue #1417, docs/specs/screen-information.md). The block comes from the
// monitor, so every byte of it is untrusted.
package edid

import (
	"encoding/binary"
	"strconv"
	"strings"
)

const (
	// blockLen is the length of the base EDID block. Extension blocks are not
	// read.
	blockLen = 128
	// header starts every base block.
	header = "\x00\xff\xff\xff\xff\xff\xff\x00"
	// The four 18-byte descriptors, and the tags of the two text ones.
	descStart, descLen, descEnd = 54, 18, 126
	tagName, tagSerial          = 0xFC, 0xFF
)

// Info is what a block says about its monitor. An empty field means that the
// block does not say.
type Info struct {
	// Maker is the three-letter PNP code, for example "DEL".
	Maker string
	// Model is the product code as four hex digits.
	Model string
	// Name is the monitor name descriptor.
	Name string
	// Serial is the text serial, else the serial number in decimal.
	Serial string
}

// Parse reads the base block of b. ok is false when b is too short or does not
// start with the EDID header. The checksum is not tested: some monitors get it
// wrong and still have correct fields.
func Parse(b []byte) (Info, bool) {
	if len(b) < blockLen || string(b[:len(header)]) != header {
		return Info{}, false
	}
	var name, serial string
	for at := descStart; at < descEnd; at += descLen {
		d := b[at : at+descLen]
		// A detailed timing has a nonzero pixel clock in the first two bytes.
		if d[0] != 0 || d[1] != 0 || d[2] != 0 {
			continue
		}
		text := string(d[5:])
		if end := strings.IndexByte(text, '\n'); end >= 0 {
			text = text[:end]
		}
		switch d[3] {
		case tagName:
			name = Clean(text)
		case tagSerial:
			serial = text
		}
	}
	return Info{
		Maker:  Maker(binary.BigEndian.Uint16(b[8:])),
		Model:  Model(binary.LittleEndian.Uint16(b[10:])),
		Name:   name,
		Serial: Serial(serial, binary.LittleEndian.Uint32(b[12:])),
	}, true
}

// Maker decodes a PNP manufacturer id: three letters of five bits each, 1 for
// A. Empty when a letter is out of range.
func Maker(id uint16) string {
	var out [3]byte
	for i := range out {
		c := id >> (10 - 5*i) & 0x1f
		if c < 1 || c > 26 {
			return ""
		}
		out[i] = byte('A' + c - 1)
	}
	return string(out[:])
}

// Model formats a product code as four hex digits. Empty for zero.
func Model(code uint16) string {
	if code == 0 {
		return ""
	}
	const hex = "0123456789ABCDEF"
	return string([]byte{hex[code>>12], hex[code>>8&0xf],
		hex[code>>4&0xf], hex[code&0xf]})
}

// Serial is the serial a gui.Screen shows: the cleaned text, else the number in
// decimal. A text of only zeros, and a number of all zeros or all ones, are
// what a monitor with no serial reports, and become empty.
func Serial(text string, number uint32) string {
	if s := Clean(text); strings.Trim(s, "0") != "" {
		return s
	}
	if number == 0 || number == 0xFFFFFFFF {
		return ""
	}
	return strconv.FormatUint(uint64(number), 10)
}

// Clean keeps the printable ASCII of s and trims the spaces at both ends.
func Clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return -1
		}
		return r
	}, s))
}
