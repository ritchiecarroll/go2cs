package main

import "fmt"

type Named interface{ Message() string }
type Messager = interface{ Message() string }

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }

type word string

func (w word) Message() string { return "word " + string(w) }

func one[T Messager](item T) string { return item.Message() }

func oneNamed[T Named](item T) string { return item.Message() }

func oneInline[T interface{ Message() string }](item T) string { return item.Message() }

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func main() {
	a := &note{"a"}
	fmt.Println(oneNamed(a), oneInline(a), one(word("w")), each(word("w")))
	fmt.Println(one(a))
}
