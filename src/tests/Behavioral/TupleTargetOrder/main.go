// A func value that a call delivers as one func type and the statement stores as another, a defined type against its
// unnamed signature, takes a conversion of its own. Go evaluates the index, pointer and call operands of every target
// before it stores anything, so the element, the field or the map entry is the one named before the statement runs.
package main

import (
	"errors"
	"fmt"
)

type F func() int

type S struct {
	f    F
	n    int
	next *S
}

type E struct{ S }

var held = &S{next: &S{}}

type stringer struct{ n int }

func (s *stringer) String() string { return fmt.Sprint("str ", s.n) }

func fn(n int) (func() int, int)       { fmt.Print("fn "); return func() int { return n }, 1 }
func def(n int) (F, int)               { return func() int { return n }, 1 }
func fnS(n int, s *S) (func() int, *S) { return func() int { return n }, s }
func pair() (func() int, func() int)   { return func() int { return 21 }, func() int { return 22 } }
func mixed(n int) (func() int, *stringer, error) {
	return func() int { return n }, &stringer{n}, errors.New("mixed")
}
func replace(n int) (func() int, int) {
	held = &S{next: &S{}}
	return func() int { return n }, 1
}
func replaceBoth() (func() int, func() int) {
	held = &S{next: &S{}}
	return pair()
}
func named(n int) (*stringer, int) { fmt.Print("named "); return &stringer{n}, 1 }
func at(s string, i int) int       { fmt.Print(s, " "); return i }
func get(s *S) *S                  { fmt.Print("get "); return s }

func val(f func() int) int {
	if f == nil {
		return -1
	}
	return f()
}

func vals(fs []F) (r []int) {
	for _, f := range fs {
		r = append(r, val(f))
	}
	return
}

func main() {
	f := make([]F, 3)
	i := 0
	f[i], i = fn(4)
	fmt.Println(vals(f), i)

	u := make([]func() int, 2)
	i = 0
	u[i], i = def(5)
	fmt.Println(val(u[0]), val(u[1]), i)

	m := map[int]F{}
	i = 0
	m[i], i = fn(6)
	fmt.Println(val(m[0]), val(m[1]), len(m), i)

	s := &S{next: &S{}}
	p := s
	p.f, p = fnS(7, s.next)
	fmt.Println(val(s.f), val(s.next.f), p == s.next)

	s.next.next = &S{}
	s.next, s.next.f = func() (*S, func() int) { return &S{n: 1}, func() int { return 8 } }()
	fmt.Println(s.next.n, val(s.next.f), val(p.f))

	f[at("a", 2)], i = fn(9)
	fmt.Println(vals(f), i)
	get(s).f, i = fn(10)
	fmt.Println(val(s.f))
	m[at("b", 2)], m[at("c", 3)] = pair()
	fmt.Println(val(m[2]), val(m[3]))

	s.f, s.n = fn(11)
	fmt.Println(val(s.f), s.n)
	_, s.n = fn(12)
	old := held
	held.f, held.n = replace(12)
	fmt.Println(val(held.f), held.n, val(old.f), old.n)
	held.f, held.next.f = replaceBoth()
	fmt.Println(val(held.f), val(held.next.f), val(old.f))
	e := E{}
	e.f, e.n = fn(13)
	fmt.Println(val(e.f), e.n, s.n)

	var g F
	g, i = fn(14)
	fmt.Println(val(g), i)
	pf := &f[0]
	*pf, pf = func() (func() int, *F) { return func() int { return 15 }, &f[1] }()
	fmt.Println(vals(f), pf == &f[1])

	var str fmt.Stringer
	var err error
	i = 1
	f[i], str, err = mixed(16)
	fmt.Println(vals(f), str, err)
	strs := map[string]fmt.Stringer{}
	f[0], strs["x"], err = mixed(17)
	fmt.Println(vals(f), strs["x"], err)

	src := map[string]func() int{"k": func() int { return 18 }}
	oks := [2]bool{}
	i = 0
	f[i], oks[i] = src["k"]
	fmt.Println(vals(f), oks)
	c := make(chan func() int, 1)
	c <- func() int { return 19 }
	f[i+1], oks[i+1] = <-c
	fmt.Println(vals(f), oks)
	var x any = func() int { return 20 }
	f[2], oks[0] = x.(func() int)
	fmt.Println(vals(f), oks)
	f[2], oks[0] = src["none"]
	fmt.Println(vals(f), oks, f[2] == nil)

	i = 0
	for f[i], i = fn(23); i < 3; f[i], i = def3(i) {
		fmt.Println(vals(f), i)
	}
	fmt.Println(vals(f), i)

	func() {
		defer func() { fmt.Println(recover() != nil, i) }()
		var none *S
		none.f, i = fn(24)
	}()
	fmt.Println(store(func() ([]string, int) { return []string{"a"}, 1 }))
	fmt.Println(storeCore[names](func() ([]string, int) { return []string{"a", "b"}, 1 }))
	fmt.Println(storeMap(func() (ages, bool) { return ages{"a": 1}, true }))
	fmt.Println(storeField(func() (names, *box[string]) { return names{"c"}, &box[string]{} }))
	if f[i-3], oks[1] = src["k"]; oks[1] {
		fmt.Println("if", vals(f))
	} else if f[1], i = fn(25); i == 1 {
		fmt.Println("else")
	}
	switch f[1], i = fn(26); i {
	case 1:
		fmt.Println("switch", vals(f), i)
	}
	strs[fmt.Sprint(at("d", 1))], i = named(27)
	fmt.Println(strs["1"], i)
	func() {
		f[0], f[1] = pair()
		defer func() { f[0], f[1] = f[1], f[0]; fmt.Println(vals(f)) }()
	}()
	targetCalls()
}

func def3(i int) (func() int, int) { return func() int { return 30 + i }, i + 1 }

type names []string
type ages map[string]int
type box[E any] struct {
	v []E
	n int
}

// A type parameter and its core type convert in the same place, in both directions.
func store[S ~[]E, E any](mk func() (S, int)) (int, int, int) {
	t := make([][]E, 2)
	i := 0
	t[i], i = mk()
	return len(t[0]), len(t[1]), i
}

func storeCore[S ~[]E, E any](mk func() ([]E, int)) (S, S, int) {
	t := make([]S, 2)
	i := 0
	t[i], i = mk()
	return t[0], t[1], i
}

func storeMap[M ~map[K]V, K comparable, V any](mk func() (M, bool)) (int, bool, bool) {
	t := map[bool]map[K]V{}
	b := false
	t[b], b = mk()
	return len(t[false]), t[true] == nil, b
}

func storeField[S ~[]E, E any](mk func() (S, *box[E])) (int, int) {
	old := &box[E]{}
	p := old
	p.v, p = mk()
	return len(old.v), len(p.v)
}
