package main

import "fmt"

type Box[T any] struct {
	Val T
}

func (b *Box[T]) Set(v T) { b.Val = v }

type Mid[V any] struct {
	Box[V]
	Tag string
}

type Outer[E any] struct {
	Mid[E]
	ID int
}

func main() {
	var o Outer[float64]
	o.Set(2.5)
	o.Tag = "t"
	fmt.Println(o.Val, o.Tag, o.ID, o.Mid.Box.Val)
}
