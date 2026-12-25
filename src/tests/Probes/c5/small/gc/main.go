package main

import "fmt"

type Text struct{ T string }
type Pair[E any] struct {
	Held E
	Text
}
type C chan int
type D chan int

func main() {
	fmt.Println(Pair[int]{Held: 1, Text: Text{"a"}}.T)
	c := make(C, 1)
	c <- 1
	fmt.Println(len(D((chan int)(c))))
}
