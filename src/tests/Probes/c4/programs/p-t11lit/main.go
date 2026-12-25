package main

import "fmt"

func f[T ~struct{ X, Y int }]() T { return T{X: 5} }

func main() { fmt.Println(f[struct{ X, Y int }]()) }
