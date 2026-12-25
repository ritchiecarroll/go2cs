package main

import "fmt"

type Action struct{ N int }

type Box[T any] struct{ V T }

func show(v any) { fmt.Printf("box:%T\n", v) }

func main() {
	show(Box[func()]{})
	show(Box[Action]{})
	var f func() = func() { fmt.Println("called") }
	f()
}
