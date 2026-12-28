// Package deeper: two hidden pointers, arrays, interfaces, generics and nil.
package deeper

import (
	"fmt"

	"BoundPastHiddenEmbed/deeper/lib"
)

type h struct{ lib.Two }
type hp struct{ *lib.Mixed }
type hn struct{ lib.Named }
type hb struct{ *lib.Box[int] }
type hg[T any] struct{ *lib.Box[T] }

var pkg = lib.NewTwo(70)
var pkgRead = pkg.Read
var pkgInc = pkg.Inc

func two() {
	t := h{lib.NewTwo(1)}
	read, inc := t.Read, t.Inc
	t.Inc(4)
	fmt.Println(read(), t.Read())
	t.SwapLow(20)
	fmt.Println(inc(1), t.Read())
	t.SwapHigh(30)
	fmt.Println(inc(1), t.Read(), read())
	d := lib.NewTwo(5)
	p := &d
	r2 := p.Read
	defer p.Inc(1)
	defer func(s func() string) { fmt.Println("deferred", s(), p.Read()) }(p.Read)
	p.Inc(3)
	p.SwapHigh(9)
	fmt.Println(r2(), p.Read())
}

func mixed() {
	m := hp{func() *lib.Mixed { m := lib.NewMixed(2); return &m }()}
	r, i := m.Read, m.Inc
	i(5)
	fmt.Println(r(), m.Read())
	m.Swap(40)
	fmt.Println(i(1), r(), m.Read())
	for k := range 2 {
		defer m.Inc(k)
		defer func() { fmt.Println(m.Read()) }()
	}
	var ok = m.N > 0 && m.Read() != "" && call(m.Read) != ""
	fmt.Println(ok)
	c := make(chan int)
	go func(f func(int) int) { c <- f(1) }(m.Inc)
	fmt.Println(<-c)
}

func call(f func() string) string { return f() }

func named() {
	n := hn{lib.NewNamed("a")}
	f, g := n.Name, n.Hid
	d := n.Named.Name
	defer fmt.Println(n.Name("x"))
	defer show(n.Name)
	n.Set("b")
	fmt.Println(f("1"), g(), d("2"), n.Name("3"), n.Hid())
	e := lib.Named.Name
	fmt.Println(e(n.Named, "e"))
}

func show(f func(string) string) { fmt.Println("show", f("y")) }

func gen[T any](a, b T) {
	x := hg[T]{lib.NewBox(a)}
	get, put := x.Get, x.Put
	x.Put(b)
	fmt.Println(get(), x.Get())
	x.Swap(a)
	put(a)
	fmt.Println(get(), x.Get())
}

func box() {
	x := hb{lib.NewBox(1)}
	get, put := x.Get, x.Put
	x.Put(2)
	fmt.Println(get(), x.Get())
	x.Swap(3)
	put(4)
	fmt.Println(get(), x.Get())
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
	fmt.Println(name, "bound")
}

func nils() {
	try("zero two", func() { var t lib.Two; f := t.Read; _ = f })
	try("zero two inc", func() { var t lib.Two; f := t.Inc; _ = f })
	try("nil mixed", func() { var m hp; f := m.Read; _ = f })
	try("zero mixed inc", func() { var m lib.Mixed; f := m.Inc; fmt.Println("ok"); f(1) })
	try("zero named", func() { var n lib.Named; f := n.Name; _ = f })
	try("zero box", func() { b := &lib.Box[int]{}; f := b.Put; fmt.Println("ok"); f(1) })
	try("defer nil", func() { b := &lib.Box[int]{}; defer b.Put(1); fmt.Println("before") })
}

// Run runs it.
func Run() {
	two()
	mixed()
	named()
	gen("p", "q")
	box()
	nils()
	pkg.Inc(1)
	pkgInc(2)
	fmt.Println(pkgRead(), pkg.Read())
}
