package main

import "fmt"

type ho struct{ v []func(xs ...string) bool }

var some []func(xs ...string) bool

func f(xs ...string) bool { return len(xs) > 1 }

func main() {
	num := 3
	_ = num
	q := new([]func(xs ...string) bool); *q = append(*q, func(xs ...string) bool { return num == 3 }); fmt.Println((*q)[0]())
}
