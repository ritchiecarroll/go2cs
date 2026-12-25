package main

import "fmt"

type outer struct{ v int }

func lit[A ~[2]outer](v int) int { var a A; a[0], a[1] = outer{v}, outer{v + 1}; return a[1].v }

func ints[A ~[2]int]() int { var a A; a[0], a[1] = 1, 2; return a[1] }

func empty[A ~[2]outer](v int) int { var a A; a[1].v = v; return a[1].v }

func main() { fmt.Println(lit[[2]outer](1), ints[[2]int](), empty[[2]outer](3)) }
