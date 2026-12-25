package main

import (
	"fmt"
	"hash/maphash"
	"runtime"
	"slices"
	"sync"
)

type server struct {
	name string
	mu   sync.Mutex
	cond *sync.Cond
	in   sync.Cond
}

var sink [][]byte

func churn() {
	for r := 0; r < 4; r++ {
		for i := 0; i < 2000; i++ {
			sink = append(sink, make([]byte, 100+i%900))
			if len(sink) > 300 {
				sink = sink[150:]
			}
		}
		runtime.GC()
	}
}

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	var keep []*server
	for i := 0; i < 200; i++ {
		s := &server{name: fmt.Sprint("s", i)}
		s.cond = sync.NewCond(&s.mu)
		s.in.L = &s.mu
		s.cond.Signal()
		s.in.Signal()
		keep = append(keep, s)
	}
	churn()
	count := func(f func(*server)) int {
		n := 0
		for _, s := range keep {
			func() {
				defer func() {
					if recover() != nil {
						n++
					}
				}()
				f(s)
			}()
		}
		return n
	}
	try("NewCond: panics of 200 after GC", func() any { return count(func(s *server) { s.cond.Signal() }) })
	try("Cond field: panics of 200 after GC", func() any { return count(func(s *server) { s.in.Signal() }) })
	seed := maphash.MakeSeed()
	p, q := &server{name: "p"}, new(int)
	hp, hq := maphash.Comparable(seed, p), maphash.Comparable(seed, q)
	churn()
	try("maphash *struct same after GC", func() any { return maphash.Comparable(seed, p) == hp })
	try("maphash *int same after GC", func() any { return maphash.Comparable(seed, q) == hq })
	a := []string{"a", "b", "c", "d", "e"}
	try("slices.Insert from itself", func() any { return slices.Insert(a[:3:5], 1, a[1:3]...) })
	b := []int{1, 2, 3, 4, 5}
	try("slices.Replace from itself", func() any { return slices.Replace(b[:4:5], 0, 1, b[2:4]...) })
	runtime.KeepAlive(sink)
}
