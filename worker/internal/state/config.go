package state

import "sync"

type Config struct {
	mu  sync.RWMutex
	url string
}

func NewConfig() *Config {
	return &Config{}
}

func (c *Config) Set(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.url = url
}

func (c *Config) Get() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.url
}

func (c *Config) IsEmpty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.url == ""
}
