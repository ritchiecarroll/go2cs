package main

import "fmt"

type ho struct{ v []func(xs ...string) bool }

var some []func(xs ...string) bool

func f(xs ...string) bool { return len(xs) > 1 }

func main() {
	num := 3
	_ = num
	h := ho{v: append(some, func(xs ...string) bool { return true })}; h.v = append(h.v, func(xs ...string) bool { return num > 3 }); fmt.Printf("%T %v\n", h.v, h.v[1]("a"))
}
