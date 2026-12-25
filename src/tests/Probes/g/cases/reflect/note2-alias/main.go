package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{}

func (Box[T]) Get() int { return 1 }

type Action = func()

func main() {
	var g Getter = Box[Action]{}
	fmt.Println(g.Get())
}
