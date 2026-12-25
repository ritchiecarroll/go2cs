// Review probe: a generic function that carries the companion and declares a local struct with a [2]V field.
package main

import "fmt"

func local[V any]() any {
	var z V
	var s struct {
		a [2]V
		n int
	}
	s.n = len(s.a)
	return fmt.Sprint(z, s.a, s.n)
}

func main() {
	fmt.Println(local[[3]int]())
	fmt.Println(local[int]())
}
