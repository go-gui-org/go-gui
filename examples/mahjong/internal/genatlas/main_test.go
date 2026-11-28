package main

import (
	"strings"
	"testing"
)

const sample = `<?xml version="1.0"?>
<!-- editor comment -->
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"
     xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape"
     viewBox="0 0 300 400" inkscape:version="1">
  <defs>
    <linearGradient id="g1"><stop offset="0" stop-color="#ff0000"/></linearGradient>
    <clipPath id="unused"><rect width="1" height="1"/></clipPath>
    <path id="shape" d="M0 0 H10"/>
  </defs>
  <metadata><title>x</title></metadata>
  <inkscape:grid/>
  <rect id="r" fill="#142896" stroke="url(#g1)" inkscape:label="lbl" width="10" height="10"/>
  <use xlink:href="#shape"/>
</svg>`

func TestConvert(t *testing.T) {
	t.Parallel()
	got, err := convert("man-1", []byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<symbol id="man-1" viewBox="0 0 300 400">`,
		`fill="#142896"`,           // colours are not ids
		`stop-color="#ff0000"`,     // nor here
		`stroke="url(#man-1--g1)"`, // url refs are prefixed
		`id="man-1--g1"`,
		`href="#man-1--shape"`, // xlink:href becomes a prefixed href
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %s:\n%s", want, got)
		}
	}
	for _, bad := range []string{"inkscape", "metadata", "unused", "comment", `id="r"`, "xlink"} {
		if strings.Contains(got, bad) {
			t.Errorf("output keeps %q:\n%s", bad, got)
		}
	}
}

func TestConvertRejectsOtherViewBox(t *testing.T) {
	t.Parallel()
	_, err := convert("x", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>`))
	if err == nil {
		t.Fatal("want an error for a non-300×400 viewBox")
	}
}
