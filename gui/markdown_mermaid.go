package gui

// markdown_mermaid.go implements diagram caching and async
// mermaid diagram fetching via the Kroki API.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-gui-org/go-gui/gui/markdown"
)

const (
	maxConcurrentDiagramFetches = 8
	maxDiagramResponseBytes     = 10 * 1024 * 1024
	diagramFetchTimeout         = 30 * time.Second
)

// diagramHTTPClient is shared by defaultMathFetcher and
// defaultMermaidFetcher to avoid per-request allocation.
// Access it through the helpers below. Tests swap in a stub
// transport, and fetches run on background goroutines, so
// direct reads and writes race.
var (
	diagramHTTPClient   = &http.Client{Timeout: diagramFetchTimeout}
	diagramHTTPClientMu sync.RWMutex
)

// getDiagramHTTPClient returns the shared diagram client.
func getDiagramHTTPClient() *http.Client {
	diagramHTTPClientMu.RLock()
	defer diagramHTTPClientMu.RUnlock()
	return diagramHTTPClient
}

// setDiagramHTTPClient swaps the shared diagram client.
// Production code never calls it. Tests call it to install
// a stub transport, and they must restore the previous
// client when the test ends. A nil client keeps the current
// one, so a bad swap cannot break later fetches.
func setDiagramHTTPClient(c *http.Client) {
	if c == nil {
		return
	}
	diagramHTTPClientMu.Lock()
	defer diagramHTTPClientMu.Unlock()
	diagramHTTPClient = c
}

// DiagramState represents the loading state of a diagram.
type diagramState uint8

// DiagramState constants.
const (
	diagramLoading diagramState = iota
	diagramReady
	diagramError
)

// DiagramCacheEntry stores cached diagram data.
type diagramCacheEntry struct {
	pNGPath   string // temp file path
	Error     string
	RequestID uint64
	Width     float32
	Height    float32
	dPI       float32 // DPI used for rendering
	State     diagramState
}

// BoundedDiagramCache is a FIFO cache for diagram entries.
// Custom cache (not BoundedMap) — needs png_path cleanup
// on evict/overwrite.
type boundedDiagramCache struct {
	data         map[int64]diagramCacheEntry
	order        []int64
	maxSize      int
	loadingCount int
}

// NewBoundedDiagramCache creates a diagram cache with the
// given capacity.
func newBoundedDiagramCache(maxSize int) *boundedDiagramCache {
	if maxSize < 1 {
		maxSize = 50
	}
	return &boundedDiagramCache{
		data:    make(map[int64]diagramCacheEntry),
		maxSize: maxSize,
	}
}

// Get returns a cached diagram entry.
func (c *boundedDiagramCache) Get(
	key int64,
) (diagramCacheEntry, bool) {
	e, ok := c.data[key]
	return e, ok
}

// Set adds a diagram entry. Evicts the oldest finished entry if at capacity.
// Cleans up old temp files on overwrite or eviction.
func (c *boundedDiagramCache) Set(
	key int64, value diagramCacheEntry,
) {
	if c.maxSize < 1 {
		return
	}
	existing, exists := c.data[key]
	if exists {
		if existing.State == diagramLoading {
			c.loadingCount--
		}
		if existing.pNGPath != "" &&
			existing.pNGPath != value.pNGPath {
			removeDiagramPNG(existing.pNGPath)
		}
	} else {
		if len(c.data) >= c.maxSize {
			c.evictOldestFinished()
		}
		c.order = append(c.order, key)
	}
	if value.State == diagramLoading {
		c.loadingCount++
	}
	c.data[key] = value
}

// evictOldestFinished drops the oldest entry that is not loading. A loading
// entry is the only record of its running fetch: without it the next view pass
// starts the same fetch again, and loadingCount no longer limits the fetches
// (#1599). If every entry is loading, nothing is dropped and the cache grows
// past maxSize, by at most maxConcurrentDiagramFetches entries.
func (c *boundedDiagramCache) evictOldestFinished() {
	for i, key := range c.order {
		e := c.data[key]
		if e.State == diagramLoading {
			continue
		}
		if e.pNGPath != "" {
			removeDiagramPNG(e.pNGPath)
		}
		delete(c.data, key)
		c.order = slices.Delete(c.order, i, i+1)
		return
	}
}

// LoadingCount returns entries in loading state.
// exportaudit:keep — collides with the loadingCount cache field
func (c *boundedDiagramCache) LoadingCount() int {
	return c.loadingCount
}

// Len returns the number of entries.
func (c *boundedDiagramCache) Len() int {
	return len(c.data)
}

// Clear removes all entries and deletes temp files.
func (c *boundedDiagramCache) Clear() {
	for _, e := range c.data {
		if e.pNGPath != "" {
			removeDiagramPNG(e.pNGPath)
		}
	}
	clear(c.data)
	c.order = c.order[:0]
	c.loadingCount = 0
}

// diagramCacheShouldApplyResult checks if a result should
// be applied (entry still loading with same request ID).
func diagramCacheShouldApplyResult(
	cache *boundedDiagramCache, hash int64, requestID uint64,
) bool {
	if cache == nil {
		return false
	}
	e, ok := cache.Get(hash)
	if !ok {
		return false
	}
	return e.State == diagramLoading &&
		e.RequestID == requestID
}

// finishDiagramFetch decodes PNG body, stores it, and
// queues a cache update. Shared by math and mermaid fetchers.
func finishDiagramFetch(
	w *Window, body []byte, hash int64,
	requestID uint64, dpi float32, kind string,
) {
	img, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		queueDiagramError(w, hash, requestID,
			"PNG decode: "+err.Error())
		return
	}

	bounds := img.Bounds()
	imgW := float32(bounds.Dx())
	imgH := float32(bounds.Dy())

	ref, err := storeDiagramPNG(body, hash, kind)
	if err != nil {
		queueDiagramError(w, hash, requestID,
			"store PNG: "+err.Error())
		return
	}

	w.QueueCommand(func(w *Window) {
		if !diagramCacheShouldApplyResult(
			w.viewState.diagramCache,
			hash, requestID) {
			removeDiagramPNG(ref)
			return
		}
		w.viewState.diagramCache.Set(hash,
			diagramCacheEntry{
				State:     diagramReady,
				pNGPath:   ref,
				Width:     imgW,
				Height:    imgH,
				dPI:       dpi,
				RequestID: requestID,
			})
		w.InvalidateLayout()
	})
}

// fetchMermaidAsync fetches a mermaid diagram in a background
// goroutine. Uses cfg.MermaidFetcher when non-nil, otherwise
// defaults to the Kroki API.
//
// PRIVACY NOTE: Mermaid source may be sent to external
// third-party API (kroki.io) for rendering.
func fetchMermaidAsync(
	w *Window, source string, hash int64,
	requestID uint64, fetcher MermaidFetcher,
) {
	actualFetcher := fetcher
	if actualFetcher == nil {
		actualFetcher = defaultMermaidFetcher
	}
	ctx := w.Ctx()
	go func() {
		if len(source) > markdown.MaxMermaidSourceLen {
			queueDiagramError(w, hash, requestID,
				"Mermaid source too large")
			return
		}

		body, err := actualFetcher(ctx, source)
		if err != nil {
			queueDiagramError(w, hash, requestID,
				err.Error())
			return
		}

		finishDiagramFetch(w, body, hash, requestID, 0, "mermaid")
	}()
}

// defaultMermaidFetcher renders Mermaid diagrams via the
// public Kroki API.
var defaultMermaidFetcher = KrokiMermaidFetcher("https://kroki.io")

// KrokiMermaidFetcher returns a MermaidFetcher that renders
// through the Kroki server at baseURL, for example a
// self-hosted "http://localhost:8000". A trailing slash on
// baseURL is ignored. The fetcher keeps the limits of the
// default one: the source and response size caps, the
// non-200 error, and the shared diagram HTTP client. A
// malformed baseURL gives a fetch error, which the markdown
// view shows in place of the diagram.
// exportaudit:keep — caller-facing config (issue #1147)
func KrokiMermaidFetcher(baseURL string) MermaidFetcher {
	// Build the endpoint once, so each fetch does not
	// concatenate it again.
	endpoint := strings.TrimRight(baseURL, "/") + "/mermaid/png"
	return func(ctx context.Context, source string) ([]byte, error) {
		return fetchKrokiMermaid(ctx, endpoint, source)
	}
}

// fetchKrokiMermaid POSTs source to a Kroki mermaid PNG
// endpoint and returns the image bytes.
func fetchKrokiMermaid(ctx context.Context, endpoint, source string) ([]byte, error) {
	// Defense-in-depth: caller guards this, but clamp here so
	// a direct call can't pass an unbounded payload.
	if len(source) > markdown.MaxMermaidSourceLen {
		return nil, errors.New("mermaid source too large")
	}
	payload, err := json.Marshal(map[string]string{
		"diagram_source": source,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := getDiagramHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxDiagramResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		preview := truncatePreview(string(body), 200)
		return nil, fmt.Errorf(
			"HTTP %d: %s", resp.StatusCode, preview)
	}
	if len(body) > maxDiagramResponseBytes {
		return nil, fmt.Errorf(
			"response too large (%dMB)",
			len(body)/1024/1024)
	}
	return body, nil
}
