// The operand of x++ and x-- is evaluated as the left side of x += 1 is: its calls first, a method value's receiver at
// the statement.
package main

import "fmt"

type C struct{ n int }

func (c C) Get() int { return c.n }

type box struct {
	xs [9]int
	at int
}

func (b *box) bump() int { b.at++; return 0 }

func (b *box) arr() *[9]int { b.at++; return &b.xs }

var kept func() int

func store(f func() int) int { kept = f; return 0 }

func two() (int, int) { return 1, 2 }

func add(a, b int) int { return a + b }

func main() {
	xs := []int{0, 0, 0, 0, 0}
	o := C{1}
	xs[store(o.Get)]++
	o.n = 9
	fmt.Println(kept(), xs)

	o.n = 2
	for i := 0; i < 2; xs[store(o.Get)]-- {
		i++
		o.n += i
	}
	o.n = 9
	fmt.Println(kept(), xs)

	b := box{}
	xs[b.at+b.bump()]++
	fmt.Println(xs, b.at)
	xs[add(two())]++
	b.arr()[b.at]++
	b.arr()[b.bump()+b.at]++
	fmt.Println(xs, b)

	i := 1
	m := map[string]int{}
	k := "a"
	m[func() string { i = 7; return k }()]++
	(*b.arr())[1]++
	fmt.Println(m, i, b)

	if xs[store(o.Get)]++; xs[0] != 0 {
		fmt.Println("if", xs)
	}
	switch xs[store(o.Get)]--; xs[0] {
	default:
		fmt.Println("switch", xs)
	}
	p := &xs[store(o.Get)]
	*p++
	fmt.Println(*p)
}
