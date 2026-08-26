package infrastructure

import (
	"context"
	"sync"
	"time"
)

type CacheItem struct {
	Value   []byte
	Expires time.Time
	ETag    string
}
type TTLCache struct {
	mu    sync.RWMutex
	items map[string]CacheItem
	ttl   time.Duration
}

func NewTTLCache(ttl time.Duration) *TTLCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &TTLCache{items: map[string]CacheItem{}, ttl: ttl}
}
func (c *TTLCache) Set(ctx context.Context, key string, val []byte, etag string) {
	if ctx.Err() != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = CacheItem{Value: append([]byte(nil), val...), Expires: time.Now().Add(c.ttl), ETag: etag}
}
func (c *TTLCache) Get(ctx context.Context, key string) ([]byte, string, bool) {
	if ctx.Err() != nil {
		return nil, "", false
	}
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(item.Expires) {
		if ok {
			c.Delete(ctx, key)
		}
		return nil, "", false
	}
	return append([]byte(nil), item.Value...), item.ETag, true
}
func (c *TTLCache) Delete(_ context.Context, key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}
func (c *TTLCache) Purge() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for k, v := range c.items {
		if now.After(v.Expires) {
			delete(c.items, k)
		}
	}
}
func (c *TTLCache) Size() int { c.mu.RLock(); defer c.mu.RUnlock(); return len(c.items) }
