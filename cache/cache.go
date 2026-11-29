package pokecache

import (
	"sync"
	"time"
)

type cache struct {
	data  map[string]cacheEntry
	mutex sync.Mutex
}
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *cache {
	ticker := time.NewTicker(interval)
	c := &cache{data: make(map[string]cacheEntry)}
	go c.reapLoop(ticker, interval)
	return c
}

func (c *cache) reapLoop(ticker *time.Ticker, interval time.Duration) {
	for range ticker.C {
		c.mutex.Lock()
		cutoff := time.Now().Add(interval)
		for key, entry := range c.data {
			if entry.createdAt.Before(cutoff) {
				delete(c.data, key)
			}
		}
		c.mutex.Unlock()
	}
}

func (c *cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	entry, exists := c.data[key]
	if exists {
		return entry.val, true
	}
	return nil, false
}
