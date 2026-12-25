package main

import "fmt"

type Text struct{ T string }

type Pair[T any] struct {
	Held T
	Text
}

func main() {
	p := Pair[int]{Held: 1, Text: Text{T: "text"}}
	fmt.Println(p.Held, p.T, p.Text.T)
}
