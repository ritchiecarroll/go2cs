package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Pair[K comparable, E any] struct {
	Box[E]
	Key K
}

func main() {
	p := Pair[string, int]{Box[int]{3}, "k"}
	fmt.Println(p.Get(), p.V, p.Key)
}
