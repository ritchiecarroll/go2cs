package main

import "fmt"

// A type parameter of a generic function or type may be the blank identifier.

// A blank type parameter beside a named one, and a blank value parameter.
func first[_ any, T any](_ int, v T) T { return v }

// Every type parameter blank.
func pair[_, _ any]() string { return "pair" }

// A generic struct whose type parameter is blank; its method names its own.
type Tag[_ any] struct{ name string }

func (t Tag[X]) Name() string { return t.name }

// A generic function type whose type parameter is blank.
type Fn[_ any] func(int) int

func main() {
	fmt.Println(first[bool](1, "v"), pair[int, string]())
	fmt.Println(Tag[int]{"tag"}.Name(), Tag[string]{"other"}.Name())
	var f Fn[string] = func(i int) int { return i + 1 }
	fmt.Println(f(1))
}
