package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"

	"ZeroSizeEmbedOfOtherPackage/head"
)

type none struct{}

func (none) Show() string { return "none" }
func (*none) Set() string { return "set" }

type pair struct {
	N int32
	Z none
	M int32
}
type last struct {
	N    int32
	lock struct{}
}
type first struct {
	none
	last
	K int
}
type tail struct {
	N int
	z [0]func()
}
type overPair pair
type twice overPair
type overLast last
type overFirst first
type overTail tail
type overHead head.Head
type overNamed head.Named
type overMarked head.Marked
type overOver head.OverMarked
type holds struct {
	overMarked
	P overPair
}
type overHolds holds

func (o *overMarked) Inc() { o.N++ }

type setter interface{ Set() string }

func view(v any) {
	t := reflect.TypeOf(v)
	p := reflect.New(t).Elem()
	p.Set(reflect.ValueOf(v))
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Print(f.Name, " ", f.Type, " ", f.Offset, "; ")
		if f.Type.Size() == 0 && f.IsExported() {
			p.Field(i).Set(reflect.Zero(f.Type))
		}
	}
	j, err := json.Marshal(v)
	fmt.Printf("%+v %#v %d %d %v %s %v\n", v, v, t.Size(), reflect.PointerTo(t).NumMethod(), p.Interface() == v, j, err)
}

// A type defined over a struct forwards each field of it by reference, and a field of an empty struct type is readonly in C#, which gives no
// writable one: CS8160, and CS0192 for a method with a pointer receiver (J672).
func defined() {
	for _, v := range []any{overPair{N: 1, M: 2}, twice{N: 3, M: 4}, overLast{N: 5}, overFirst{last: last{N: 6}, K: 7}, overHead{N: 8}, overNamed{N: 9, M: 10}, overMarked{N: 11},
		holds{overMarked{N: 13}, overPair{N: 14}}, overHolds{overMarked{N: 15}, overPair{M: 16}}} {
		view(v)
	}

	x := overPair{1, none{}, 2}
	x.Z = none{}
	z := &x.Z
	*z = none{}
	y := x
	y.Z, x.Z = x.Z, y.Z
	fmt.Println(x, y, x == y, x.Z.Show(), x.Z.Set(), z.Set(), pair(x), twice(x), unsafe.Offsetof(x.M))

	m := overMarked{N: 20}
	m.Mark = head.Mark{}
	p := &m
	p.Mark = head.Mark{}
	r := &p.Mark
	*r = head.Mark{}
	var s setter = p
	set := p.Set
	p.Inc()
	fmt.Println(m, m.Set(), p.Set(), m.Mark.Set(), r.Set(), s.Set(), set(), (*overMarked).Set(p), head.Marked(m), r == &m.Mark)

	o := overOver{N: 30}
	h := overHolds{}
	h.N = 31
	h.P.Z = none{}
	h.Inc()
	h.Mark = head.Mark{}
	f := overFirst{K: 32}
	f.none = none{}
	f.N = 33
	f.lock = struct{}{}
	t := overTail{N: 34}
	fmt.Println(o, o.Set(), h, h.Set(), f, f.Set(), f.Show(), t.N, len(t.z))

	xs := []overPair{{N: 1, M: 2}, {N: 3, M: 4}}
	for i := range xs {
		e := &xs[i]
		e.Z = none{}
		e.N++
	}
	fmt.Println(xs, map[overPair]overLast{xs[0]: {N: 50}})
}
