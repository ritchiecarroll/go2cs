package main

import "fmt"

type Messager = interface{ Message() string }

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func main() { fmt.Println(each(&note{"a"})) }
