package main

import "fmt"

func f[A ~[2]T, T any](x, y T) A { return A{x, y} }

func main() { fmt.Println(f[[2]int](1, 2)) }
