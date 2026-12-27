// The methods a type declared in a function body promotes, defined over a struct: values, expressions, interfaces.
package main

import (
	"fmt"
	"reflect"
	"sync"

	"go2cs/LocalDefinedPromotedMethods/lib"
)

type inner struct{ v int }

func (i *inner) Set(v int)     { i.v = v }
func (i inner) Get() int       { return i.v }
func (i inner) String() string { return fmt.Sprint("inner ", i.v) }

type base struct{ inner }

func (b *base) Own() {}

type deep struct {
	n int
	base
}
type withPtr struct{ *inner }
type withIface struct{ fmt.Stringer }
type setter interface{ Set(int) }
type getter interface{ Get() int }

func apply(f func(int), v int) { f(v) }

func values() {
	type local base
	var l local
	f := l.Set
	f(4)
	g := l.Get
	h := (&l).Set
	fmt.Println(l.v, g())
	h(5)
	fmt.Println(l.Get(), g())
	apply(l.Set, 6)
	p := &l
	k := p.Set
	k(7)
	m := p.Get
	fmt.Println(l.v, m())
	e := (*local).Set
	e(&l, 8)
	n := local.Get
	fmt.Println(n(l))
	defer func() { fmt.Println("deferred", l.v) }()
	defer l.Set(9)
	fs := []func(int){l.Set, p.Set}
	fs[1](10)
	fmt.Println(l.v)
}

func interfaces() {
	type local base
	l := local{inner{1}}
	var s setter = &l
	s.Set(2)
	var g getter = l
	fmt.Println(l.v, g.Get(), l)
	var a any = &l
	if st, ok := a.(setter); ok {
		st.Set(3)
	}
	_, isGetter := any(l).(getter)
	_, isSetter := any(l).(setter)
	_, isStringer := a.(fmt.Stringer)
	fmt.Println(l.v, isGetter, isSetter, isStringer)
	fmt.Println(reflect.TypeOf(l).NumMethod(), reflect.TypeOf(&l).NumMethod())
	fmt.Println(fmt.Sprint(l), fmt.Sprintf("%v %s", &l, l))
}

func shapes() {
	type overDeep deep
	d := overDeep{n: 1}
	d.Set(1)
	f := d.Set
	f(2)
	fmt.Println(d.v, d.Get(), d.n)
	type overPtr withPtr
	i := &inner{5}
	o := overPtr{i}
	s := o.Set
	s(6)
	fmt.Println(i.v, o.Get())
	type overIface withIface
	w := overIface{Stringer: inner{7}}
	t := w.String
	fmt.Println(t(), w.String())
	type overMutex struct{ sync.Mutex }
	type again overMutex
	var x again
	lock, unlock := x.Lock, x.Unlock
	lock()
	fmt.Println(x.TryLock())
	unlock()
	fmt.Println(x.TryLock())
	type second local1
	var y second
	z := y.Set
	z(11)
	fmt.Println(y.v)
}

type local1 base

func generic[T any](v T) (int, T) {
	type local base
	var l local
	f := l.Set
	f(12)
	return l.Get(), v
}

func shadow() {
	type base struct{ inner }
	type local base
	var l local
	f := l.Set
	f(13)
	fmt.Println(l.v)
	func() {
		type local base
		var l local
		f := l.Set
		f(14)
		fmt.Println(l.v)
	}()
}

type pkgIface withIface

func packageLevel() {
	w := pkgIface{Stringer: inner{1}}
	t := w.String
	w.Stringer = inner{2}
	fmt.Println(t(), w.String())
}

func main() {
	packageLevel()
	fmt.Println(lib.Run(), lib.Generic("k", 1.5), lib.Generic(2, "v"), lib.Literal()(), lib.Value)
	values()
	interfaces()
	shapes()
	fmt.Println(generic("t"))
	shadow()
}
