package main

import "fmt"

func Zero[T any]() T { var z T; return z }
func IsZero[T comparable](v T) bool { var z T; return v == z }

type S struct {
	A int
	B string
	C *int
}

func main() {
	fmt.Printf("%v|%q|%v|%v|%v|%v|%v\n", Zero[int](), Zero[string](), Zero[*int](), Zero[[]int]() == nil, Zero[map[string]int]() == nil, Zero[S](), Zero[[2]bool]())
	fmt.Println(Zero[error]() == nil, Zero[any]() == nil, Zero[func()]() == nil, Zero[chan int]() == nil)
	fmt.Println(IsZero(0), IsZero(""), IsZero(S{}), IsZero[any](nil), IsZero[any](0), IsZero(1.0))
	fmt.Printf("%T|%T|%T\n", Zero[any](), Zero[S](), Zero[[]string]())
	fmt.Printf("%+v %#v\n", Zero[S](), Zero[S]())
	fmt.Println(len(Zero[[]int]()), len(Zero[map[int]int]()), len(Zero[string]()))
}
