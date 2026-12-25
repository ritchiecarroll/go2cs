package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
)

type P struct {
	ar [3]int
	x  int
	s  []int
}
type F func(int) int
type W struct{ F }

func (f F) Invoke(i int) int { return f(i) + 1 }

type S interface{ String() string }
type V struct{ n int }

func (v V) String() string   { return fmt.Sprint("V", v.n) }
func (v *V) Ptr() string     { return "ptr" }
func (v V) Add(i int) int    { return v.n + i }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	f()
}

type Eq[T comparable] struct{ v T }

func kindOf[T any](v T) string {
	switch any(v).(type) {
	case Eq[int]:
		return "Eq[int]"
	case Eq[[2]int]:
		return "Eq[[2]int]"
	}
	return "none"
}

func main() {
	w := W{func(i int) int { return i * 2 }}
	fmt.Println(w.Invoke(3), w.F(3), w.F.Invoke(3))
	var np *P
	try("len arr", func() { fmt.Println(len(np.ar)) })
	try("cap arr", func() { fmt.Println(cap(np.ar)) })
	try("discard len", func() { _ = len(np.ar) })
	try("range idx", func() {
		n := 0
		for i := range np.ar {
			n += i
		}
		fmt.Println(n)
	})
	var pa *[4]int
	try("len pa", func() { fmt.Println(len(pa), cap(pa)) })
	try("range pa", func() {
		n := 0
		for i := range pa {
			n += i
		}
		fmt.Println(n)
	})
	try("range pa val", func() {
		n := 0
		for _, v := range pa {
			n += v
		}
		fmt.Println(n)
	})
	var ni S
	try("nil iface mv discard", func() { _ = ni.String })
	try("nil iface mv assign", func() { f := ni.String; fmt.Println("assigned", f != nil) })
	try("nil iface mv defer", func() { defer fmt.Println("d1"); defer ni.String(); fmt.Println("body") })
	try("nil iface mv pass", func() { g := func(f func() string) { fmt.Println("got") }; g(ni.String) })
	try("nil iface mv field", func() { h := struct{ f func() string }{ni.String}; fmt.Println("built", h.f != nil) })
	var nv *V
	try("nil ptr value mv", func() { f := nv.Add; fmt.Println("assigned", f != nil) })
	try("nil ptr value mv defer", func() { defer nv.Add(1); fmt.Println("body") })
	try("nil ptr ptr mv", func() { f := nv.Ptr; fmt.Println("assigned", f()) })
	try("nil ptr value mv as arg", func() { g := func(f func(int) int) { fmt.Println("got") }; g(nv.Add) })
	var r io.Reader
	try("nil reader mv", func() { f := r.Read; fmt.Println("assigned", f != nil) })
	v := V{1}
	f := v.Add
	v.n = 10
	fmt.Println(f(1))
	var i2 S = v
	g := i2.String
	i2 = V{99}
	fmt.Println(g())
	n, neg, big := 1, -1, math.MaxInt
	try("make len>cap", func() { s := make([]int, 2, n); fmt.Println(len(s), cap(s)) })
	try("make neg len", func() { s := make([]int, neg); fmt.Println(len(s)) })
	try("make neg cap", func() { s := make([]int, 0, neg); fmt.Println(len(s)) })
	try("make big", func() { s := make([]int, big); fmt.Println(len(s)) })
	try("make big cap", func() { s := make([]int, 0, big); fmt.Println(len(s)) })
	try("make chan neg", func() { c := make(chan int, neg); fmt.Println(cap(c)) })
	try("make map neg", func() { m := make(map[int]int, neg); m[1] = 1; fmt.Println(len(m)) })
	try("make str", func() { s := make([]string, 3, n); fmt.Println(len(s), cap(s)) })
	try("make byte", func() { s := make([]byte, 5, n); fmt.Println(len(s), cap(s)) })
	var i8 int8 = -1
	try("make i8", func() { s := make([]byte, i8); fmt.Println(len(s), cap(s)) })
	try("repeat neg", func() { strings.Repeat("x", neg) })
	fmt.Println(any(Eq[float64]{math.NaN()}) == any(Eq[float64]{math.NaN()}), Eq[float64]{math.NaN()} == Eq[float64]{math.NaN()}, Eq[any]{1} == Eq[any]{int8(1)}, Eq[any]{1} == Eq[any]{1})
	e := Eq[float64]{math.NaN()}
	fmt.Println(e == e, e != e, any(e) == any(e))
	type Q struct{ f float64 }
	q := Q{math.NaN()}
	fmt.Println(q == q, any(q) == any(q), [1]float64{math.NaN()} == [1]float64{math.NaN()})
	z := Eq[float64]{math.Copysign(0, -1)}
	fmt.Println(z == Eq[float64]{0}, any(z) == any(Eq[float64]{0}), len(map[Eq[float64]]int{z: 1, {0}: 2}))
	try("uncmp field", func() { a := Eq[any]{[]int{1}}; fmt.Println(a == a) })
	try("uncmp field2", func() { a := Eq[any]{[]int{1}}; fmt.Println(a == Eq[any]{1}) })
	fmt.Println(kindOf(Eq[int]{}), kindOf(Eq[[2]int]{}), kindOf(Eq[[3]int]{}), kindOf(Eq[[4]int]{}))
	fmt.Printf("%T %T\n", Eq[[2]int]{}, map[string]Eq[[3]int]{})
	const Ver uint16 = 3
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, Ver+1)
	fmt.Println(b.Bytes())
}
