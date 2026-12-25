package main

import "fmt"

type Func[T any] struct{ V T }

type Action[A, B any] struct {
	A A
	B B
}

type Box[T any] struct{ V T }

func show(v any) { fmt.Printf("box:%T\n", v) }

func main() {
	show(Box[func() int]{})
	show(Box[Func[int]]{})
	show(Box[func(int, string)]{})
	show(Box[Action[int, string]]{})
	show(Box[func(int) bool]{})
}
