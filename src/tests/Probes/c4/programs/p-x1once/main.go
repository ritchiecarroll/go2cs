package main

import "fmt"

func double(x int) int { return 2 * x }

type T struct{ k int }

func (t T) mul(x int) int { return t.k * x }

var pv = double

func main() {
	(func(int) int)(double)(8)
	x := (func(int) int)(double)(8)
	y := (func(int) int)(pv)(9)
	z := (func(int) int)(T{3}.mul)(4)
	loc := func(i int) int { return i + 1 }
	w := (func(int) int)(loc)(4)
	fmt.Println(x, y, z, w)
	go (func(int) int)(double)(8)
	defer (func(int) int)(double)(8)
	fmt.Println((func(int) (int, error))(func(i int) (int, error) { return i, nil })(2))
	(func())(func() { fmt.Println("v") })()
}
