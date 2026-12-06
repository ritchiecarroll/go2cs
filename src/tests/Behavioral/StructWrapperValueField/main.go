package main

import (
	"fmt"
	"reflect"
)

// gorm's clause shape: a struct with a field named Value, and defined types over it. The wrapper forwards the
// field under its Go name, so the wrapper's own underlying accessor must not also be named Value (CS0102).
type Eq struct {
	Column any
	Value  any
}

func (eq Eq) Build() string { return fmt.Sprint(eq.Column, "=", eq.Value) }

type Gt Eq

func (gt Gt) Build() string { return fmt.Sprint(gt.Column, ">", gt.Value) }

// A pointer-receiver method writes the forwarded field through the wrapper.
func (gt *Gt) Bump() { gt.Value = gt.Value.(int) + 1 }

type Lt Eq

type Expression interface{ Build() string }

// A second level: a defined type over the defined type.
type Gte Gt

// A wrapper whose struct has NO Value field keeps the plain accessor name (control).
type Pair struct{ A, B int }

type Swapped Pair

func main() {
	g := Gt{Column: "age", Value: 18}
	fmt.Println(g.Build(), g.Value)

	g.Value = 21
	g.Bump()
	fmt.Println(g.Build())

	p := &g
	p.Value = 30
	fmt.Println(g.Value, p.Build())

	e := Eq(g)
	e.Value = "x"
	fmt.Println(e.Build(), g.Build())

	l := Lt(e)
	fmt.Println(l.Column, l.Value)

	exprs := []Expression{Eq{"a", 1}, Gt{"b", 2}}
	for _, x := range exprs {
		fmt.Println(x.Build())
	}

	ge := Gte(g)
	ge.Value = 99
	fmt.Println(ge.Column, ge.Value, g.Value)

	s := Swapped{A: 1, B: 2}
	fmt.Println(s.A, s.B, Pair(s))

	fmt.Printf("%v %+v\n", g, g)
	fmt.Println(reflect.TypeOf(g).NumField(), reflect.ValueOf(g).Field(1).Interface())
	m := map[Gt]bool{{Column: "k", Value: 1}: true}
	fmt.Println(m[Gt{Column: "k", Value: 1}])
}
