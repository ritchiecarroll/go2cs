package main

import "fmt"

type I interface{ ~int | ~int64 }
type C interface{ ~complex64 | ~complex128 }

func f[T I]() T { c := T(3); return c }
func g[T C]() T { c := T(3); return c }
func h[T C]() T { c := T(3i); return c }
func k[T C]() T { return T(3) }
func m[T I]() T { return T(3) }

func main() { fmt.Println(f[int](), g[complex64](), h[complex128](), k[complex64](), m[int]()) }
