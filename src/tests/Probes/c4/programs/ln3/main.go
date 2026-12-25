package main

import (
	"fmt"
	"runtime"
	"sort"
	"sync"
)

func at(s string) int {
	out := s
	for i := 1; i < 5; i++ {
		_, _, line, ok := runtime.Caller(i)
		if !ok || line == 290 {
			break
		}
		out += fmt.Sprint(" ", line)
	}
	fmt.Println(out)
	return len(s)
}

type S struct{ n int }

func (s *S) each(f func(int) int) *S { s.n += f(s.n); return s }

func three(a int, f func() int, b int) int { return a + f() + b }

func main() {
	s, n := &S{}, 0
	s.each(func(k int) int {
		n++
		return at("one")
	}).each(func(k int) int {
		n++
		return at("two")
	})
	x := three(at("arg"), func() int {
		n++
		return at("lit")
	}, at("last arg"))
	fmt.Println(x, n)
	if v := three(1, func() int {
		n++
		return at("if")
	}, at("if arg")); v > 0 {
		at("then")
	}
	for i := three(0, func() int { return at("for") + n }, 0); i > 0; i = 0 {
		at("body")
	}
	var once sync.Once
	once.Do(func() {
		s.n = 1
		at("once")
	})
	xs := []int{2, 1}
	sort.Slice(xs, func(i, j int) bool {
		if n > 0 {
			n = -1
			at("less")
		}
		return xs[i] < xs[j]
	})
	fmt.Println(
		at("p1"),
		func() int {
			n++
			return at("p2")
		}(),
		at("p3"),
	)
	defer func() {
		at("deferred")
	}()
	done := make(chan int)
	go func(k int) {
		n = k
		at("go")
		close(done)
	}(at("go arg"))
	<-done
	switch three(1, func() int {
		return at("switch") + n
	}, 1) {
	case 0:
	default:
		at("case")
	}
	y, z := three(1, func() int {
		return at("multi") + n
	}, 1), at("multi 2")
	_, _ = y, z
	r := func() int {
		return three(2, func() int {
			return at("ret") + n
		}, at("ret arg"))
	}
	r()
}
