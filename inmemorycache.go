package inmemorycache

import (
	"fmt"
	"sync"
	"time"
)

type cacheItem struct {
	Value   interface{}
	Expires time.Time
}

type cache struct {
	data map[string]cacheItem
	mu   sync.Mutex
}

type Cache interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}, ttl time.Duration) error
	Delete(key string) error
}

func (c *cache) Get(key string) (interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.data[key]
	if !ok {
		return nil, fmt.Errorf("key not found")
	}

	if !item.Expires.IsZero() && time.Now().After(item.Expires) {
		delete(c.data, key)
		return nil, fmt.Errorf("key expired")
	}

	return item.Value, nil
}

func (c *cache) Set(key string, value interface{}, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expires time.Time
	if ttl > 0 {
		expires = time.Now().Add(ttl)
	}

	c.data[key] = cacheItem{
		Value:   value,
		Expires: expires,
	}

	return nil
}

func (c *cache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, ok := c.data[key]
	if !ok {
		return fmt.Errorf("key not found")
	}

	delete(c.data, key)
	return nil
}

func New() Cache {
	return &cache{
		data: make(map[string]cacheItem),
		mu:   sync.Mutex{},
	}
}
