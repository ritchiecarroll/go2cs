package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{ v T }

func (b Box[T]) Get() int { return 1 }

func main() {
	var g Getter = Box[func()]{}
	var h Getter = Box[func() int]{}
	var k Getter = Box[func(int) string]{}
	fmt.Println(g.Get(), h.Get(), k.Get())
}
