package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/hashicorp/golang-lru/v2/simplelru"
	"github.com/patrickmn/go-cache"
)

type key struct {
	a string
	b [2]int
}

func main() {
	l, _ := lru.New[int, any](128)
	for i := 0; i < 256; i++ {
		l.Add(i, nil)
	}
	fmt.Println(l.Len(), l.Contains(127), l.Contains(128))
	var ev []string
	c, err := lru.NewWithEvict(2, func(k key, v string) { ev = append(ev, fmt.Sprint(k, v)) })
	fmt.Println(err, c.Add(key{"x", [2]int{1, 2}}, "1"), c.Add(key{"y", [2]int{}}, "2"))
	v, ok := c.Get(key{"x", [2]int{1, 2}})
	fmt.Println(v, ok, c.Add(key{"z", [2]int{}}, "3"), ev)
	v, ok = c.Peek(key{"y", [2]int{}})
	fmt.Printf("%q %v %v %v\n", v, ok, c.Keys(), c.Values())
	prev, ok, evicted := c.PeekOrAdd(key{"x", [2]int{1, 2}}, "9")
	fmt.Println(prev, ok, evicted, c.Resize(1), c.Len(), c.Remove(key{"none", [2]int{}}))
	c.Purge()
	fmt.Println(c.Len(), ev)
	_, err = lru.New[string, int](0)
	fmt.Println(err)
	s, _ := simplelru.NewLRU[string, int](3, nil)
	for i, k := range strings.Fields("a b c d") {
		s.Add(k, i)
	}
	k, n, ok := s.GetOldest()
	fmt.Println(k, n, ok, s.Keys())
	k, n, ok = s.RemoveOldest()
	fmt.Println(k, n, ok, s.Len())
	q, _ := lru.New2Q[string, int](4)
	for i, k := range strings.Fields("a b a c d e a f") {
		if _, ok := q.Get(k); !ok {
			q.Add(k, i)
		}
	}
	fmt.Println(q.Keys(), q.Len(), q.Contains("a"))
	e := expirable.NewLRU[string, int](5, func(k string, v int) { fmt.Println("expired", k, v) }, 60*time.Millisecond)
	e.Add("k", 1)
	x, ok := e.Get("k")
	fmt.Println(x, ok)
	time.Sleep(300 * time.Millisecond)
	x, ok = e.Get("k")
	fmt.Println(x, ok, e.Len())
	g := cache.New(5*time.Minute, 10*time.Minute)
	g.Set("foo", "bar", cache.DefaultExpiration)
	g.Set("n", 41, cache.NoExpiration)
	foo, found := g.Get("foo")
	fmt.Println(foo.(string), found, g.Add("foo", 1, 0), g.Increment("n", 1), g.ItemCount())
	nn, err := g.IncrementInt("n", 1)
	fmt.Println(nn, err, g.Increment("foo", 1), g.Replace("zz", 1, 0))
	g.OnEvicted(func(k string, v any) { fmt.Println("gone", k, v) })
	g.Delete("n")
	keys := []string{}
	for k, it := range g.Items() {
		keys = append(keys, fmt.Sprint(k, it.Expired()))
	}
	slices.Sort(keys)
	fmt.Println(keys)
	var wg sync.WaitGroup
	p, _ := lru.New[int, int](50)
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 1000 {
				p.Add((i*w)%200, i)
				p.Get(i % 200)
			}
		}()
	}
	wg.Wait()
	fmt.Println(p.Len())
}
