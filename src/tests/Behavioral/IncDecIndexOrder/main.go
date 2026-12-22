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

func pick(f func() int) int { return f() }

// A literal in the index reads the variable as the statement finds it, and a kept one the variable itself.
func literals() {
	xs := []int{0, 0, 0}
	k := 1
	xs[pick(func() int { return k })]++
	k = 2
	xs[pick(func() int { return k })]--
	t := C{0}
	xs[pick(func() int { return t.n })]++
	xs[store(func() int { return t.n })]++
	t.n = 5
	fmt.Println(xs, k, kept())
	for i := 0; i < 2; xs[pick(func() int { return k })]++ {
		i++
		k--
	}
	fmt.Println(xs, k)

	wants := []int(nil)
	wants = append(wants, 1, 2, 4)
	seen := map[int]int{}
	for i := range wants {
		xs[pick(func() int { return wants[i] % 3 })]++
		seen[pick(func() int { return len(wants) + i })]--
	}
	xs[store(func() int { return wants[0] })]++
	wants[0] = 7
	fmt.Println(xs, seen, kept())
	for i := 0; i < 2; xs[pick(func() int { return wants[i] % 3 })]-- {
		i++
	}
	fmt.Println(xs)
}

func main() {
	literals()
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
