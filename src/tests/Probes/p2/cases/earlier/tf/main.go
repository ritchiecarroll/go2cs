package main

import (
	"fmt"
	"tf/lib"
)

type own func(int) int

func (o own) Serve(v int) int { return o(v) }

func double(v int) int { return v * 2 }

func main() {
	n := 3
	fmt.Println(lib.Run[lib.HandlerFunc](func(v int) int { return v + n }, 2))
	fmt.Println(lib.Run[lib.HandlerFunc](double, 2), lib.Run[own](double, 5), lib.Run[own](func(v int) int { return -v }, 5))
	f := func(v int) int { n++; return n * v }
	fmt.Println(lib.Run[lib.HandlerFunc](f, 2), n)
	fmt.Println(lib.All[lib.HandlerFunc](2, f, double, lib.HandlerFunc(f)), n)
	fmt.Println(lib.Show[lib.IDs]([]int{1, 2}), lib.Show[lib.Table](map[string]int{"a": 1}), lib.Show[lib.IDs](nil))
	fmt.Println(lib.Run[lib.Gen[string]](func(s string) string { return s }, 6))
	defer fmt.Println(lib.Run[lib.HandlerFunc](func(v int) int { return v }, 9))
}
