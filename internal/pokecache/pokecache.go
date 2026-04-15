package pokecache

import (
	"time"
	"sync"
)

type cacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

type Cache struct {
	entryMap		map[string]cacheEntry
	mu				*sync.Mutex
}

func (c *Cache) reapLoop(interval time.Duration, ticker *time.Ticker) {
	for range ticker.C {
		c.mu.Lock()

		for k, v := range c.entryMap {
			if time.Since(v.createdAt) > interval {
				delete(c.entryMap, k)
			}
		}

		c.mu.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		entryMap: 	map[string]cacheEntry{},
		mu:			&sync.Mutex{},
	}

	ticker := time.NewTicker(interval)
	go c.reapLoop(interval, ticker)

	return c
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entryMap[key] = cacheEntry {
		createdAt:	time.Now(),
		val:		value,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.entryMap[key]
	if !ok {
		return nil, false
	}

	return elem.val, true
}
