// The other kinds of type a generic function can declare, and what is done with them inside the function.
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type shape interface{ Area() float64 }
type sq struct{ s float64 }

func (q sq) Area() float64 { return q.s * q.s }

func kinds[T comparable](v T) []string {
	type list []T
	type set map[T]bool
	type arr [2]T
	type fn func(T) T
	type ch chan T
	type getter interface{ Get() T }
	type node struct {
		v    T
		next *node
	}
	type pair struct {
		k string
		v T
	}
	type wrap struct {
		sync.Mutex
		shape
		err error
		v   T
	}
	l := list{v}
	l = append(l, v, v)
	s := set{v: true}
	a := arr{v, v}
	var f fn = func(x T) T { return x }
	c := make(ch, 1)
	c <- f(v)
	n := &node{v: v}
	n.next = &node{v: v, next: n}
	w := &wrap{shape: sq{2}, err: errors.New("e"), v: v}
	w.Lock()
	area := w.Area()
	w.Unlock()
	var g getter
	byPair := map[pair]int{{"a", v}: 1}
	byPair[pair{"a", v}]++
	byArr := map[arr]int{a: 1}
	byArr[arr{v, v}]++
	out := []string{
		fmt.Sprintf("%T %T %T %T %T", l, s, a, f, c),
		fmt.Sprintf("%T %T %T %T", n, pair{}, w, g),
		fmt.Sprintf("%v %v %v %v %v", l, s, a, len(l), cap(a)),
		fmt.Sprint(<-c, n.next.next == n, area, w.err, a == arr{v, v}, byPair, len(byArr), byArr[a]),
		fmt.Sprintf("%v %+v", pair{"k", v}, pair{"k", v}),
	}
	return out
}

func conv[T any](n int) string {
	type num int
	type text string
	type nums []num
	x := num(n) + 1
	x++
	x <<= 2
	xs := nums{3, 1, 2}
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	t := text(strings.Repeat("ab", int(x%3)+1))
	var zero num
	var zt text
	total := num(0)
	for _, e := range xs {
		total += e
	}
	consts := []num{1 << 3, 'a', 07}
	return fmt.Sprint(x, int(x), float64(x)/3, xs, t, len(t), t+"!", t[1:], zero, zt == "", total, consts, x > 5, []byte(t)[0])
}

func viaChan[T any](vs ...T) (out []string) {
	type item struct {
		i int
		v T
	}
	c := make(chan item)
	var wg sync.WaitGroup
	for i, v := range vs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c <- item{i, v}
		}()
	}
	go func() { wg.Wait(); close(c) }()
	got := make([]item, len(vs))
	for it := range c {
		got[it.i] = it
	}
	for _, it := range got {
		out = append(out, fmt.Sprintf("%T%v", it, it))
	}
	return
}

func alias[T any](v T) string {
	type same = T
	type many = []T
	type table = map[string]T
	var s same = v
	m := many{v, s}
	t := table{"k": v}
	return fmt.Sprintf("%T %T %T %v %v", s, m, t, m, t)
}

func errs[T any](v T) error {
	type myErr struct {
		error
		v T
	}
	return myErr{errors.New("inner"), v}
}

func twoParams[K comparable, V any](k K, v V) string {
	type onlyK struct{ k K }
	type onlyV struct{ v V }
	type both struct {
		k K
		v V
	}
	type neither struct{ n int }
	return fmt.Sprintf("%T %T %T %T", onlyK{k}, onlyV{v}, both{k, v}, neither{1})
}

func main() {
	for i, s := range kinds(1) {
		fmt.Println("01", i, s)
	}
	for i, s := range kinds("x") {
		fmt.Println("02", i, s)
	}
	fmt.Println("03", conv[int](3), conv[string](4))
	fmt.Println("04", viaChan(1, 2, 3), viaChan("a"))
	fmt.Println("05", alias(1), alias("s"), alias([]int{1}))
	e1, e2 := errs(1), errs("s")
	fmt.Printf("06 %T %T %v %v %v\n", e1, e2, e1, e1 == errs(1), errors.Unwrap(e1) == nil)
	fmt.Println("07", twoParams(1, "v"), twoParams("k", 2.5))
}
