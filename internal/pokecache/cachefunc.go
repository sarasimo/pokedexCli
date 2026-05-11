package pockecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	value     []byte
}

type Cache struct {
	mu    *sync.Mutex
	entry map[string]cacheEntry
}

func NewCache(interval time.Duration) Cache {
	//go time.Tick(interval)
	var newCache Cache
	go newCache.reapLoop()
	return newCache
}

func (c Cache) Add(key string, val []byte) {
	var newEntry = cacheEntry{
		createdAt: time.Now(),
		value:     val,
	}
	c.entry[key] = newEntry
}

func (c Cache) Get(key string) []byte {
	var val []byte
	if foundEntry, ok := c.entry[key]; ok {
		val = foundEntry.value
	}
	return val
}

func (c Cache) reapLoop() {

}
