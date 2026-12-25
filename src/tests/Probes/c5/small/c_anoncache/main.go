package main

import "fmt"

type Cache[K comparable, V any] struct {
	entries []struct {
		k K
		v V
	}
}

func (c *Cache[K, V]) Put(k K, v V) {
	c.entries = append(c.entries, struct {
		k K
		v V
	}{k, v})
}
func main() { c := &Cache[string, int]{}; c.Put("a", 1); fmt.Println(c.entries) }
