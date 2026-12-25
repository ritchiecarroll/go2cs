package main

import (
	"fmt"
)

type c[K comparable, V any] struct{ m map[K]V }

func (c *c[K, V]) copyOf() map[K]V {
	n := map[K]V{}
	for k, v := range c.m {
		n[k] = v
	}
	return n
}
func cp[T any](s []T) []T {
	d := make([]T, len(s))
	copy(d, s)
	v := s[0]
	d[0] = v
	return append(d, v)
}
func main() {
	x := &c[string, [2]int]{map[string][2]int{"a": {1, 2}}}
	fmt.Println(x.copyOf(), cp([][2]int{{3, 4}}))
}
