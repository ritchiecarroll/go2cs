package main

import "fmt"

type S struct {
	A int
	B string
	C []int
	D map[string]int
	E *int
}

func Zero[T any]() T {
	var z T
	return z
}

func IsZero[T comparable](v T) bool {
	var z T
	return v == z
}

func ZeroPtr[T any]() *T { return new(T) }

func main() {
	fmt.Printf("%v|%q|%v|%v|%v\n", Zero[int](), Zero[string](), Zero[[]int]() == nil, Zero[map[int]int]() == nil, Zero[*S]() == nil)
	fmt.Printf("%+v\n", Zero[S]())
	fmt.Println(Zero[[2]bool](), Zero[error]() == nil, Zero[any]() == nil, Zero[func()]() == nil)
	fmt.Println(IsZero(0), IsZero(""), IsZero(struct{ X int }{}), IsZero([2]int{0, 1}), IsZero[any](nil))
	p := ZeroPtr[S]()
	p.A = 3
	fmt.Println(p.A, p.C == nil, *ZeroPtr[float64]())
	var ch chan int = Zero[chan int]()
	fmt.Println(ch == nil)
}
