// The row for the func type half of issue 146: an unnamed struct in a func type inside a defined slice, array, map, channel or
// pointer, in one package and across two, and the address of a func variable whose signature writes one.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"go2cs/FuncTypeInDefinedType/lib"
)

type Fns []func(struct{ F int }) int
type M map[string]func(struct{ G int }) int
type Ret []func() struct{ H int }
type Ch chan func(*struct{ I int })
type Arr [2]func(struct{ J int }) int
type P *func(struct{ K int }) int
type FN map[string]func(int) struct{ Y int }
type One func(struct{ F int }) int
type Nested []map[string]func(struct{ F int }) struct{ Z string }
type Iface []func(interface{ Name() string }) string
type Var map[string]func(...struct{ V int }) int
type Deep []func(func(struct{ D int }) int) int

type named struct{ n string }

func (n named) Name() string { return n.n }

type holder struct {
	fs  []func(struct{ F int }) int
	cb  map[string]func(int) (struct{ Y int }, error)
	one func(struct{ F int }) int
}

func apply(fs Fns, v struct{ F int }) (r int) {
	for _, f := range fs {
		r += f(v)
	}
	return
}

func shapes() {
	fs := Fns{func(s struct{ F int }) int { return s.F + 1 }, func(s struct{ F int }) int { return s.F * 2 }}
	fmt.Println(apply(fs, struct{ F int }{5}))
	fs = append(fs, One(func(s struct{ F int }) int { return -s.F }))
	fmt.Println(len(fs), fs[2](struct{ F int }{3}))
	m := M{"a": func(s struct{ G int }) int { return s.G }}
	fmt.Println(m["a"](struct{ G int }{7}))
	r := Ret{func() struct{ H int } { return struct{ H int }{8} }}
	fmt.Println(r[0](), r[0]().H)
	ch := make(Ch, 1)
	ch <- func(p *struct{ I int }) { p.I++ }
	x := struct{ I int }{1}
	(<-ch)(&x)
	fmt.Println(x)
	a := Arr{func(s struct{ J int }) int { return s.J }, nil}
	fmt.Println(a[0](struct{ J int }{9}), a[1] == nil)
	f := func(s struct{ K int }) int { return s.K * 3 }
	var p P = &f
	fmt.Println((*p)(struct{ K int }{4}))
	fn := FN{"y": func(i int) struct{ Y int } { return struct{ Y int }{i} }}
	fmt.Println(fn["y"](6).Y)
	n := Nested{{"k": func(s struct{ F int }) struct{ Z string } { return struct{ Z string }{fmt.Sprint(s.F)} }}}
	fmt.Println(n[0]["k"](struct{ F int }{2}).Z)
	i := Iface{func(v interface{ Name() string }) string { return v.Name() }}
	fmt.Println(i[0](named{"nm"}))
	v := Var{"v": func(s ...struct{ V int }) int { return len(s) + s[0].V }}
	fmt.Println(v["v"](struct{ V int }{1}, struct{ V int }{2}))
	d := Deep{func(g func(struct{ D int }) int) int { return g(struct{ D int }{11}) }}
	fmt.Println(d[0](func(s struct{ D int }) int { return s.D }))
	h := holder{fs: fs, cb: map[string]func(int) (struct{ Y int }, error){"c": func(i int) (struct{ Y int }, error) { return struct{ Y int }{i}, nil }}, one: fs[0]}
	y, err := h.cb["c"](12)
	fmt.Println(h.fs[1](struct{ F int }{4}), y, err, h.one(struct{ F int }{1}))
	fmt.Printf("%T %T %T\n", fs, m, fn)
	var e any = fs[0]
	_, ok := e.(func(struct{ F int }) int)
	fmt.Println(ok)
}

type stringers []func(interface{ String() string }) string
type both []func(struct{ A int }, struct{ B string }) (struct{ C bool }, struct{ A int })
type same []func(struct{ A int }) int
type tagged []func(struct {
	A int `json:"a"`
}) string
type nestedFields []func(struct{ In struct{ Z int } }) int
type (
	g1 []func(struct{ E int }) int
	g2 map[int]func(struct{ E int }) int
)
type outer struct{ fs same }
type name string

func (n name) String() string { return string(n) }

func local() {
	type fns []func(struct{ L int }) int
	type m map[string]func() struct{ R int }
	f := fns{func(s struct{ L int }) int { return s.L }}
	g := m{"a": func() struct{ R int } { return struct{ R int }{3} }}
	fmt.Println(f[0](struct{ L int }{4}), g["a"]().R)
	fmt.Printf("%T %T\n", f, g)
}

func generic[T any](v T) T {
	type fns []func(struct{ I int }, T) T
	f := fns{func(s struct{ I int }, t T) T { return t }}
	return f[0](struct{ I int }{1}, v)
}

func main() {
	shapes()
	h := lib.Hooks{func(s struct{ ID int }) string { return fmt.Sprint("a", s.ID) }}
	h = append(h, func(s struct{ ID int }) string { return fmt.Sprint("b", s.ID) })
	fmt.Println(h.Run(7), lib.Hidden(1))
	t := lib.Table{"k": func(s string) (struct{ Name string }, error) { return struct{ Name string }{s + "!"}, nil },
		"e": func(s string) (r struct{ Name string }, err error) { return r, errors.New("bad") }}
	fmt.Println(lib.Lookup(t, "k"), lib.Lookup(t, "e"))
	var mv lib.Movers
	mv[1] = func(p *lib.Point, d struct{ DX int }) struct{ P lib.Point } {
		p.X += d.DX
		return struct{ P lib.Point }{*p}
	}
	pt := lib.Point{X: 1}
	fmt.Println(mv[1](&pt, struct{ DX int }{4}).P, pt, mv[0] == nil)
	d := make(lib.Done, 1)
	d <- func() struct{ OK bool } { return struct{ OK bool }{true} }
	fmt.Println((<-d)().OK)
	q := func(s struct{ Q int }) int { return s.Q * 2 }
	var ptr lib.Ptr = &q
	fmt.Println((*ptr)(struct{ Q int }{6}))
	fmt.Println(stringers{func(s interface{ String() string }) string { return s.String() }}[0](name("nm")))
	b := both{func(a struct{ A int }, b struct{ B string }) (struct{ C bool }, struct{ A int }) {
		return struct{ C bool }{len(b.B) > 1}, a
	}}
	c, a := b[0](struct{ A int }{5}, struct{ B string }{"xy"})
	fmt.Println(c, a)
	sm := same{func(s struct{ A int }) int { return s.A }}
	fmt.Println(sm[0](a), outer{sm}.fs[0](a))
	fmt.Println(tagged{func(s struct {
		A int `json:"a"`
	}) string {
		return reflect.TypeOf(s).Field(0).Tag.Get("json")
	}}[0](struct {
		A int `json:"a"`
	}{1}))
	fmt.Println(nestedFields{func(s struct{ In struct{ Z int } }) int { return s.In.Z }}[0](struct{ In struct{ Z int } }{struct{ Z int }{8}}))
	x := g1{func(s struct{ E int }) int { return s.E }}
	y := g2{1: x[0]}
	fmt.Println(y[1](struct{ E int }{2}))
	local()
	fmt.Println(generic("t"), generic(2))
	f := sm[0]
	pf := &f
	fmt.Println((*pf)(a))
	var vf = func(s struct{ W int }) int { return s.W }
	pv := &vf
	fmt.Println((*pv)(struct{ W int }{9}))
	fmt.Println(reflect.TypeOf(h), reflect.TypeOf(h).Elem(), reflect.TypeOf(sm).Elem() == reflect.TypeOf(sm[0]), reflect.TypeOf(t).Elem())
	conv := lib.Hooks([]func(struct{ ID int }) string(h))
	fmt.Println(len(conv))
	gn := lib.Gen[int]{func(i int, s struct{ N int }) int { return i + s.N }}
	fmt.Println(gn[0](1, struct{ N int }{2}))
}
