package main

import "fmt"

type Named interface{ Message() string }
type Messager = interface{ Message() string }
type Via = Named

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }

func eachN[T Named](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func eachV[T Via](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func eachI[T interface{ Message() string }](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func each[T Messager](items ...T) (out string) {
	for _, item := range items {
		out += item.Message() + ";"
	}
	return out
}

func main() {
	fmt.Println(eachN(&note{"a"}), eachV(&note{"a"}), eachI(&note{"a"}), each(&note{"a"}))
}
