package main

import "fmt"

func pair[A ~[2]int](x, y int) A { return A{x, y} }

func main() { fmt.Println(pair[[2]int](1, 2)) }
