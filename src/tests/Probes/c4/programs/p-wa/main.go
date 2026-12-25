package main

import "fmt"

type Floats []float64

func main() {
	a := append(Floats{}, float64(3/2))
	b := append(Floats{}, 1.0)
	c := append(Floats{}, 3.0/2)
	fmt.Printf("%T %v %T %v %T %v\n", a, a, b, b, c, c)
}
