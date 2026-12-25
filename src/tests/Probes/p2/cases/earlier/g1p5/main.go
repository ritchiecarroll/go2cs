package main

import "fmt"

func gen[T ~[2]int](t T) any { x := any(t); t[0] = 9; return x }

func main() { fmt.Println(gen([2]int{1, 2})) }
