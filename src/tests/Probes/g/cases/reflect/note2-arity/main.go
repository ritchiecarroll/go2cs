package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{}

func (Box[T]) Get() int { return 1 }

type Action struct{ n int }

func main() {
	var g Getter = Box[func(string)]{}
	var h Getter = Box[Action]{}
	fmt.Println(g.Get(), h.Get(), Action{1}.n)
}
