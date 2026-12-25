package main

import (
	"fmt"
)

type C chan int

func r[T ~chan E, E any](c T) (E, bool) {
	select {
	case x, ok := <-c:
		return x, ok
	default:
	}
	var z E
	return z, false
}
func w[T ~chan E, E any](c T, v E) { c <- v }

func main() {
	c := make(C, 1)
	w(c, 4)
	fmt.Println(r(c))
}
