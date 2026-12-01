package main

import "fmt"

type Pair[A, B any] struct {
	First  A
	Second B
}

type Same[T any] = Pair[T, T]
type StrPair[T any] = Pair[string, T]
type Fn[T any] = func(T) T
type Ch[T any] = chan T
type Arr[T any] = [3]T

func Twice[T any](f Fn[T], v T) T { return f(f(v)) }

func main() {
	s := Same[int]{1, 2}
	var p Pair[int, int] = s
	fmt.Printf("%v %T\n", p, s)
	sp := StrPair[bool]{"x", true}
	fmt.Printf("%+v %T\n", sp, sp)
	fmt.Println(Twice(func(i int) int { return i * 3 }, 2))
	c := make(Ch[string], 1)
	c <- "hi"
	fmt.Println(<-c, len(c))
	var a Arr[int]
	b := a
	b[0] = 5
	fmt.Println(a, b, len(a))
}
