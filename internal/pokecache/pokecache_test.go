package pokecache

import "testing"

func TestGet(t *testing.T) {
	c := NewCache()
	c.Add("test1", []byte("test1"))

	got := c.Get("test1")

	if got != ([]bytes("test1"), true) {
		t.Errorf("expected test1, true, got something else")
	}
}
