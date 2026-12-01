package main

import "fmt"

var A = trace("A", B+1)

func trace(name string, v int) int {
	fmt.Println("init var", name, v)
	return v
}

func init() { fmt.Println("init a.go #1", A, B, C) }

func init() { fmt.Println("init a.go #2") }

func main() {
	fmt.Println("main", A, B, C, D, total)
}
