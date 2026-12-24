// Composite literals whose elements leave out their type, where the element type is a defined pointer type or a type
// parameter over a pointer: []PS{{f: 1}} means []PS{&S{f: 1}}.
package main

import "fmt"

type S struct {
	f int
	g string
}

type PS *S

type Quad [2]int
type PQ *Quad
type PA *[2]int
type PL *[]int
type PM *map[string]int

type Outer struct {
	list []PS
	m    map[string]PS
}

func plain() []*S   { return []*S{{f: 1}, {2, "two"}, {}, nil} }
func defined() []PS { return []PS{{f: 3}, {4, "four"}, {}, nil} }

func overPointer[P *S]() []P   { return []P{{f: 5}, {6, "six"}, nil} }
func overDefined[P PS]() []P   { return []P{{f: 7}, {}} }
func overTilde[P ~*S]() []P    { return []P{{f: 8}} }
func array[P *S]() [2]P        { return [2]P{1: {f: 9}} }
func values[P ~*S]() map[int]P { return map[int]P{1: {f: 10}} }
func ofElem[T any, P *[]T](v T) []P {
	return []P{{v, v}}
}

func main() {
	for _, p := range plain() {
		fmt.Print(p == nil, " ")
	}
	fmt.Println()
	for _, p := range defined() {
		if p != nil {
			fmt.Print(p.f, p.g, " ")
		} else {
			fmt.Print("nil ")
		}
	}
	fmt.Println()
	a := overPointer[*S]()
	fmt.Println(a[0].f, a[1].g, a[2] == nil, len(a))
	b := overDefined[PS]()
	fmt.Println(b[0].f, b[1].f, b[0] != b[1])
	c := overTilde[PS]()
	c[0].f++
	fmt.Println(c[0].f, overTilde[*S]()[0].f)
	d := array[*S]()
	fmt.Println(d[0] == nil, d[1].f)
	fmt.Println(values[PS]()[1].f, values[*S]()[1].f)
	fmt.Println(*ofElem[string, *[]string]("x")[0])

	// The other places an element's type is left out, over the other kinds of pointee.
	arr := [...]PS{2: {f: 11}}
	m := map[string]PS{"a": {f: 12}}
	keys := map[PS]int{{f: 13}: 1}
	for k, v := range keys {
		fmt.Println(k.f, v)
	}
	nested := [][]PS{{{f: 14}}, {{f: 15}, nil}}
	fmt.Println(arr[2].f, arr[0] == nil, m["a"].f, nested[1][0].f, nested[1][1] == nil)
	o := Outer{list: []PS{{f: 16}}, m: map[string]PS{"k": {f: 17}}}
	fmt.Println(o.list[0].f, o.m["k"].f)
	q := []PQ{{1, 2}}
	r := []PA{{3, 4}}
	l := []PL{{5, 6, 7}}
	n := []PM{{"n": 8}}
	fmt.Println(q[0][1], r[0][0], len(*l[0]), (*n[0])["n"])

	// Each literal is a new variable.
	x, y := defined(), defined()
	x[0].f = 100
	fmt.Println(x[0].f, y[0].f, x[0] == y[0])
	fmt.Printf("%T %T\n", x[0], a[0])
}
