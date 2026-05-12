package pokecache

import (
	"sync"
	"time"
	"fmt"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mu    *sync.Mutex
	entry map[string]cacheEntry
}

func NewCache(interval time.Duration) Cache {
	//fmt.Println("Creating new Cache")
	newCache := Cache{
		entry: make(map[string]cacheEntry),
		mu:    &sync.Mutex{},
	}
	go newCache.reapLoop(interval)
	return newCache
}

func (c Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Println("Adding to Cache", key)
	var newEntry = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       value,
	}
	c.entry[key] = newEntry
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	foundEntry, ok := c.entry[key]
	return foundEntry.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.entry {
		if v.createdAt.Before(now.Add(-last)) {
			delete(c.entry, k)
		}
	}
}
