package main

import "fmt"

type outer struct{ v int }

func lit[A ~[2]outer](v int) int { a := A{{v}, {v + 1}}; return a[1].v }

func main() { fmt.Println("lit:", lit[[2]outer](1)) }
