package inmemorycache

import "fmt"

type cache struct {
	data map[string]interface{}
}

type Cache interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}) error
	Delete(key string) error
}

func (c *cache) Get(key string) (interface{}, error) {
	value, ok := c.data[key]
	if !ok {
		return nil, fmt.Errorf("key not found")
	}
	return value, nil
}

func (c *cache) Set(key string, value interface{}) error {
	c.data[key] = value
	return nil
}

func (c *cache) Delete(key string) error {
	delete(c.data, key)
	return nil
}

func New() Cache {
	return &cache{
		data: make(map[string]interface{}),
	}
}
