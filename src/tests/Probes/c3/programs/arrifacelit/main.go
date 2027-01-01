package main

import "fmt"

type S struct{ A [2]int }
type I interface{ M() }
type E interface{}
type T [2]int

func (t T) M() {}

func main() {
	x := [2]int{1, 2}
	a := any(x)
	b := (interface{})(x)
	c := interface{}(x)
	d := E(x)
	s := S{x}
	e := interface{}(s)
	t := T{1, 2}
	f := I(t)
	g := interface{ M() }(t)
	h := []interface{}{interface{}(x)}
	x[0], s.A[0], t[0] = 100, 100, 100
	fmt.Println("any", a)
	fmt.Println("paren", b)
	fmt.Println("plain", c)
	fmt.Println("named empty", d)
	fmt.Println("struct", e)
	fmt.Println("named iface", f)
	fmt.Println("literal iface", g)
	fmt.Println("in slice", h)
}
