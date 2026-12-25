package main

import "fmt"

type T struct{ x int }

func (t T) add(v int) int { return t.x + v }

func main() {
	a := 1
	f := func() int { a = 2; return 3 }
	fmt.Println(a, f()) // plain read vs a call

	s := T{x: 1}
	g := func() int { s.x = 10; return 5 }
	fmt.Println(s.x, g()) // member read vs a call

	r := T{x: 1}
	h := func() int { r.x = 100; return 7 }
	fmt.Println(r.add(h())) // receiver (value) vs a call in its argument
}
