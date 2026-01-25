package state

type ConfigCache struct {
	Version int64
	URL     string
	ETag    string
}

func (c *ConfigCache) HasChanged(version int64) bool {
	return c.Version != version
}

func (c *ConfigCache) Update(version int64, url, etag string) {
	c.Version = version
	c.URL = url
	c.ETag = etag
}