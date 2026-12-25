package main

import "fmt"

type box[T any] struct{ V T }

func f() {}

func main() {
	fmt.Printf("%T\n", box[[2]int]{})
	fmt.Println(func(int) string { return "" } == nil)
	fmt.Println(func() {} != nil, f == nil)
	var g func()
	fmt.Println(g == nil, (func() {}) == nil)
	b := func() int { return 1 } == nil
	fmt.Println(b)
	if (func() int { return 1 }) != nil {
		fmt.Println("yes")
	}
}
