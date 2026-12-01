package main

import "fmt"

type Box[T comparable] struct {
	V  T
	ok bool
}

func (b Box[T]) IsZero() bool { return b == Box[T]{} }

func main() {
	fmt.Println(Box[int]{} == Box[int]{}, Box[string]{V: "a"}.IsZero(), Box[string]{}.IsZero())
	var b Box[float64]
	fmt.Printf("%v %+v\n", b, b)
	bs := make([]Box[int], 2)
	bs[1].V = 3
	fmt.Println(bs, bs[0].IsZero(), bs[1].IsZero())
	m := map[Box[int]]int{{}: 1}
	fmt.Println(m[Box[int]{}], m[Box[int]{V: 1}])
}
