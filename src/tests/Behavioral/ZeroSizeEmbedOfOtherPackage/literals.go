package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"

	"ZeroSizeEmbedOfOtherPackage/head"
)

type noCopy struct{}
type ownHead struct {
	noCopy
	N int
	M int
}
type around struct {
	head.Head
	N2 int
}
type aside struct {
	noCopy
	head.Exported
	K int
}
type over head.Head

func give() (head.Empty, int) { return head.Empty{}, 5 }
func gen[T any](v T) T        { w := v; p := &w; return *p }
func zero[T any]() (z T)      { return }

// A composite literal of another package's struct passes the fields that it names. The constructor stored the empty structs after them, and
// C#'s empty struct has a byte: N: 1 was 0 (J667).
func literals() {
	fmt.Println(head.Head{N: 1}.N, head.Head{N: 257}.N, head.Head{N: -1}.N, head.NewHead(3).N, head.NewFull(4).N)
	fmt.Println(head.Small{B: 5, C: 6}, head.Flag{OK: true}, head.Float{F: 1.1}, head.Two{N: 7, M: 8}, head.Middle{A: 1, B: 2, C: 3})
	fmt.Println(head.Nested{N: 9}, head.Deep{Head: head.Head{N: 10}, K: 11}, head.Last{N: 12}, head.Exported{N: 13}, head.Exported{head.Empty{}, 14})
	fmt.Println(head.Named{N: 15, M: 16}, head.Named{head.Empty{}, 17, head.Empty{}, 18}, head.NewNamed(19), head.NewNamed2(20), head.Mixed{N: 21}, head.NewMixed(22, 23), head.NewMixed(22, 23).Sum())
	fmt.Println(head.Array{A: [2]int{24, 25}}, head.Text{S: "s", N: 26}, head.Generic[int]{V: 27, N: 28}, head.Generic[string]{V: "v", N: 29}, head.Generic[head.Head]{V: head.Head{N: 30}, N: 31}, head.Zeros{N: 32})
	fmt.Println(over{N: 34}, over(head.Head{N: 36}), head.Head(over{N: 37}))
	fmt.Println(ownHead{N: 39, M: 40}, ownHead{noCopy{}, 41, 42}, around{head.Head{N: 43}, 44}, around{Head: head.Head{N: 45}}, aside{Exported: head.Exported{N: 46}, K: 47})
	fmt.Println(head.NewMiddle(48, 49, 50), head.NewMiddle2(51, 52, 53))
	p, s, m := &head.Head{N: 54}, []head.Head{{N: 55}, {N: 56}}, map[string]head.Two{"k": {N: 57, M: 58}}
	a := [2]head.Flag{{OK: true}, 1: {OK: true}}
	var i any = head.Head{N: 59}
	fmt.Println(p.N, s, m, a, i, i.(head.Head).N, i == any(head.Head{N: 59}), head.Head{N: 1} == head.Head{}, struct {
		noCopy
		H head.Head
		N int
	}{H: head.Head{N: 60}, N: 61})
	fmt.Println(unsafe.Sizeof(head.Head{}), unsafe.Offsetof(head.Head{}.N), unsafe.Sizeof(head.Middle{}))
}

// A store to an empty field and a copy of the struct write nothing over its neighbour.
func stores() {
	x := head.Named{N: 1, M: 2}
	x.E = head.Empty{}
	x.E, x.F = x.F, x.E
	var n int
	x.E, n = give()
	y := x
	y.F = x.E
	y.N += n
	e := &x.E
	*e = head.Empty{}
	ch := make(chan head.Empty, 1)
	ch <- x.E
	x.E = <-ch
	fmt.Println(x, y, x.E.Name())
	xs := []head.Named{x, y}
	xs[1].E = xs[0].F
	xs[0], xs[1] = xs[1], xs[0]
	copy(xs, []head.Named{{N: 70, M: 71}})
	px := &xs[1]
	px.E = head.Empty{}
	(*px).F = head.Empty{}
	fmt.Println(xs, *px)
	z := head.Exported{N: 3}
	z.Empty = head.Empty{}
	h := head.NewHead(4)
	h.Inc()
	q := &h
	q.Inc()
	*q = head.Head{N: q.N + 1}
	g := h
	g.N = 300
	fmt.Println(z, h, g, gen(h), gen(head.Two{N: 5, M: 6}), zero[head.Two]())
	rv := reflect.ValueOf(&x).Elem()
	rv.Field(0).Set(reflect.ValueOf(head.Empty{}))
	rv.Field(2).SetZero()
	rz := reflect.ValueOf(&z).Elem()
	rz.FieldByName("Empty").Set(reflect.Zero(reflect.TypeFor[head.Empty]()))
	nw := reflect.New(reflect.TypeFor[head.Head]()).Elem()
	nw.FieldByName("N").SetInt(77)
	nc := reflect.New(nw.Type()).Elem()
	nc.Set(nw)
	fmt.Println(x, z, nw, nc.Field(1), rv.NumField())
	var back head.Named
	j, _ := json.Marshal(head.Named{N: 80, M: 81})
	err := json.Unmarshal([]byte(`{"N":1,"E":{},"M":2,"F":{}}`), &back)
	fmt.Println(string(j), back, err)
	var hb head.Head
	err = json.Unmarshal([]byte(`{"N":1}`), &hb)
	fmt.Println(hb, err)
	o := ownHead{N: 1, M: 2}
	o.noCopy = noCopy{}
	f := func() ownHead { return ownHead{M: 9} }
	fmt.Println(o, f(), func(h head.Head) head.Head { h.N++; return h }(h))
}

func heads() {
	literals()
	stores()
}
