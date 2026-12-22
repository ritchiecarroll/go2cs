package main

import "fmt"

type Name string

func same[T comparable](a, b T) bool { return a == b }

func pick[T any](a T) T { return a }

func first[T any](values ...T) T { return values[0] }

func pair[K comparable, V any](k K, v V) string { return fmt.Sprintf("%v=%v %T %T", k, v, k, v) }

// A concatenation of string literals is one string constant, and a type parameter takes it as a Go string.

func main() {
	v := "ab"

	fmt.Println(same(v, "a"+"b"), same("a"+"b", v), same(v, "a"+"c"), same(v, ("a"+"b")))
	fmt.Println(same(v, "ab"), same(v, "a"+v), same("a"+"b", "ab"))
	fmt.Println(pick("a"+"b"), pick("a"+"b"+"c"), first("x"+"y", "z"), first(v, "x"+"y"))
	fmt.Printf("%T %T %T\n", pick("a"+"b"), first("x"+"y", "z"), pick("ab"))
	fmt.Println(pair("k"+"1", 1), pair(1, "v"+"1"))

	// A defined string type in the slot takes the constant at that type.
	n := Name("ab")

	fmt.Println(same(n, "a"+"b"), same("a"+"b", n), same(n, "a"+"c"), same(n, "ab"), same(n, ("a"+"b")+""))
	fmt.Printf("%T %T\n", first(n, "x"+"y"), pick(n+"c"))
	fmt.Println(first(n, "x"+"y"), first("x"+"y", n), pair(n, "v"+"1"))
}
