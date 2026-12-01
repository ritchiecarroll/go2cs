package main

import "fmt"

type Cache[K comparable, V any] struct{ m map[K]V }

// a: a named result that every path assigns before it returns
func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	v, ok = c.m[k]
	return
}

// b: a local declared, then assigned on every path
func (c *Cache[K, V]) First(ks []K) V {
	var v V
	for _, k := range ks {
		v = c.m[k]
		break
	}
	return v
}

// c: the zero returned beside false; the caller tests ok
func (c *Cache[K, V]) Find(k K) (V, bool) {
	if v, ok := c.m[k]; ok {
		return v, true
	}
	var zero V
	return zero, false
}

// d: an exported generic function's zero, and an unexported twin
func Zero[T any]() T {
	var z T
	return z
}

func zero[T any]() T {
	var z T
	return z
}

// e: an exported generic function's named result assigned on every path
func Pick[T any](a, b T, first bool) (r T) {
	if first {
		r = a
	} else {
		r = b
	}
	return
}

func main() {
	c := &Cache[string, [2]int]{m: map[string][2]int{"a": {1, 2}}}
	fmt.Println(c.Get("a"))
	fmt.Println(c.First([]string{"a"}))
	fmt.Println(c.Find("a"))
	_, ok := c.Find("zz")
	fmt.Println(ok)
	fmt.Println(Zero[[2]int](), zero[[2]int]())
	fmt.Println(Pick([2]int{1, 1}, [2]int{2, 2}, false))
}
