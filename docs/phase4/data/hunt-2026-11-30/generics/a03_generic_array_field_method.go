package main

import "fmt"

type Box[T any] struct{ V T }

func (b *Box[T]) Get() T { return b.V }

func main() {
	b := &Box[[2]int]{[2]int{1, 2}}
	v := b.Get()
	v[0] = 9
	fmt.Println(b.V, v)
}
