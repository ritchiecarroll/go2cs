package main

import "fmt"

type Getter[T any] interface{ Get() T }

type cell struct{ v int }

func (c *cell) Get() int { return c.v }

type W struct {
	Getter[int]
	tag string
}

func main() {
	w := W{&cell{4}, "w"}
	fmt.Println(w.Get(), w.tag)
	var g Getter[int] = w
	fmt.Println(g.Get())
}
