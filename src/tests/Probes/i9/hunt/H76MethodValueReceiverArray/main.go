package main

import "fmt"

type A struct{ Arr [2]int }

func (a A) First() int { return a.Arr[0] }

type N struct{ X int }

func (n N) Get() int { return n.X }

type EmbN struct{ N }
type EmbA struct{ A }

func main() {
	a := A{[2]int{1, 2}}
	f1 := a.First
	a.Arr[0] = 10
	fmt.Println("direct-array", f1())
	e := EmbN{N{1}}
	f2 := e.Get
	e.X = 20
	fmt.Println("promoted-noarray", f2())
	ea := EmbA{A{[2]int{1, 2}}}
	f3 := ea.First
	ea.Arr[0] = 30
	fmt.Println("promoted-array", f3())
	pa := &A{[2]int{1, 2}}
	f4 := pa.First
	pa.Arr[0] = 40
	fmt.Println("ptr-array", f4())
	var i interface{ First() int } = a
	f5 := i.First
	a.Arr[0] = 50
	fmt.Println("iface", f5())
}
