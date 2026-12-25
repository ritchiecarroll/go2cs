package main

import "fmt"

type Cache[K comparable, V any] struct{ m map[K]V }

func (c *Cache[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }
func main() {
	c := &Cache[string, [2]int]{map[string][2]int{"a": {1, 2}}}
	v, _ := c.Get("a")
	v[0] = 9
	fmt.Println(c.m)
}
