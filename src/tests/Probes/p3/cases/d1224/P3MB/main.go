package main

import (
	"fmt"
	"sync"
)

type name string
type flag bool
type T struct{ id int }
type E struct{ T }
type I interface {
	M17(s string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int)
}

const tag = "ᴛ2 ᴛ3"
const on = true

func (t T) M17(s string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	fmt.Println("M17", t.id, s, a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16)
}

func (t *T) P17(n name, f flag, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) {
	fmt.Println("P17", t.id, n, f, a1+a15)
}

func s17(s string, t string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) {
	fmt.Println("s17", s, t, a1+a15)
}

func rec17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
	fmt.Println("rec17", recover(), a17)
}

func try(n int, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", r)
		}
	}()
	f()
	fmt.Println(n, "done")
}

func main() {
	try(1, func() {
		defer s17("ᴛ2", tag, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
		defer s17("a ᴛ1.Item3 ᴛ16", "ᴛ17", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
	})
	try(2, func() {
		var i I
		fmt.Println("before the defer")
		defer i.M17("nil", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		fmt.Println("after the defer")
	})
	try(3, func() {
		defer rec17(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
		panic("three")
	})
	try(4, func() {
		var f func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int)
		defer fmt.Println("runs first")
		defer f(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
		fmt.Println("body of 4")
	})
	try(5, func() {
		t := T{5}
		m := t.M17
		defer m("value", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer T.M17(t, "expr", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer (*T).P17(&t, "n", on, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
		e := E{T{50}}
		defer e.M17("promoted", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer e.P17("lit"+"eral", 1 < 2, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
		t.id, e.id = 6, 60
		m = T{7}.M17
	})
	try(6, func() {
		for k := 0; k < 3; k++ {
			t := &T{k}
			defer t.P17(name(fmt.Sprint("loop", k)), k == 1, k, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, k)
			t = &T{100}
		}
	})
	try(7, func() {
		var wg sync.WaitGroup
		var mu sync.Mutex
		got := []string{}
		ts := []T{{1}, {2}, {3}}
		for k, t := range ts {
			wg.Add(1)
			go func(w *sync.WaitGroup, s string, t T, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) {
				defer w.Done()
				mu.Lock()
				got = append(got, fmt.Sprint(s, t.id, a1, a15))
				mu.Unlock()
			}(&wg, "g", t, k, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, k*10)
			ts[k].id = 99
		}
		wg.Wait()
		n := 0
		for _, g := range got {
			n += len(g)
		}
		fmt.Println(len(got), n, ts)
	})
	try(8, func() {
		done := make(chan string)
		go func(c chan string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
			c <- fmt.Sprint("sent ", a16)
		}(done, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		v := <-done
		var w sync.WaitGroup
		w.Add(1)
		go func(s string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
			defer w.Done()
		}(v, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		w.Wait()
		fmt.Println(v)
	})
}
