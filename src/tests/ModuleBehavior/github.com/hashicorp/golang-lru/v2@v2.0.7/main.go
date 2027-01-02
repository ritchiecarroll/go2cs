package main

import (
	"fmt"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/hashicorp/golang-lru/v2/simplelru"
)

type point struct{ X, Y int }
type shape struct {
	Name string
	P    [2]point
}

func main() {
	c, err := lru.NewWithEvict(2, func(k point, v shape) { fmt.Println("out", k, v.Name) })
	fmt.Println(err)
	c.Add(point{1, 1}, shape{Name: "a", P: [2]point{{1, 2}}})
	c.Add(point{2, 2}, shape{Name: "b"})
	v, ok := c.Get(point{1, 1})
	v.P[0].X = 9
	w, _ := c.Peek(point{1, 1})
	fmt.Println(v, w, ok, c.Len(), c.Keys())
	fmt.Println(c.Add(point{3, 3}, shape{Name: "c"}), c.Contains(point{2, 2}))
	k, old, ok := c.RemoveOldest()
	fmt.Println(k, old, ok, c.Values())
	_, err = lru.New[string, int](0)
	fmt.Println(err)
	q, _ := lru.New2Q[string, int](4)
	for i, s := range []string{"a", "b", "a", "c", "d", "e"} {
		q.Add(s, i)
	}
	n, ok := q.Get("a")
	fmt.Println(n, ok, q.Len())
	e := expirable.NewLRU[string, []int](3, nil, time.Hour)
	e.Add("x", []int{1, 2})
	s, ok := e.Get("x")
	fmt.Println(s, ok, len(s))
	var l simplelru.LRUCache[int, *point]
	l, _ = simplelru.NewLRU[int, *point](1, nil)
	p := &point{4, 4}
	l.Add(1, p)
	p.X = 5
	g, _ := l.Get(1)
	fmt.Println(*g, g == p)
	var wg sync.WaitGroup
	t, _ := lru.New[int, int](100)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 50 {
				t.Add(i*50+j, j)
			}
		}()
	}
	wg.Wait()
	fmt.Println(t.Len())
}
