package cache_test

import (
	"testing"
	"time"

	"github.com/silly/testProject/internal/cache"
)

func TestCacheMap_StoreAndLoad_WithCustomTTL(t *testing.T) {
	var c cache.CacheMap

	c.Store("k1", "v1", 1*time.Second)

	got, ok := c.Load("k1")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if got != "v1" {
		t.Fatalf("got %v, want %v", got, "v1")
	}
}

func TestCacheMap_StoreAndLoad_UsesDefaultTTL(t *testing.T) {
	var c cache.CacheMap

	c.Store("k2", 123) // no TTL -> default TTL

	got, ok := c.Load("k2")
	if !ok {
		t.Fatal("expected key to exist with default TTL")
	}
	if got != 123 {
		t.Fatalf("got %v, want %v", got, 123)
	}
}

func TestCacheMap_Load_ExpiredEntry(t *testing.T) {
	var c cache.CacheMap

	c.Store("k3", "v3", 20*time.Millisecond)
	time.Sleep(40 * time.Millisecond)

	got, ok := c.Load("k3")
	if ok {
		t.Fatalf("expected expired key to be missing, got value %v", got)
	}

	// verify expired key is removed
	_, ok = c.Load("k3")
	if ok {
		t.Fatal("expected expired key to be deleted from cache")
	}
}

func TestCacheMap_Delete(t *testing.T) {
	var c cache.CacheMap

	c.Store("k4", "v4", 1*time.Second)
	c.Delete("k4")

	_, ok := c.Load("k4")
	if ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestCacheMap_Load_MissingKey(t *testing.T) {
	var c cache.CacheMap

	got, ok := c.Load("missing")
	if ok {
		t.Fatalf("expected missing key to return ok=false, got value %v", got)
	}
	if got != nil {
		t.Fatalf("expected missing key value to be nil, got %v", got)
	}
}
