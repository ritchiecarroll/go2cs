package main

import "fmt"

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type el struct{ base struct{ inner inner } }

type wrap[A ~[2]el] struct{ arr A }

func run[A ~[2]el]() int {
	var w wrap[A]
	w.arr[1].base.inner.Add(3)
	return w.arr[1].base.inner.v
}

func main() { fmt.Println(run[[2]el]()) }
