package main

import "fmt"

type outer struct{ v int }

func empty[A ~[2]outer](v int) int { a := A{}; a[1].v = v; return a[1].v }

func main() { fmt.Println("empty:", empty[[2]outer](1)) }
