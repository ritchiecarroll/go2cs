// A promoted field that has the name of a type parameter of the struct, or of the struct itself.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Text struct {
	T string
	K int
}

func (t *Text) Set(s string) { t.T = s }
func (t Text) Get() string   { return t.T }

type Pair[T any] struct {
	Held T
	Text
}
type Two[K comparable, V any] struct {
	Key K
	*Text
	Val V
}
type Shadow[T any] struct {
	T T
	Text
}
type Over struct{ Pair[int] }
type Again[T any] struct{ Pair[T] }
type Inner[T any] struct{ T []T }
type Gen[T any] struct {
	Inner[T]
	x int
}

func (p Pair[T]) read() string       { return p.T + "!" }
func (p *Pair[T]) write(s string)    { p.T = s }
func addr[T any](p *Pair[T]) *string { return &p.T }
func make2[T any](v T) Pair[T]       { return Pair[T]{Held: v, Text: Text{T: "m", K: 1}} }

func local[T any](v T) string {
	type loc struct {
		h T
		Text
	}
	l := loc{v, Text{"l", 2}}
	l.T += "z"
	r := &l
	r.T += "w"
	return fmt.Sprint(l.T, l.K, l.h)
}

func parameters() {
	p := Pair[int]{Held: 1, Text: Text{T: "t"}}
	p.T += "x"
	q := &p.T
	*q += "y"
	r := &p
	r.T += "z"
	fmt.Println(p.T, p.Held, p, r.T, p.read(), p.Get())
	p.write("w")
	p.Set(p.T + "s")
	*addr(&p) += "a"
	fmt.Println(p.T, p.Text.T, len(p.T), p.T == "wsa")
	t := Two[string, int]{"k", &Text{T: "two", K: 7}, 9}
	t.K++
	t.T = "TWO"
	k := &t.K
	*k *= 2
	fmt.Println(t.K, t.T, t.Key, t.Val, *t.Text)
	s := Shadow[int]{T: 5, Text: Text{T: "hid"}}
	s.T++
	fmt.Println(s.T, s.Text.T, s.Get())
	o := Over{p}
	o.T += "o"
	op := &o.T
	*op += "p"
	fmt.Println(o.T, o.K, o.Held)
	a := Again[bool]{make2(true)}
	a.T += "g"
	ap := &a
	ap.T += "h"
	aq := &ap.T
	*aq += "i"
	fmt.Println(a.T, a.Held, a.K)
	g := Gen[int]{Inner[int]{[]int{1}}, 2}
	g.T = append(g.T, 4)
	g.T[0] = 9
	fmt.Println(g.T, len(g.T), g.Inner.T)
	fmt.Println(local(3))
	c := p
	c.T = "copy"
	fmt.Println(c.T, p.T, c == p)
	fmt.Printf("%+v %v\n", p, s)
	m := map[string]Pair[int]{"a": p}
	fmt.Println(m["a"].T)
	xs := []Pair[int]{p, c}
	xs[1].T += "el"
	e := &xs[1].T
	*e += "em"
	fmt.Println(xs[1].T, xs[0].T)
	f := func() { p.T += "cl" }
	f()
	defer func() { fmt.Println(p.T) }()
	p.T += "end"
}

type Own[T any] struct {
	T T
	n int
}
type Out struct {
	Own[string]
	m int
}
type Deep struct{ Out }
type Ptr struct{ *Out }

func outward() {
	o := Out{Own: Own[string]{T: "a", n: 2}, m: 3}
	o.T += "x"
	p := &o.T
	*p += "y"
	fmt.Println(o, o.T, o.Own.T)
	d := Deep{o}
	d.T = "d"
	q := &d.T
	*q += "e"
	r := Ptr{&o}
	r.T = "r"
	fmt.Println(d.T, r.T, o.T, len(r.T))
}

type Func struct{ v int }
type Sym struct {
	Func *Func
	n    int
}
type Node struct{ Sym2 }
type Sym2 struct{ Node int }
type Outer struct{ Node }

func ownName() {
	n := Node{Sym2{4}}
	n.Node++
	p := &n.Node
	*p++
	fmt.Println(n.Node, n)
	o := Outer{n}
	fmt.Println(o.Node)
	fmt.Println(o.Node.Node)
}

// Alias of a defined type over such a struct, and an embed below a type of its own.
type Def Pair[string]
type DefG[T any] Pair[T]
type T struct{ Q int }

func (t *T) Inc() { t.Q++ }

type HoldsT struct{ T }
type Third[T any] struct {
	HoldsT
	v T
}

func deeper() {
	d := Def{Held: "h", Text: Text{T: "def"}}
	d.T += "1"
	p := &d.T
	*p += "2"
	g := DefG[int]{Held: 1, Text: Text{T: "gen"}}
	g.T += "3"
	q := &g.T
	*q += "4"
	fmt.Println(d.T, g.T, d.K, g.Held)
	t := Third[int]{v: 1}
	t.T.Q = 4
	t.Inc()
	r := &t.T
	r.Inc()
	fmt.Println(t.T.Q, t.Q, t.T, t.v)
	x := Pair[int]{Text: Text{T: "same"}}
	fmt.Println(&x.T == &x.Text.T, &x.K == &x.Text.K)
}

type Placed[T any] struct {
	n int
	T T
}
type PlacedOut struct{ Placed[string] }
type Arr[T any] struct {
	s string
	T [3]T
}
type ArrOut[T any] struct {
	n int
	Arr[T]
}

// The place of a renamed field: its pointer is the same however it is taken, and its offset is Go's.
func places() {
	o := Placed[string]{T: "a"}
	fmt.Println(uintptr(unsafe.Pointer(&o.T))-uintptr(unsafe.Pointer(&o)), unsafe.Offsetof(o.T))
	u := PlacedOut{o}
	fmt.Println(&u.T == &u.Placed.T, uintptr(unsafe.Pointer(&u.T))-uintptr(unsafe.Pointer(&u)))
	fmt.Println(reflect.ValueOf(&o).Elem().Field(1).Addr().Interface() == any(&o.T), reflect.TypeOf(o).Field(1).Name)
	seen := map[*string]int{&u.T: 1}
	fmt.Println(seen[&u.Placed.T])
	a := ArrOut[int]{Arr: Arr[int]{T: [3]int{1, 2, 3}}}
	p := &a.T
	p[1] = 20
	e := &a.T[2]
	*e = 30
	fmt.Println(a.T, len(p), len(a.T[:]), p == &a.Arr.T)
	f, ok := reflect.TypeOf(a).FieldByName("T")
	fmt.Println(f.Name, f.Type, f.Index, ok)
}

func main() {
	places()
	parameters()
	outward()
	ownName()
	deeper()
}
