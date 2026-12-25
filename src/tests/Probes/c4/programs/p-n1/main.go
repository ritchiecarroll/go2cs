package main

import "fmt"

type Action int

const (
	Create Action = iota
	Delete
)

func run(f func()) { f() }

func main() {
	run(func() { fmt.Println("hi", Delete) })
}
