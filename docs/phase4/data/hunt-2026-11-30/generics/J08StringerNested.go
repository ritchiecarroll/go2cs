package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) String() string { return fmt.Sprintf("[%v]", b.V) }

type PBox[T any] struct{ V T }

func (b *PBox[T]) String() string { return fmt.Sprintf("<%v>", b.V) }

func main() {
	m := map[string]Box[int]{"a": {1}, "b": {2}}
	fmt.Println(m)
	ps := []*Box[string]{{"x"}, {"y"}}
	fmt.Println(ps)
	fmt.Println([]Box[Box[int]]{{Box[int]{3}}})
	fmt.Println(PBox[int]{4}, &PBox[int]{5})
	fmt.Printf("%v %s %+v\n", Box[float64]{1.5}, Box[bool]{true}, Box[int]{6})
}
