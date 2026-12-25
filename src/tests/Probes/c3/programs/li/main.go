package main

import "fmt"

func f[T any]() any { type box[K any] struct{ k K }; return box[int]{1} }
func g[T any]() any { type ptr *int; return ptr(nil) }
func h[T any]() any { type key struct{}; return key{} }

func main() {
	fmt.Printf("%T %v\n", f[int](), f[int]() == f[string]())
	fmt.Printf("%T %v\n", g[int](), g[int]() == g[string]())
	fmt.Printf("%T %v\n", h[int](), h[int]() == h[string]())
}
