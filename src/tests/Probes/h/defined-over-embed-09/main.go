package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

func main() {
	type local base
	var l local
	l.Set(1)
	fmt.Println("call", l.v)
	w1 := func(v int) { l.Set(v) }
	w1(4)
	fmt.Println("func literal", l.v)
	w2 := l.inner.Set
	w2(5)
	fmt.Println("field value", l.v)
}
