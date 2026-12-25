package main

import (
	"fmt"
	"sync"
)

type F[E any] func(E)
type G func(int)
type SF struct{ f func() }
type SG struct{ f F[int] }
type SS struct {
	a int
	s []int
}
type SM[T any] struct{ m map[string]T }
type SL[T any] []T
type ML[T any] map[string]T
type L []int
type M map[string]int
type SI struct{ v any }
type AI [2]any
type AF [2]func()
type Emb struct{ SF }
type P[T any] struct{ p *T }
type Ch[T any] chan T
type E struct{}
type Err struct{ xs []int }

func (Err) Error() string { return "err" }

type FS func() string

func (f FS) String() string { return "fs" }

func try(name string, f func()) {
	defer func() {
		r := recover()
		if e, ok := r.(error); ok {
			fmt.Printf("  %s: %s\n", name, e)
		} else {
			fmt.Printf("  %s: %v\n", name, r)
		}
	}()
	f()
}

func main() {
	fi := func(int) {}
	keys := []struct {
		n string
		k any
	}{
		{"F[int]", F[int](fi)}, {"G", G(fi)}, {"func", fi}, {"SF", SF{}}, {"SG", SG{}}, {"SS", SS{}}, {"SM", SM[int]{}},
		{"SL", SL[int]{1}}, {"ML", ML[int]{}}, {"L", L{1}}, {"M", M{}}, {"[]int", []int{1}}, {"map", map[int]int{}},
		{"SI ok", SI{1}}, {"SI slice", SI{[]int{1}}}, {"SI F", SI{F[int](fi)}}, {"SI nil", SI{}}, {"AI", AI{1, []int{}}}, {"AI ok", AI{1, "a"}},
		{"AF", AF{}}, {"Emb", Emb{}}, {"P", P[int]{}}, {"Ch", Ch[int](nil)}, {"*F", new(F[int])}, {"[1]F", [1]F[int]{}}, {"[0]F", [0]F[int]{}},
		{"anon", struct{ f F[int] }{}}, {"nil F", F[int](nil)}, {"nil G", G(nil)}, {"nil SL", SL[int](nil)}, {"nil ML", ML[int](nil)}, {"Err", Err{}},
		{"&slice", &[]int{1}}, {"E", E{}}, {"nil", nil}, {"float", 1.5}, {"SL[F]", SL[F[int]]{}}, {"iface arr", [2]any{F[string](nil), 1}},
	}
	for _, x := range keys {
		fmt.Println(x.n)
		m := map[any]int{"a": 1}
		try("incr", func() { m[x.k]++ })
		try("store", func() { m[x.k] = 5 })
		try("lookup", func() { v, ok := m[x.k]; fmt.Println("  got", v, ok) })
		try("delete", func() { delete(m, x.k) })
		fmt.Println("  len", len(m))
		e := map[any]int{}
		try("empty incr", func() { e[x.k]++ })
		try("empty lookup", func() { fmt.Println("  got", e[x.k]) })
		try("empty delete", func() { delete(e, x.k) })
		fmt.Println("  len", len(e))
		var nm map[any]int
		try("nil lookup", func() { fmt.Println("  got", nm[x.k]) })
		try("nil delete", func() { delete(nm, x.k) })
		try("nil store", func() { nm[x.k] = 1 })
		try("literal", func() { fmt.Println("  size", len(map[any]string{x.k: "v"})) })
		var sm sync.Map
		try("sync.Map store", func() { sm.Store(x.k, 1) })
		try("sync.Map load", func() { _, ok := sm.Load(x.k); fmt.Println("  ok", ok) })
		try("compare", func() { y := x.k; fmt.Println("  eq", x.k == y) })
		try("switch", func() {
			switch x.k {
			case 1, "a":
				fmt.Println("  no")
			case x.k:
				fmt.Println("  same")
			}
		})
		am := map[[1]any]int{}
		try("array key", func() { am[[1]any{x.k}] = 1 })
		st := map[SI]int{}
		try("struct key", func() { st[SI{x.k}]++ })
		fmt.Println("  len", len(am), len(st))
	}
	var p *Err
	try("nil value method", func() { _ = any(p).(error).Error() })
	em := map[error]int{}
	try("error key", func() { em[Err{}]++ })
	fmt.Println(len(em))
	sk := map[fmt.Stringer]int{}
	try("stringer nil func", func() { sk[FS(nil)] = 1 })
	try("stringer nil func lookup", func() { fmt.Println("  got", sk[FS(nil)]) })
	try("stringer func", func() { sk[FS(func() string { return "" })] = 1 })
	try("stringer in any", func() { map[any]int{}[fmt.Stringer(FS(nil))] = 1 })
	try("stringer in any lookup", func() { fmt.Println("  got", map[any]int{}[fmt.Stringer(FS(nil))]) })
	fmt.Println(len(sk))
	pf := new(F[int])
	pm := map[any]int{pf: 1}
	pm[pf]++
	fmt.Println(pm[pf], len(pm))
}
