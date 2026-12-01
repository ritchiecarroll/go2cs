package main

import "fmt"

type Counter[T comparable] struct {
	seen map[T]int
}

func (c *Counter[T]) Add(v T) int {
	if c.seen == nil {
		c.seen = map[T]int{}
	}
	c.seen[v]++
	return c.seen[v]
}

type Words struct {
	*Counter[string]
	name string
}

type Ints struct {
	Counter[int]
}

func main() {
	w := Words{&Counter[string]{}, "w"}
	w.Add("a")
	w2 := w
	w2.Add("a")
	fmt.Println(w.Add("a"), w.seen["a"])
	var i Ints
	i.Add(1)
	j := i
	j.Add(1)
	fmt.Println(i.Add(1), j.seen[1])
	k := Ints{}
	k2 := k
	k2.Add(5)
	fmt.Println(k.seen == nil, len(k2.seen))
}
