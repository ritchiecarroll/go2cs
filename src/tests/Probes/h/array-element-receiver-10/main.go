package main

import "fmt"

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type base struct{ inner inner }
type outer struct{ base base }

type wrap[A ~[2]outer] struct{ arr A }

func wrapped[A ~[2]outer]() int {
	var w wrap[A]
	w.arr[1].base.inner.Add(3)
	return w.arr[1].base.inner.v
}

func main() { fmt.Println("wrap:", wrapped[[2]outer]()) }
