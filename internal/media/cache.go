// Generated with AI assistance (Gemini Helium (Medium)).
package media

import (
	"container/list"
	"sync"
)

// LRUCache is a thread-safe generic LRU cache with an optional eviction callback.
type LRUCache[K comparable, V any] struct {
	mu      sync.Mutex
	maxLen  int
	items   map[K]*list.Element
	order   *list.List
	onEvict func(key K, val V)
}

type lruEntry[K comparable, V any] struct {
	key K
	val V
}

// NewLRUCache creates an LRU cache storing up to maxLen entries.
func NewLRUCache[K comparable, V any](maxLen int, onEvict func(key K, val V)) *LRUCache[K, V] {
	if maxLen <= 0 {
		maxLen = 1
	}
	return &LRUCache[K, V]{
		maxLen:  maxLen,
		items:   make(map[K]*list.Element, maxLen),
		order:   list.New(),
		onEvict: onEvict,
	}
}

// Get retrieves a value and promotes it to most-recently-used.
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(lruEntry[K, V]).val, true
	}
	var zero V
	return zero, false
}

// Put inserts or updates a value, evicting least-recently-used entries if needed.
func (c *LRUCache[K, V]) Put(key K, val V) {
	c.mu.Lock()
	var evicted []lruEntry[K, V]
	if el, ok := c.items[key]; ok {
		old := el.Value.(lruEntry[K, V])
		evicted = append(evicted, old)
		el.Value = lruEntry[K, V]{key: key, val: val}
		c.order.MoveToFront(el)
	} else {
		el := c.order.PushFront(lruEntry[K, V]{key: key, val: val})
		c.items[key] = el
		for c.order.Len() > c.maxLen {
			back := c.order.Back()
			if back == nil {
				break
			}
			ent := c.order.Remove(back).(lruEntry[K, V])
			delete(c.items, ent.key)
			evicted = append(evicted, ent)
		}
	}
	cb := c.onEvict
	c.mu.Unlock()

	if cb != nil {
		for _, e := range evicted {
			cb(e.key, e.val)
		}
	}
}

// Remove deletes a specific key if present.
func (c *LRUCache[K, V]) Remove(key K) {
	c.mu.Lock()
	el, ok := c.items[key]
	var ent lruEntry[K, V]
	if ok {
		ent = c.order.Remove(el).(lruEntry[K, V])
		delete(c.items, key)
	}
	cb := c.onEvict
	c.mu.Unlock()
	if ok && cb != nil {
		cb(ent.key, ent.val)
	}
}

// Clear removes all entries and invokes onEvict for each.
func (c *LRUCache[K, V]) Clear() {
	c.mu.Lock()
	evicted := make([]lruEntry[K, V], 0, len(c.items))
	for el := c.order.Front(); el != nil; el = el.Next() {
		evicted = append(evicted, el.Value.(lruEntry[K, V]))
	}
	c.items = make(map[K]*list.Element, c.maxLen)
	c.order.Init()
	cb := c.onEvict
	c.mu.Unlock()
	if cb != nil {
		for _, e := range evicted {
			cb(e.key, e.val)
		}
	}
}
