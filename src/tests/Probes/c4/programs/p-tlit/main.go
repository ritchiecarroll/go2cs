package main

import "fmt"

type pt struct{ X, Y int }

func mk[T ~struct{ X, Y int }]() (T, T) { return T{X: 5}, T{1, 2} }

func main() { fmt.Println(mk[pt]()) }
