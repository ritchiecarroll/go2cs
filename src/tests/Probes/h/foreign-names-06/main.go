package main

import "fmt"

// Elem is a type of this package whose name a promoted method shares.
type Elem struct{ v int }

type inner struct{ e Elem }

func (i inner) Elem() Elem { return i.e }

type m1 struct {
	inner
	tag string
}

type d1 m1

func main() {
	var d d1
	d.e = Elem{7}
	d.tag = "t"
	fmt.Println(d.Elem().v, d.tag)
	var m m1
	m.e = Elem{3}
	fmt.Println(m.Elem().v)
}
