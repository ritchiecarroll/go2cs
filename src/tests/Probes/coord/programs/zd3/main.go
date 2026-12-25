package main

import "fmt"

type hold[E any] struct{ V E }

func loop[E any](x, y hold[E]) (out []hold[E]) {
	for o, i := x, 0; i < 2; i++ {
		out = append(out, o)
		x = y
	}
	return
}

func main() { fmt.Println(loop(hold[[2]int]{[2]int{1, 2}}, hold[[2]int]{[2]int{8, 9}})) }
