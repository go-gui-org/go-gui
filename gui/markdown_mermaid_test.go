package gui

import (
	"context"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui/markdown"
)

func TestMarkdownMermaid(t *testing.T) {
	style := DefaultMarkdownStyle()
	blocks := markdownToBlocks(
		"```mermaid\ngraph TD\n  A-->B\n```\n", style)
	if len(blocks) == 0 {
		t.Fatal("expected at least one block")
	}
	found := false
	for _, b := range blocks {
		if b.IsCode && b.CodeLanguage == "mermaid" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected mermaid code block")
	}
}

func TestMarkdownMermaidAltFence(t *testing.T) {
	style := DefaultMarkdownStyle()
	blocks := markdownToBlocks(
		"~~~mermaid\ngraph TD\n  A-->B\n~~~\n", style)
	found := false
	for _, b := range blocks {
		if b.IsCode && b.CodeLanguage == "mermaid" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected mermaid code block with tilde fence")
	}
}

func TestDiagramCacheBasicOps(t *testing.T) {
	cache := newBoundedDiagramCache(10)
	entry := diagramCacheEntry{
		State:     diagramLoading,
		RequestID: 42,
	}
	cache.Set(100, entry)
	got, ok := cache.Get(100)
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got.RequestID != 42 {
		t.Fatalf("requestID: got %d", got.RequestID)
	}
	if cache.LoadingCount() != 1 {
		t.Fatalf("loading count: got %d", cache.LoadingCount())
	}
}

func TestDiagramCacheReplacesOldEntry(t *testing.T) {
	cache := newBoundedDiagramCache(10)
	cache.Set(100, diagramCacheEntry{
		State:     diagramLoading,
		RequestID: 1,
	})
	cache.Set(100, diagramCacheEntry{
		State:     diagramReady,
		RequestID: 2,
		Width:     100,
		Height:    50,
	})
	got, ok := cache.Get(100)
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got.State != diagramReady || got.RequestID != 2 {
		t.Fatalf("expected ready/2, got %v/%d",
			got.State, got.RequestID)
	}
}

func TestDiagramCacheEviction(t *testing.T) {
	cache := newBoundedDiagramCache(3)
	for i := range 5 {
		cache.Set(int64(i), diagramCacheEntry{
			State:     diagramReady,
			RequestID: uint64(i),
		})
	}
	if cache.Len() > 3 {
		t.Fatalf("cache should not exceed capacity: len=%d",
			cache.Len())
	}
}

// TestDiagramCacheEvictionKeepsLoading covers the diagram side of #1599. A
// loading entry is the only record of its running fetch, so eviction must
// take the oldest finished entry instead. Without the record, the next view
// pass starts the fetch again and the loading count is too low.
func TestDiagramCacheEvictionKeepsLoading(t *testing.T) {
	cache := newBoundedDiagramCache(3)
	cache.Set(0, diagramCacheEntry{State: diagramLoading, RequestID: 7})
	for i := int64(1); i <= 5; i++ {
		cache.Set(i, diagramCacheEntry{State: diagramReady})
	}

	if got, ok := cache.Get(0); !ok || got.RequestID != 7 {
		t.Fatalf("loading entry evicted: got %+v, present %v", got, ok)
	}
	if got := cache.LoadingCount(); got != 1 {
		t.Errorf("LoadingCount() = %d, want 1", got)
	}
	if got := cache.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
	// The finished entries still leave oldest first.
	if _, ok := cache.Get(3); ok {
		t.Error("entry 3 is still cached, want it evicted")
	}

	// When its fetch ends, the entry can be evicted like any other.
	cache.Set(0, diagramCacheEntry{State: diagramReady})
	cache.Set(6, diagramCacheEntry{State: diagramReady})
	if _, ok := cache.Get(0); ok {
		t.Error("finished entry 0 is still cached, want it evicted")
	}
}

func TestDefaultMermaidFetcher_SourceTooLarge(t *testing.T) {
	longSource := strings.Repeat("x", markdown.MaxMermaidSourceLen+1)
	_, err := defaultMermaidFetcher(
		context.Background(), longSource)
	if err == nil {
		t.Fatal("expected error for oversized source")
	}
	if !strings.Contains(err.Error(), "too large") {
		t.Errorf("error should mention size: %v", err)
	}
}

func TestDiagramCacheClear(t *testing.T) {
	cache := newBoundedDiagramCache(10)
	cache.Set(1, diagramCacheEntry{State: diagramLoading})
	cache.Set(2, diagramCacheEntry{State: diagramReady})
	cache.Set(3, diagramCacheEntry{State: diagramLoading})
	cache.Clear()
	if cache.Len() != 0 {
		t.Fatalf("expected empty cache after clear: len=%d",
			cache.Len())
	}
	if cache.LoadingCount() != 0 {
		t.Fatalf("expected zero loading count after clear: got %d",
			cache.LoadingCount())
	}
}
