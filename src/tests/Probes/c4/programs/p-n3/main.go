package main

import "fmt"

type Func func(int) int

func apply(f func(string) int) int { return f("ab") }

func main() {
	fmt.Println(apply(func(s string) int { return len(s) }), Func(func(i int) int { return i })(3))
}
