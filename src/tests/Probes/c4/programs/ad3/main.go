package main

import "fmt"

type ho struct{ v []func(xs ...string) bool }

var some []func(xs ...string) bool

func f(xs ...string) bool { return len(xs) > 1 }

func main() {
	num := 3
	_ = num
	v := append([]func(xs ...string) bool{}, func(xs ...string) bool { return true }); fmt.Printf("%T %v\n", v, v[0]("a"))
}
