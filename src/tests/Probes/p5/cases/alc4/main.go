package main

import "fmt"

type Getter[T any] = interface{ Get() T }

type note struct{ text string }

func (n *note) Get() string { return n.text }

type word string

func (w word) Get() int { return len(w) }

func get[T any, G Getter[T]](g G) T { return g.Get() }

func text[G Getter[string]](g G) string { return g.Get() }

type cell[T any, G Getter[T]] struct{ g G }

func (c cell[T, G]) value() T { return c.g.Get() }

func main() {
	a := &note{"a"}
	fmt.Println(get[string](a), get[int](word("abc")), text(a))
	fmt.Println(cell[string, *note]{a}.value(), cell[int, word]{"four"}.value())
}
