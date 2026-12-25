package main

import "fmt"

type Text struct{ T string }

type Pair[E any] struct {
	Held E
	Text
}

func main() {
	p := Pair[int]{Held: 1, Text: Text{T: "text"}}
	fmt.Println(p.Held, p.T, p.Text.T)
}
