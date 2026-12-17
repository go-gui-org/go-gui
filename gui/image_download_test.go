package gui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestContentTypeToExt(t *testing.T) {
	tests := []struct {
		ct  string
		ext string
		ok  bool
	}{
		{"image/png", ".png", true},
		{"image/jpeg", ".jpg", true},
		{"image/svg+xml", ".svg", true},
		// Case and parameters are folded away.
		{"Image/PNG", ".png", true},
		{"image/png; charset=binary", ".png", true},
		// Types no decoder accepts are rejected before a byte
		// hits disk instead of cached under a wrong extension.
		{"image/unknown", "", false},
		{"image/webp", "", false},
		{"image/gif", "", false},
		{"text/html", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := imageExtForContentType(tt.ct)
		if got != tt.ext || ok != tt.ok {
			t.Errorf("imageExtForContentType(%q) = (%q, %v), "+
				"want (%q, %v)", tt.ct, got, ok, tt.ext, tt.ok)
		}
	}
}

func TestFindCachedImageFound(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "abc123")
	path := base + ".jpg"
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := findCachedImage(base); got != path {
		t.Fatalf("findCachedImage: got %q, want %q", got, path)
	}
}

func TestFindCachedImageNotFound(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "missing")
	if got := findCachedImage(base); got != "" {
		t.Fatalf("findCachedImage: got %q, want \"\"", got)
	}
}

// removeCachedFor removes any cache file ResolveImageSrc would
// produce for url. Call from t.Cleanup to keep tests hermetic.
func removeCachedFor(url string) {
	hash := hashString(url)
	base := filepath.Join(
		os.TempDir(), "gui_cache", "images",
		strconv.FormatUint(hash, 16))
	for _, ext := range []string{
		".png", ".jpg", ".svg",
	} {
		_ = os.Remove(base + ext)
	}
}

func TestResolveImageSrcEmpty(t *testing.T) {
	w := &Window{}
	if got := resolveImageSrc(w, ""); got != "" {
		t.Fatalf("empty src: got %q, want %q", got, "")
	}
}

func TestResolveImageSrcDataURL(t *testing.T) {
	w := &Window{}
	src := "data:image/png;base64,AAAA"
	if got := resolveImageSrc(w, src); got != src {
		t.Fatalf("data URL: got %q, want %q", got, src)
	}
}

func TestResolveImageSrcURLTooLong(t *testing.T) {
	w := &Window{}
	huge := "https://example.test/" + strings.Repeat("a",
		maxImageURLLen+1) + ".png"
	if got := resolveImageSrc(w, huge); got != "" {
		t.Fatalf("oversized URL: got %q, want \"\"", got)
	}
	// No download should have been scheduled.
	if _, ok := w.viewState.activeDownloads[huge]; ok {
		t.Fatal("oversized URL should not schedule a download")
	}
}

func TestResolveImageSrcLocalPath(t *testing.T) {
	w := &Window{}
	src := "/some/local/path.png"
	if got := resolveImageSrc(w, src); got != src {
		t.Fatalf("local path: got %q, want %q", got, src)
	}
}

// TestResolveImageSrcResolvedCacheHit verifies the per-window
// resolved-path cache is consulted before any filesystem call.
// Without that cache, every frame would MkdirAll + 4× Stat per tile.
func TestResolveImageSrcResolvedCacheHit(t *testing.T) {
	url := "http://example.test/" + t.Name() + ".png"
	w := &Window{}

	// Seed the resolved-path cache with a sentinel path that does
	// NOT exist on disk. If ResolveImageSrc consulted the filesystem
	// instead of the cache, it would miss and schedule a download.
	sentinel := "/sentinel/" + t.Name() + ".png"
	resolved := StateMap[string, string](
		w, nsImageResolved, capScroll)
	resolved.Set(url, sentinel)

	if got := resolveImageSrc(w, url); got != sentinel {
		t.Fatalf("got %q, want %q", got, sentinel)
	}
	// No download should have been scheduled.
	if _, ok := w.viewState.activeDownloads[url]; ok {
		t.Fatal("unexpected download scheduled for cached URL")
	}
}

func TestResolveImageSrcHTTPCached(t *testing.T) {
	url := "http://example.test/" + t.Name() + ".png"
	t.Cleanup(func() { removeCachedFor(url) })

	// Pre-populate cache.
	hash := hashString(url)
	cacheDir := filepath.Join(
		os.TempDir(), "gui_cache", "images")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(cacheDir, strconv.FormatUint(hash, 16))
	cached := base + ".png"
	if err := os.WriteFile(cached, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	w := &Window{}
	got := resolveImageSrc(w, url)
	if got != cached {
		t.Fatalf("cached: got %q, want %q", got, cached)
	}
}

func TestResolveImageSrcHTTPNotCached(t *testing.T) {
	resetDownloadSem()
	url := "http://example.invalid/" + t.Name() + ".png"
	t.Cleanup(func() { removeCachedFor(url) })

	// Fetcher that never returns so the download stays in-flight.
	blocked := make(chan struct{})
	t.Cleanup(func() { close(blocked) })
	w := &Window{
		Config: WindowCfg{
			ImageFetcher: func(
				ctx context.Context, _ string,
			) (*http.Response, error) {
				select {
				case <-blocked:
				case <-ctx.Done():
				}
				return nil, context.Canceled
			},
		},
	}

	got := resolveImageSrc(w, url)
	if got != "" {
		t.Fatalf("not cached: got %q, want \"\"", got)
	}

	if _, ok := w.viewState.activeDownloads[url]; !ok {
		t.Fatal("expected active download entry")
	}
}

// blockedFetcher counts the fetches of each URL. Every fetch blocks until
// release is closed and then fails, so no test that uses it writes a cache
// file.
type blockedFetcher struct {
	release chan struct{}
	mu      sync.Mutex
	hits    map[string]int
}

func newBlockedFetcher() *blockedFetcher {
	return &blockedFetcher{
		release: make(chan struct{}),
		hits:    make(map[string]int),
	}
}

func (f *blockedFetcher) fetch(
	ctx context.Context, url string,
) (*http.Response, error) {
	f.mu.Lock()
	f.hits[url]++
	f.mu.Unlock()
	select {
	case <-f.release:
	case <-ctx.Done():
	}
	return nil, errors.New("blocked fetcher released")
}

// checkHits fails the test unless each URL was fetched exactly want times.
func (f *blockedFetcher) checkHits(t *testing.T, urls []string, want int) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	bad := 0
	for _, u := range urls {
		if f.hits[u] != want {
			bad++
		}
	}
	if bad > 0 {
		t.Fatalf("%d of %d URLs not fetched exactly %d time(s); "+
			"first URL: %d", bad, len(urls), want, f.hits[urls[0]])
	}
}

// TestResolveImageSrcManyInFlightDownloadOnce is the #1599 regression for
// eviction. A URL counts as in flight from the moment its goroutine starts,
// and most of them only wait for a download slot. With more such URLs than
// a capped map holds, the map dropped markers of live downloads, and each
// view pass started those downloads again.
func TestResolveImageSrcManyInFlightDownloadOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// The semaphore is a channel and belongs to the bubble that
		// makes it, so no other test may see this one. A download that
		// an earlier test left running is no risk: it got its own
		// semaphore when it started.
		resetDownloadSem()
		defer resetDownloadSem()

		f := newBlockedFetcher()
		w := &Window{Config: WindowCfg{ImageFetcher: f.fetch}}
		w.ctx = t.Context()

		urls := make([]string, capScroll+50)
		for i := range urls {
			urls[i] = fmt.Sprintf(
				"http://example.invalid/%s/%d.png", t.Name(), i)
		}
		resolveAll := func() {
			for _, u := range urls {
				if got := resolveImageSrc(w, u); got != "" {
					t.Fatalf("resolveImageSrc(%q) = %q, want \"\"", u, got)
				}
			}
		}

		for range 3 {
			resolveAll()
			synctest.Wait()
		}
		close(f.release)
		synctest.Wait()
		f.checkHits(t, urls, 1)

		// The markers go away with their downloads: the next pass tries
		// every failed URL again.
		drainQueuedCommands(w)
		resolveAll()
		synctest.Wait()
		f.checkHits(t, urls, 2)
	})
}

// TestResolveImageSrcSetViewKeepsInFlight is the #1599 regression for a
// view change. SetView clears the state registry, but the download goroutine
// keeps running, so a view that shows the same image must not start a second
// download.
func TestResolveImageSrcSetViewKeepsInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		resetDownloadSem()
		defer resetDownloadSem()

		f := newBlockedFetcher()
		w := &Window{Config: WindowCfg{ImageFetcher: f.fetch}}
		w.ctx = t.Context()
		url := "http://example.invalid/" + t.Name() + ".png"

		resolveImageSrc(w, url)
		synctest.Wait()
		w.SetView(func(*Window) View { return Column(ContainerCfg{}) })
		resolveImageSrc(w, url)
		synctest.Wait()

		close(f.release)
		synctest.Wait()
		f.checkHits(t, []string{url}, 1)
	})
}

func TestDefaultImageFetcherUserAgent(t *testing.T) {
	var got string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			got = r.UserAgent()
			mu.Unlock()
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("x"))
		}))
	t.Cleanup(srv.Close)

	resp, err := defaultImageFetcher(t.Context(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	mu.Lock()
	defer mu.Unlock()
	if got == "" {
		t.Fatal("User-Agent missing")
	}
	if !strings.Contains(got, "go-gui/") {
		t.Fatalf("User-Agent %q does not start with go-gui/", got)
	}
}

func TestDownloadImageStatusOK(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("pngdata"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	if _, err := os.Stat(base + ".png"); err != nil {
		t.Fatalf("expected cached png: %v", err)
	}
	resolved := StateMapRead[string, string](w, nsImageResolved)
	if resolved == nil {
		t.Fatal("expected resolved-path cache populated")
	}
	if p, ok := resolved.Get(srv.URL); !ok || p != base+".png" {
		t.Fatalf("resolved cache got (%q, %v), want (%q, true)",
			p, ok, base+".png")
	}
}

func TestDownloadImageStatus429(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("error body"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	for _, ext := range []string{".png", ".jpg", ".svg"} {
		if _, err := os.Stat(base + ext); err == nil {
			t.Fatalf("expected no cached file for 429, found %s",
				base+ext)
		}
	}
}

func TestDownloadImageRejectsNonImageContentType(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>not an image</html>"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	for _, ext := range []string{".png", ".jpg", ".svg"} {
		if _, err := os.Stat(base + ext); err == nil {
			t.Fatalf("non-image body was cached at %s", base+ext)
		}
	}
}

func TestDownloadImageContentLengthTooLarge(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			// Declare a body larger than maxBytes; do not send it.
			w.Header().Set("Content-Length", "9999")
			w.WriteHeader(http.StatusOK)
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 10, w, nil)
	drainQueuedCommands(w)

	for _, ext := range []string{".png", ".jpg", ".svg"} {
		if _, err := os.Stat(base + ext); err == nil {
			t.Fatalf("oversize CL was written to %s", base+ext)
		}
	}
}

func TestDownloadImageBodySizeLimits(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			switch r.URL.Path {
			case "/exact":
				_, _ = w.Write(make([]byte, 10))
			case "/too-large":
				_, _ = w.Write(make([]byte, 11))
			}
		}))
	t.Cleanup(srv.Close)

	t.Run("exact", func(t *testing.T) {
		dir := t.TempDir()
		base := filepath.Join(dir, "img_exact")
		w := &Window{}
		w.ctx = t.Context()

		downloadImage(t.Context(), getDownloadSem(w), srv.URL+"/exact", base, 10, w, nil)
		drainQueuedCommands(w)

		if _, err := os.Stat(base + ".png"); err != nil {
			t.Fatalf("expected exact-sized body to be written, but got error: %v", err)
		}
	})

	t.Run("too large", func(t *testing.T) {
		dir := t.TempDir()
		base := filepath.Join(dir, "img_large")
		w := &Window{}
		w.ctx = t.Context()

		downloadImage(t.Context(), getDownloadSem(w), srv.URL+"/too-large", base, 10, w, nil)
		drainQueuedCommands(w)

		for _, ext := range []string{".png", ".jpg", ".svg"} {
			if _, err := os.Stat(base + ext); err == nil {
				t.Fatalf("oversized body was cached at %s", base+ext)
			}
		}
	})
}

func TestDownloadImageFetcherError(t *testing.T) {
	resetDownloadSem()
	url := "http://example.invalid/x.png"
	fetcher := func(
		_ context.Context, _ string,
	) (*http.Response, error) {
		return nil, errors.New("network is unreachable")
	}

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{Config: WindowCfg{ImageFetcher: fetcher}}
	w.ctx = t.Context()

	// Mark the URL as resolveImageSrc does, so the check below sees the
	// download remove it.
	w.viewState.activeDownloads = map[string]struct{}{url: {}}

	downloadImage(t.Context(), getDownloadSem(w), url, base, 0, w, nil)
	drainQueuedCommands(w)

	for _, ext := range []string{".png", ".jpg", ".svg"} {
		if _, err := os.Stat(base + ext); err == nil {
			t.Fatalf("fetcher error wrote %s", base+ext)
		}
	}
	// Active-download entry must be cleared so next frame retries.
	if _, ok := w.viewState.activeDownloads[url]; ok {
		t.Fatal("active download entry not cleared after error")
	}
}

func TestDownloadImageSVGExtension(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte(`<svg/>`))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	if _, err := os.Stat(base + ".svg"); err != nil {
		t.Fatalf("expected svg cached: %v", err)
	}
	resolved := StateMapRead[string, string](w, nsImageResolved)
	if p, _ := resolved.Get(srv.URL); p != base+".svg" {
		t.Fatalf("resolved path %q, want %q", p, base+".svg")
	}
}

func TestGetDownloadSemClampsOversizeConfig(t *testing.T) {
	resetDownloadSem()
	t.Cleanup(resetDownloadSem)
	w := &Window{Config: WindowCfg{
		MaxImageDownloads: 10000,
	}}
	sem := getDownloadSem(w)
	if got := cap(sem); got != maxConcurrentImageDownloads {
		t.Fatalf("semaphore cap %d, want %d",
			got, maxConcurrentImageDownloads)
	}
}

func TestDownloadImageUsesConfigFetcher(t *testing.T) {
	resetDownloadSem()
	var calls atomic.Int32
	fetcher := func(
		ctx context.Context, url string,
	) (*http.Response, error) {
		calls.Add(1)
		req, err := http.NewRequestWithContext(
			ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "custom/1")
		return http.DefaultClient.Do(req)
	}

	var seenUA string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			seenUA = r.UserAgent()
			mu.Unlock()
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("x"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{Config: WindowCfg{ImageFetcher: fetcher}}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	if calls.Load() != 1 {
		t.Fatalf("fetcher calls = %d, want 1", calls.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	if seenUA != "custom/1" {
		t.Fatalf("UA = %q, want custom/1", seenUA)
	}
}

func TestDownloadImageSemaphoreCap(t *testing.T) {
	resetDownloadSem()
	t.Cleanup(resetDownloadSem)

	const maxCap = 2
	const starts = 10

	var inflight atomic.Int32
	var peak atomic.Int32
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			cur := inflight.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			<-release
			inflight.Add(-1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("x"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	w := &Window{Config: WindowCfg{MaxImageDownloads: maxCap}}
	w.ctx = t.Context()

	var wg sync.WaitGroup
	for i := range starts {
		wg.Go(func() {
			base := filepath.Join(
				dir, fmt.Sprintf("img%d", i))
			downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
		})
	}

	// Let goroutines queue; a few should be in flight.
	deadline := time.Now().Add(2 * time.Second)
	for inflight.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	// Release all.
	close(release)
	wg.Wait()
	drainQueuedCommands(w)

	if got := peak.Load(); got > maxCap {
		t.Fatalf("peak concurrency %d exceeds cap %d", got, maxCap)
	}
}

// A non-nil per-call override fetcher must preempt
// WindowCfg.ImageFetcher for that download only. Routes the two
// fetchers with counters and verifies the override receives the
// request while the config fetcher stays idle.
func TestDownloadImage_OverrideFetcherPreemptsConfig(t *testing.T) {
	resetDownloadSem()
	var cfgHits, overrideHits atomic.Int32
	cfgFetcher := func(
		ctx context.Context, url string,
	) (*http.Response, error) {
		cfgHits.Add(1)
		return defaultImageFetcher(ctx, url)
	}
	overrideFetcher := func(
		ctx context.Context, url string,
	) (*http.Response, error) {
		overrideHits.Add(1)
		return defaultImageFetcher(ctx, url)
	}
	srv := httptest.NewServer(http.HandlerFunc(
		func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Set("Content-Type", "image/png")
			_, _ = rw.Write([]byte{
				0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{Config: WindowCfg{ImageFetcher: cfgFetcher}}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, overrideFetcher)
	drainQueuedCommands(w)

	if got := overrideHits.Load(); got != 1 {
		t.Errorf("override hits = %d, want 1", got)
	}
	if got := cfgHits.Load(); got != 0 {
		t.Errorf("config fetcher hits = %d, want 0 (override wins)", got)
	}
}

// A nil override falls back to WindowCfg.ImageFetcher, preserving
// backward compatibility for ResolveImageSrc callers.
func TestDownloadImage_NilOverrideFallsBackToConfig(t *testing.T) {
	resetDownloadSem()
	var cfgHits atomic.Int32
	cfgFetcher := func(
		ctx context.Context, url string,
	) (*http.Response, error) {
		cfgHits.Add(1)
		return defaultImageFetcher(ctx, url)
	}
	srv := httptest.NewServer(http.HandlerFunc(
		func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Set("Content-Type", "image/png")
			_, _ = rw.Write([]byte{
				0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{Config: WindowCfg{ImageFetcher: cfgFetcher}}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	if got := cfgHits.Load(); got != 1 {
		t.Errorf("config fetcher hits = %d, want 1 on nil override", got)
	}
}

// drainQueuedCommands runs any commands the downloader queued so
// the active-downloads map reflects completion.
func drainQueuedCommands(w *Window) {
	w.commandsMu.Lock()
	cmds := w.commands
	w.commands = nil
	w.commandsMu.Unlock()
	for _, c := range cmds {
		if c.windowFn != nil {
			c.windowFn(w)
		}
	}
}

// A body whose type no decoder accepts (e.g. webp served where
// only png/jpeg/svg decode) must be rejected before caching,
// not stored under a wrong extension to fail decode every frame.
func TestDownloadImageRejectsUnsupportedContentType(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write([]byte("RIFF....WEBP"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	// Mark the URL as resolveImageSrc does, so the check below sees the
	// download remove it.
	w.viewState.activeDownloads = map[string]struct{}{srv.URL: {}}

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	for _, ext := range []string{".png", ".jpg", ".svg"} {
		if _, err := os.Stat(base + ext); err == nil {
			t.Fatalf("unsupported body was cached at %s", base+ext)
		}
	}
	if _, ok := w.viewState.activeDownloads[srv.URL]; ok {
		t.Fatal("active download entry not cleared after reject")
	}
}

// A completed download lands atomically: no temp fragments remain
// beside the cache file, and the file is owner-only (0600).
func TestDownloadImageAtomicWrite(t *testing.T) {
	resetDownloadSem()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("pngdata"))
		}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	base := filepath.Join(dir, "img")
	w := &Window{}
	w.ctx = t.Context()

	downloadImage(t.Context(), getDownloadSem(w), srv.URL, base, 0, w, nil)
	drainQueuedCommands(w)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "img.png" {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Fatalf("dir = %v, want [img.png]", names)
	}
	info, err := os.Stat(base + ".png")
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no owner-only bit: CreateTemp's 0600 lands
	// as 0666 there, so the mode assertion is Unix-only. The
	// single-entry assertion above is the atomicity coverage
	// on every platform.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("cache mode = %o, want 600", info.Mode().Perm())
	}
}

// While a download is in flight the resolver short-circuits before
// the filesystem probe: a cache file landing mid-flight must not be
// picked up until the completing download publishes it through the
// resolved-path cache.
func TestResolveImageSrcInFlightSkipsProbe(t *testing.T) {
	resetDownloadSem()
	url := "http://example.invalid/" + t.Name() + ".png"
	t.Cleanup(func() { removeCachedFor(url) })

	blocked := make(chan struct{})
	t.Cleanup(func() { close(blocked) })
	w := &Window{
		Config: WindowCfg{
			ImageFetcher: func(
				ctx context.Context, _ string,
			) (*http.Response, error) {
				select {
				case <-blocked:
				case <-ctx.Done():
				}
				return nil, context.Canceled
			},
		},
	}

	if got := resolveImageSrc(w, url); got != "" {
		t.Fatalf("first resolve = %q, want \"\"", got)
	}
	// Simulate the file appearing (e.g. another window's download
	// finishing) while this window still tracks the URL as active.
	hash := hashString(url)
	cacheDir := filepath.Join(os.TempDir(), "gui_cache", "images")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	landed := filepath.Join(cacheDir,
		strconv.FormatUint(hash, 16)) + ".png"
	if err := os.WriteFile(landed, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resolveImageSrc(w, url); got != "" {
		t.Fatalf("in-flight resolve = %q, want \"\"", got)
	}
}

// urlDigest must always yield "url="+8 hex chars. FormatUint
// drops leading zeros, so a hash below 16^7 sliced raw would
// panic; the %016x padding keeps the slice safe by
// construction, and this pins the shape over many inputs.
func TestUrlDigestAlwaysEightHex(t *testing.T) {
	urls := []string{
		"", "https://example.invalid/x.png?token=secret",
		"http://example.invalid/" + strings.Repeat("a", 300),
	}
	for i := range 1000 {
		urls = append(urls,
			"http://example.invalid/i/"+strconv.Itoa(i)+".png")
	}
	for _, u := range urls {
		got := urlDigest(u)
		if len(got) != 12 || !strings.HasPrefix(got, "url=") {
			t.Fatalf("urlDigest(%q) = %q, want url=+8 hex", u, got)
		}
		if _, err := strconv.ParseUint(got[4:], 16, 64); err != nil {
			t.Fatalf("urlDigest(%q) suffix not hex: %v", u, err)
		}
	}
}
