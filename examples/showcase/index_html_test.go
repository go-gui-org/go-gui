package main

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"regexp"
	"strings"
	"testing"
)

// readLoaderPage returns the showcase loading page. Line endings are normalized
// to LF because browsers do that before they hash an inline script, and a
// Windows checkout can contain CRLF.
func readLoaderPage(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// GitHub Pages sends main.wasm gzipped. Content-Length is then the compressed
// size, but the stream yields decoded bytes, so a percentage made from the two
// goes far past 100%.
func TestLoaderDoesNotUseContentLength(t *testing.T) {
	// Whole-line comments are removed, so that the page can name the header to
	// say why it does not read it. Header names ignore case, and the script can
	// quote them in three ways, so the match is on the bare name.
	code := regexp.MustCompile(`(?m)^\s*//.*$`).
		ReplaceAllString(readLoaderPage(t), "")
	if strings.Contains(strings.ToLower(code), "content-length") {
		t.Error("index.html reads Content-Length, which is the compressed size")
	}
}

// The CSP permits the inline script only by its hash. A stale hash makes the
// browser block the loader, and the page stays on the spinner.
func TestLoaderScriptMatchesCSPHash(t *testing.T) {
	page := readLoaderPage(t)

	// Only the inline script has a bare tag. The others have a src attribute.
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).
		FindAllStringSubmatch(page, -1)
	if len(scripts) != 1 {
		t.Fatalf("inline scripts: got %d, want 1", len(scripts))
	}

	sum := sha256.Sum256([]byte(scripts[0][1]))
	want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	if !strings.Contains(page, want) {
		t.Errorf("CSP script-src does not contain %s", want)
	}
}
