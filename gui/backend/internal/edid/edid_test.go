package edid

import (
	"encoding/binary"
	"strings"
	"testing"
)

// block builds a base EDID block: maker DEL, product 0xA061, the given serial
// number, and one 18-byte display descriptor for each (tag, text) pair.
func block(serial uint32, desc ...any) []byte {
	b := make([]byte, blockLen)
	copy(b, header)
	binary.BigEndian.PutUint16(b[8:], 0x10AC)
	binary.LittleEndian.PutUint16(b[10:], 0xA061)
	binary.LittleEndian.PutUint32(b[12:], serial)
	for i := 0; i+1 < len(desc); i += 2 {
		d := b[54+18*(i/2):][:18]
		d[3] = byte(desc[i].(int))
		text := d[5:]
		n := copy(text, desc[i+1].(string))
		// A short text ends with a line feed and is padded with spaces.
		if n < len(text) {
			text[n] = '\n'
			for j := n + 1; j < len(text); j++ {
				text[j] = ' '
			}
		}
	}
	return b
}

func TestParse(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		in   []byte
		want Info
	}{
		{"name and text serial", block(7, 0xFC, "DELL U2720Q", 0xFF, "ABC123"),
			Info{"DEL", "A061", "DELL U2720Q", "ABC123"}},
		{"numeric serial", block(1234567, 0xFC, "DELL U2720Q"),
			Info{"DEL", "A061", "DELL U2720Q", "1234567"}},
		{"zero serial", block(0), Info{Maker: "DEL", Model: "A061"}},
		{"all-ones serial", block(0xFFFFFFFF), Info{Maker: "DEL", Model: "A061"}},
		{"zero text serial falls back to the number", block(9, 0xFF, "0000000"),
			Info{Maker: "DEL", Model: "A061", Serial: "9"}},
		{"blank text", block(0, 0xFC, "   ", 0xFF, ""),
			Info{Maker: "DEL", Model: "A061"}},
		{"full-length text", block(0, 0xFC, "ABCDEFGHIJKLM"),
			Info{Maker: "DEL", Model: "A061", Name: "ABCDEFGHIJKLM"}},
		{"unprintable bytes dropped", block(0, 0xFC, "A\x00\x1b\xffB"),
			Info{Maker: "DEL", Model: "A061", Name: "AB"}},
	} {
		got, ok := Parse(c.in)
		if !ok || got != c.want {
			t.Errorf("%s: Parse = %+v, %v, want %+v", c.name, got, ok, c.want)
		}
	}
}

// A detailed timing descriptor starts with a nonzero pixel clock, so its bytes
// are not read as text.
func TestParseSkipsTimingDescriptors(t *testing.T) {
	t.Parallel()
	b := block(0, 0xFC, "not a name")
	b[54] = 1
	if got, _ := Parse(b); got.Name != "" {
		t.Errorf("Name = %q, want empty", got.Name)
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()
	bad := block(1)
	bad[0] = 1
	for name, in := range map[string][]byte{
		"nil": nil, "short": block(1)[:127], "bad header": bad,
	} {
		if got, ok := Parse(in); ok || got != (Info{}) {
			t.Errorf("%s: Parse = %+v, %v, want nothing", name, got, ok)
		}
	}
}

func TestMakerAndModel(t *testing.T) {
	t.Parallel()
	for id, want := range map[uint16]string{
		0x10AC: "DEL", 0x0610: "APP", 0: "", 0x7FFF: "", 0x0400: "",
	} {
		if got := Maker(id); got != want {
			t.Errorf("Maker(%#x) = %q, want %q", id, got, want)
		}
	}
	if got := Model(0x2F); got != "002F" {
		t.Errorf("Model = %q, want 002F", got)
	}
	if got := Model(0); got != "" {
		t.Errorf("Model(0) = %q, want empty", got)
	}
}

func FuzzParse(f *testing.F) {
	f.Add(block(1, 0xFC, "name", 0xFF, "serial"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, in []byte) {
		info, _ := Parse(in)
		for _, s := range []string{info.Maker, info.Model, info.Name, info.Serial} {
			if len(s) > 13 || s != strings.TrimSpace(s) || s != Clean(s) {
				t.Errorf("unclean field %q", s)
			}
		}
	})
}
