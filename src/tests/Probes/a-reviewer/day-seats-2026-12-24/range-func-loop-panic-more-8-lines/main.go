// More of the kept range-over-func loop: an iterator that panics itself, generic and method iterators, library
// iterators, a loop in a select case, and a panic two kept loops deep in two functions.
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
	"sync"
)

var blockCh = make(chan int, 100)

func block() { blockCh <- 1; <-blockCh }

var log []string

func note(a ...any) { log = append(log, fmt.Sprint(a...)) }

func show(n int, f func()) {
	log = nil
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				note("PANIC ", r)
			}
		}()
		f()
		note("returned")
	}()
	wg.Wait()
	fmt.Printf("%04d %s\n", n, strings.Join(log, " "))
}

func panicsAt(at int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer note("pa.defer")
		for i := range 3 {
			if i == at {
				panic(fmt.Sprint("iterator at ", i))
			}
			if !yield(i) {
				note("pa.stopped")
				return
			}
		}
		if at == 3 {
			panic("iterator at end")
		}
	}
}

func guarded[T any](seq iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		ok := false
		defer func() { note("guard ok=", ok) }()
		i := 0
		for v := range seq {
			block()
			if !yield(i, v) {
				note("guard stopped")
				return
			}
			i++
		}
		ok = true
	}
}

type tree struct {
	left, right *tree
	v           int
}

func (t *tree) walk(yield func(int) bool) bool {
	if t == nil {
		return true
	}
	defer note("leave", t.v)
	return t.left.walk(yield) && yield(t.v) && t.right.walk(yield)
}

func (t *tree) All() iter.Seq[int] {
	return func(yield func(int) bool) { t.walk(yield) }
}

func sumUntil[T comparable](seq iter.Seq[T], bad T) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("stopped: %v", r)
		}
	}()
	for v := range seq {
		block()
		if v == bad {
			panic(fmt.Sprint("bad ", v))
		}
		n++
	}
	return n, nil
}

func u0001() {
	for at := range 4 {
		func() {
			defer func() { note("at", at, "=", recover(), ";") }()
			for v := range panicsAt(at) {
				block()
				note("b", v)
			}
			note("after")
		}()
	}
}

func u0002() {
	func() {
		defer func() { note("got ", recover(), ";") }()
		for v := range panicsAt(2) {
			block()
			if v == 1 {
				panic("body first")
			}
		}
	}()
	for v := range panicsAt(1) {
		block()
		if v == 0 {
			break
		}
	}
	note("broke")
}

func u0003() {
	for i, v := range guarded(slices.Values([]string{"a", "b", "c"})) {
		block()
		note(i, v)
		if v == "b" {
			panic("through a generic adapter")
		}
	}
}

func u0004() {
	t := &tree{&tree{nil, nil, 1}, &tree{&tree{nil, nil, 3}, nil, 4}, 2}
	func() {
		defer func() { note("got ", recover(), ";") }()
		for v := range t.All() {
			block()
			note("v", v)
			if v == 3 {
				panic("in the tree")
			}
		}
	}()
	for v := range t.All() {
		block()
		if v == 2 {
			break
		}
	}
	note("broke")
}

func u0005() {
	note(sumUntil(slices.Values([]int{1, 2, 3}), 9))
	note(sumUntil(slices.Values([]int{1, 2, 3}), 2))
	note(sumUntil(maps.Keys(map[string]int{"only": 1}), "only"))
	note(sumUntil(strings.SplitSeq("a,b,c", ","), "c"))
	note(sumUntil(slices.Values(slices.Sorted(maps.Keys(map[int]bool{3: true, 1: true}))), 3))
}

func inner(a int) {
	for b := range panicsAt(9) {
		block()
		if a == 1 && b == 1 {
			panic(fmt.Sprint("inner ", a, b))
		}
	}
	note("inner done", a)
}

func u0006() {
	defer func() { note("u6 got ", recover()) }()
	for a := range panicsAt(9) {
		block()
		inner(a)
	}
}

func u0007() {
	ch := make(chan int, 1)
	ch <- 1
	defer func() { note("u7 got ", recover()) }()
	select {
	case v := <-ch:
		for w := range panicsAt(9) {
			ch <- w
			if <-ch == v {
				panic("in a select case")
			}
		}
	default:
		note("default")
	}
}

func u0008() {
	results := make(chan string, 3)
	for g := range 3 {
		go func() {
			defer func() { results <- fmt.Sprint(g, ":", recover()) }()
			for v := range slices.Values([]int{0, 1, 2}) {
				defer func() {}()
				if v == g {
					var m map[int]int
					m[v] = v
				}
			}
		}()
	}
	got := []string{<-results, <-results, <-results}
	slices.Sort(got)
	note(got)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
}
