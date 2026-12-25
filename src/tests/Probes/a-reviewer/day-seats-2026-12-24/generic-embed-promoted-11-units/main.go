// An interface over a method that a generic embedded type promotes.
package main

import (
	"fmt"
	"sync"

	"ge1/lib"
)

type a[V any] struct{ v V }

func (x a[V]) val() V         { return x.v }
func (x *a[V]) set(v V)       { x.v = v }
func (x a[V]) String() string { return fmt.Sprint("a(", x.v, ")") }

type z[T any] struct{ t T }

func (x z[T]) name() T     { return x.t }
func (x *z[T]) rename(t T) { x.t = t }

type b[K comparable, V any] struct {
	k K
	a[V]
}

type two[V, T any] struct {
	a[V]
	z[T]
	n int
}

type own[V any] struct{ a[V] }

func (o own[V]) val() V { return o.a.v }

type viaPtr[V any] struct {
	*a[V]
	n int
}

type deep[V any] struct{ b[string, V] }

type plainInner struct{ n int }

func (p plainInner) val() int   { return p.n }
func (p *plainInner) set(n int) { p.n = n }

type plain struct{ plainInner }

type closedEmbed struct {
	a[int]
	tag string
}

type far[V any] struct {
	lib.Cell[V]
	note string
}

type valuer interface{ val() int }
type setter interface {
	set(int)
	val() int
}
type textual interface{ val() string }
type valOf[T any] interface{ val() T }
type named interface {
	val() int
	name() string
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	x := b[string, int]{k: "k", a: a[int]{v: 1}}
	var i valuer = x
	x.v = 100
	p := &b[string, int]{k: "p", a: a[int]{v: 2}}
	var s setter = p
	p.v = 9
	r := fmt.Sprint(i.val(), s.val())
	s.set(3)
	var pv valuer = p
	p.set(4)
	return r + fmt.Sprint(p.v, s.val(), pv.val(), x.val())
}

func u0002() string {
	t := two[int, string]{a: a[int]{1}, z: z[string]{"n"}, n: 5}
	var nm named = t
	pt := &two[int, string]{a: a[int]{2}, z: z[string]{"m"}}
	var np named = pt
	pt.rename("renamed")
	pt.set(20)
	t.rename("changed")
	swapped := two[string, int]{a: a[string]{"s"}, z: z[int]{7}}
	var tx textual = swapped
	return fmt.Sprint(nm.val(), nm.name(), np.val(), np.name(), tx.val(), swapped.name(), t.n)
}

func u0003() string {
	o := own[int]{a[int]{5}}
	var i valuer = o
	var j valuer = &o
	o.a.v = 6
	return fmt.Sprint(i.val(), j.val())
}

func u0004() string {
	shared := &a[int]{v: 1}
	v := viaPtr[int]{a: shared, n: 1}
	var s setter = v
	c := v
	var sc setter = c
	s.set(7)
	r := fmt.Sprint(shared.v, v.val(), c.val(), sc.val())
	sc.set(8)
	pv := &v
	var sp setter = pv
	sp.set(9)
	return r + fmt.Sprint(shared.v, s.val(), sc.val(), sp.val())
}

func u0005() string {
	d := deep[int]{b[string, int]{"k", a[int]{3}}}
	var i valuer = d
	pd := &deep[int]{b[string, int]{"k", a[int]{4}}}
	var s setter = pd
	s.set(40)
	var g valOf[int] = d
	var gs valOf[string] = b[int, string]{1, a[string]{"str"}}
	return fmt.Sprint(i.val(), s.val(), pd.v, g.val(), gs.val())
}

func u0006() string {
	p := plain{plainInner{1}}
	var i valuer = p
	pp := &plain{plainInner{2}}
	var s setter = pp
	s.set(22)
	ce := closedEmbed{a[int]{3}, "t"}
	var j valuer = ce
	pce := &closedEmbed{a[int]{4}, "u"}
	var k setter = pce
	k.set(44)
	ce.v = 30
	return fmt.Sprint(i.val(), s.val(), pp.n, j.val(), k.val(), pce.v, ce.val())
}

func u0007() string {
	f := far[int]{lib.Cell[int]{V: 1}, "n"}
	var i lib.Valuer = f
	pf := &far[int]{lib.Cell[int]{V: 2}, "m"}
	var j lib.Valuer = pf
	pf.Set(20)
	f.Set(10)
	var k interface {
		Set(string)
		Val() string
	} = &far[string]{lib.Cell[string]{V: "s"}, ""}
	k.Set("t")
	return fmt.Sprint(i.Val(), j.Val(), f.Val(), k.Val())
}

func u0008() string {
	vals := []any{b[string, int]{"k", a[int]{1}}, &b[string, int]{"k", a[int]{2}}, b[string, string]{"k", a[string]{"s"}}, &b[int, string]{1, a[string]{"t"}}, two[int, string]{}, &two[int, string]{}, own[int]{}, closedEmbed{}, plain{}, &plain{}, 5}
	r := ""
	for _, v := range vals {
		_, isV := v.(valuer)
		_, isS := v.(setter)
		_, isT := v.(textual)
		_, isN := v.(named)
		kind := "-"
		switch x := v.(type) {
		case setter:
			kind = fmt.Sprint("setter", x.val())
		case valuer:
			kind = fmt.Sprint("valuer", x.val())
		case textual:
			kind = "textual" + x.val()
		}
		r += fmt.Sprint(isV, isS, isT, isN, kind, ";")
	}
	return r
}

func u0009() string {
	x := b[string, int]{"k", a[int]{1}}
	var st fmt.Stringer = x
	var sp fmt.Stringer = &x
	x.v = 2
	t := two[int, string]{a: a[int]{8}}
	return fmt.Sprint(st.String(), sp.String(), x, &x, t.String(), fmt.Sprintf("%v %s", x, deep[int]{}))
}

func u0010() string {
	x := &b[string, int]{"k", a[int]{1}}
	f := x.val
	g := x.set
	h := b[string, int].val
	g(5)
	vs := []valuer{x, *x, closedEmbed{a[int]{6}, ""}, deep[int]{b[string, int]{"", a[int]{7}}}}
	m := map[string]setter{"x": x}
	m["x"].set(50)
	r := fmt.Sprint(f(), h(*x), x.val())
	for _, v := range vs {
		r += fmt.Sprint(" ", v.val())
	}
	return r
}

func u0011() string {
	var wg sync.WaitGroup
	x := &b[string, int]{"k", a[int]{1}}
	wg.Add(1)
	done := make(chan int, 3)
	go func() { defer wg.Done(); x.set(2); done <- x.val() }()
	wg.Wait()
	_ = done
	y := &b[string, int]{"k", a[int]{1}}
	go y.val()
	go x.String()
	defer y.val()
	defer x.set(0)
	var mu sync.Mutex
	n := 0
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() { defer wg.Done(); mu.Lock(); n += x.val(); mu.Unlock() }()
	}
	wg.Wait()
	return fmt.Sprint(n, x.val(), <-done)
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
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
}
