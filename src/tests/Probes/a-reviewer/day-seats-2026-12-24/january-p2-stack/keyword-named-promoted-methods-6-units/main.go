// Methods named as C# keywords are, promoted from an embedded interface.
package main

import (
	"fmt"

	"pe3/lib"
)

type K interface {
	lock() string
	object() int
	event()
	params(vs ...int) int
	sealed() bool
	base() string
	this() string
	class(n int) string
	is(v any) bool
	string() string
	new() K
	in(out int) (ref int)
}

type impl struct{ n int }

func (i *impl) lock() string         { return fmt.Sprint("lock", i.n) }
func (i *impl) object() int          { return i.n }
func (i *impl) event()               { i.n++ }
func (i *impl) params(vs ...int) int { return len(vs) + i.n }
func (i *impl) sealed() bool         { return i.n > 1 }
func (i *impl) base() string         { return "base" }
func (i *impl) this() string         { return "this" }
func (i *impl) class(n int) string   { return fmt.Sprint("class", n) }
func (i *impl) is(v any) bool        { return v == any(i.n) }
func (i *impl) string() string       { return "string" }
func (i *impl) new() K               { return &impl{i.n + 100} }
func (i *impl) in(out int) (ref int) { return out * 2 }

type S struct{ K }

type Rest struct{ tag string }

func (r Rest) More() string     { return "rest " + r.tag }
func (r *Rest) checked() string { return "checked " + r.tag }

type S2 struct {
	K
	Rest
}

type Wide interface {
	K
	More() string
}

type Narrow interface {
	lock() string
	sealed() bool
	checked() string
}

type Deep struct{ S2 }

type G[T any] struct {
	K
	v T
}

type F struct {
	lib.Marked
	Rest
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func all(k K) string {
	k.event()
	return fmt.Sprint(k.lock(), k.object(), k.params(1, 2), k.sealed(), k.base(), k.this(), k.class(3), k.is(k.object()), k.string(), k.new().object(), k.in(4))
}

func u0001() string {
	s := S{&impl{1}}
	var byValue K = s
	var byPointer K = &s
	return all(byValue) + " | " + all(byPointer) + " | " + fmt.Sprint(s.lock(), s.object(), s.sealed(), s.params(), s.new().lock())
}

func u0002() string {
	s := S2{&impl{5}, Rest{"r"}}
	var w Wide = s
	var pw Wide = &s
	var n Narrow = &s
	_, valueNarrow := any(s).(Narrow)
	return all(w) + " | " + w.More() + " | " + all(pw) + " | " + n.lock() + fmt.Sprint(n.sealed()) + n.checked() + fmt.Sprint(valueNarrow)
}

func u0003() string {
	d := Deep{S2{&impl{9}, Rest{"deep"}}}
	var k K = d
	var w Wide = &d
	g := G[string]{&impl{20}, "v"}
	var gk K = g
	var pgk K = &g
	return fmt.Sprint(k.lock(), w.More(), w.sealed(), " ", gk.object(), pgk.class(1), g.this(), g.v)
}

func u0004() string {
	r := ""
	for _, v := range []any{S{&impl{1}}, &S{&impl{2}}, S2{&impl{3}, Rest{}}, &S2{&impl{4}, Rest{}}, Deep{}, &impl{5}, impl{6}, Rest{}, G[int]{}, 5} {
		_, k := v.(K)
		_, w := v.(Wide)
		_, n := v.(Narrow)
		kind := "-"
		switch x := v.(type) {
		case Wide:
			kind = "wide"
		case K:
			kind = "k"
			if x != nil {
				kind += fmt.Sprint(x == v)
			}
		}
		r += fmt.Sprint(k, w, n, kind, ";")
	}
	return r
}

func u0005() string {
	f := F{lib.Mark{S: "f"}, Rest{"fr"}}
	var m lib.Marked = f
	var pm lib.Marked = &f
	type both interface {
		lib.Marked
		More() string
	}
	var b both = f
	var pb both = &f
	return fmt.Sprint(lib.Lock(m), " ", lib.Lock(pm), " ", m.Text(), " ", lib.Lock(b), b.More(), " ", lib.Lock(pb), " ", lib.Is(f), lib.Is(&f), lib.Is(Rest{}), " ", f.Text())
}

func u0006() string {
	s := S{&impl{1}}
	lock := s.lock
	object := S.object
	params := (*S).params
	event := s.K.event
	event()
	return fmt.Sprint(lock(), object(s), params(&s, 1, 2, 3))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
}
