package main

import (
	"fmt"
)

type B[T any] struct{ c chan T }

func (b *B[T]) M() int { b.c <- *new(T); return 1 }

type D struct{ B[int] }

func main() {
	d := &D{B[int]{make(chan int, 1)}}
	go d.M()
	fmt.Println(<-d.c)
}
