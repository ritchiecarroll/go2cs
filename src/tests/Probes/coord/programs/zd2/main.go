package main

import "fmt"

type hold[E any] struct{ V E }

func lit[E any](x, y hold[E]) (out []hold[E]) {
	func(v hold[E]) { x = y; out = append(out, v) }(x)
	return
}

func main() { fmt.Println(lit(hold[[2]int]{[2]int{1, 2}}, hold[[2]int]{[2]int{8, 9}})) }
