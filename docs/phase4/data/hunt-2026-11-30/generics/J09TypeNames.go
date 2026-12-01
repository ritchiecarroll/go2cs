package main

import "fmt"

type Box[T any] struct{ V T }
type Pair[K comparable, V any] struct {
	K K
	V V
}
type Num int

func main() {
	fmt.Printf("%T\n", Box[int]{})
	fmt.Printf("%T\n", Pair[string, int]{})
	fmt.Printf("%T\n", Box[Box[int]]{})
	fmt.Printf("%T\n", Box[[]int]{})
	fmt.Printf("%T\n", Box[map[string]int]{})
	fmt.Printf("%T\n", Box[*int]{})
	fmt.Printf("%T\n", Box[Num]{})
	fmt.Printf("%T\n", &Box[string]{})
	fmt.Printf("%T\n", []Box[int]{})
	fmt.Printf("%T\n", Box[[2]string]{})
	fmt.Printf("%T\n", Box[any]{})
	fmt.Printf("%T\n", Box[struct{ X int }]{})
	fmt.Printf("%#v\n", Pair[string, int]{"a", 1})
}
