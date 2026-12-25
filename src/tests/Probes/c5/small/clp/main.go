package main

import "fmt"

type Text struct{ T string }
type Pair[T any] struct {
	Held T
	Text
}

func main() { fmt.Println(Pair[int]{Held: 1, Text: Text{"a"}}.T) }
