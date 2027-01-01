package pokecache

type Cache struct {
	DataCache map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		DataCache: make(map[string][]byte),
	}
}