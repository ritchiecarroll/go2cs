package main

import "fmt"

type Box[T any] struct{ V T }

type Holder[V any] struct {
	Box[V]
}

func main() {
	h := Holder[int]{Box[int]{3}}
	fmt.Println(h.V)
}
