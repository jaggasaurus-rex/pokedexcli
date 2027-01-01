package pokecache

func (c *Cache) Add(key string, val []byte) {
	c.DataCache[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	value, ok := c.DataCache[key]
	return value, ok
}