package main

import "fmt"

type point struct{ X, Y int }

func f[T ~struct{ X, Y int }](v T) int { return point(v).X }

func main() { fmt.Println(f(point{1, 2})) }
