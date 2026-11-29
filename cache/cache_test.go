package pokecache

import (
	"testing"
	"time"
)

func TestFreshEntryAvailable(t *testing.T) {
	c := NewCache(30 * time.Second)
	c.Add("fresh", []byte("value"))

	got, ok := c.Get("fresh")
	if !ok || string(got) != "value" {
		t.Fatalf("Get(fresh) = (%q, %t), want (%q, true)", got, ok, "value")
	}
}

func TestReapLoopRemovesOldEntry(t *testing.T) {
	const interval = 10 * time.Millisecond
	c := NewCache(interval)

	c.mutex.Lock()
	c.data["old"] = cacheEntry{
		createdAt: time.Now().Add(-10 * interval),
		val:       []byte("value"),
	}
	c.mutex.Unlock()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := c.Get("old"); !ok {
			return
		}
		time.Sleep(time.Millisecond)
	}

	t.Fatal("old entry was still cached after one second")
}
