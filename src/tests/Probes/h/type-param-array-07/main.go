package main

import "fmt"

type outer struct{ v int }

type arr [2]outer

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type base struct{ inner inner }
type wouter struct{ base base }
type warr [2]wouter

type wrap[A ~[2]wouter] struct{ arr A }

func empty[A ~[2]outer](v int) int { a := A{}; a[1].v = v; return a[1].v }

func wrapped[A ~[2]wouter]() int {
	var w wrap[A]
	w.arr[1].base.inner.Add(3)
	return w.arr[1].base.inner.v
}

func main() { fmt.Println("empty named:", empty[arr](1)); fmt.Println("wrap named:", wrapped[warr]()) }
