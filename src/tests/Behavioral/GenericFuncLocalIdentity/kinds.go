package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type base struct{ n int }

func (b base) Get() int   { return b.n }
func (b *base) Set(n int) { b.n = n }

type getter interface{ Get() int }
type setter interface {
	getter
	Set(int)
}

type over[T any] struct{ v T }

// kinds declares a type of each kind that names no type parameter.
func kinds[T any](v T) []any {
	type (
		sl  []int
		mp  map[string]int
		ar  [3]int
		ch  chan int
		fn  func(int) int
		st  string
		fl  float64
		bo  bool
		dt  time.Duration
		tm  strings.Builder
		ov  over[int]
		ot  over[T]
		pi  *int
		nst struct {
			s sl
			m mp
			p *nst2[int]
		}
		inner struct{ st }
		chain st
	)
	const c st = "const"
	const k fl = 2.5
	var a ar
	a[1] = 4
	s := sl{1, 2}
	s = append(s, 3)
	m := mp{"a": 1}
	m["b"]++
	c1 := make(ch, 1)
	c1 <- 5
	f := fn(func(i int) int { return i * 2 })
	var b strings.Builder
	b.WriteString("x")
	x := 7
	p := pi(&x)
	*p++
	n := nst{s: s, m: m}
	for i, e := range s {
		n.s[i] = e * 2
	}
	return []any{a, len(s), s[0], m["b"], <-c1, f(4), c, k, bo(true), dt(time.Second), ov{1}, ot{v}, *p, len(n.s), n.p == nil,
		inner{"q"}, inner{"q"} == inner{"q"}, chain("z"), a == ar{0, 4, 0}, st("a") + c, strings.ToUpper(string(c)), new(tm) != nil}
}

type nst2[T any] struct{ v T }

func impl[T any](n int) getter {
	type w struct{ base }
	return w{base{n}}
}

func implP[T any](n int) setter {
	type w struct {
		base
		extra []string
	}
	r := &w{base: base{n}}
	r.Set(r.Get() + 1)
	return r
}

func typeOf[T any](v any) string {
	type a int
	type b struct{ n int }
	switch x := v.(type) {
	case a:
		return fmt.Sprint("a", int(x))
	case b:
		return fmt.Sprint("b", x.n)
	case *b:
		return fmt.Sprint("*b", x.n)
	case []b:
		return fmt.Sprint("[]b", len(x))
	case nil:
		return typeOf[T](a(3)) + typeOf[T](b{4}) + typeOf[T](&b{5}) + typeOf[T]([]b{{1}, {2}})
	}
	return "other"
}

type list[K comparable, V any] struct {
	k []K
	v []V
}

func (l *list[K, V]) each(f func(K, V)) int {
	type state int
	const (
		idle state = iota
		busy
		done
	)
	type step struct {
		at  int
		st  state
		all map[state]int
	}
	s := step{all: map[state]int{}}
	defer func() { s.st = done }()
	for i := range l.k {
		s.at, s.st = i, busy
		s.all[s.st]++
		f(l.k[i], l.v[i])
	}
	var arr [3]state
	arr[done] = s.st
	return s.all[busy]*10 + int(arr[2])
}

func number[T ~int | ~string](v T) (int, error) {
	type failure struct{ msg string }
	type count uint8
	var n count
	for range 300 {
		n++
	}
	fail := func(m string) error { f := failure{m}; return errors.New(f.msg) }
	if n != 44 {
		return 0, fail("bad")
	}
	ptr := &n
	*ptr += 2
	return int(*ptr), fail("ok")
}

func erased[P *T, T any](p P) any {
	type mark struct{ n int }
	return mark{1}
}

func rec[T any](n int) int {
	type node struct {
		next *node
		v    int
	}
	var head *node
	for i := 0; i < n; i++ {
		head = &node{head, i}
	}
	t := 0
	for ; head != nil; head = head.next {
		t += head.v
	}
	type tree []tree
	return t + len(tree{nil, {nil}})
}

func kindsMain() {
	for _, v := range kinds("t") {
		fmt.Printf("%v %T;", v, v)
	}
	fmt.Println()
	fmt.Println(kinds(1)[10] == kinds(1)[10], kinds(1)[10] == kinds("a")[10], kinds(1)[6] == kinds("a")[6], kinds(1)[6] == kinds(2)[6])
	fmt.Println(impl[int](3).Get(), impl[int](3) == impl[int](3), impl[int](3) == impl[string](3), implP[int](3).Get())
	fmt.Println(typeOf[int](nil), typeOf[string](nil), typeOf[int](3))
	l := &list[string, int]{[]string{"a", "b"}, []int{1, 2}}
	fmt.Println(l.each(func(k string, v int) { fmt.Print(k, v, " ") }))
	fmt.Println(number(1))
	fmt.Println(number("x"))
	var i int
	var s string
	fmt.Println(erased(&i) == erased(&i), erased(&i) == erased(&s), rec[int](4), rec[string](5))
}
