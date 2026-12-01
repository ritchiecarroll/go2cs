package main

import (
	"fmt"
	"sync"
)

type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
}

func (c *Cache[K, V]) Put(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[K]V)
	}
	c.m[k] = v
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[k]
	return v, ok
}

type Service struct {
	Cache[string, int]
	name string
}

type Wrapper struct {
	*Cache[int, string]
}

func main() {
	s := &Service{name: "svc"}
	s.Put("a", 1)
	v, ok := s.Get("a")
	_, ok2 := s.Get("b")
	fmt.Println(s.name, v, ok, ok2, len(s.m))
	w := Wrapper{&Cache[int, string]{}}
	w.Put(1, "one")
	x, _ := w.Get(1)
	fmt.Println(x)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func() { defer wg.Done(); s.Put(fmt.Sprint(i), i) }()
	}
	wg.Wait()
	fmt.Println(len(s.m))
}
