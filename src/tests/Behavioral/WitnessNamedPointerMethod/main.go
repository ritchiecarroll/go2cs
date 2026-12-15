package main

import (
	"fmt"

	"WitnessNamedPointerMethod/lib"
)

type item struct{ n string }

func (i *item) Mark() string {
	i.n += "!"
	return i.n
}

type count struct{ c int }

func (c *count) Mark() string {
	c.c++
	return fmt.Sprint(c.c)
}

func main() {
	xs := []item{{"a"}, {"b"}}
	fmt.Println(lib.Values(xs))
	fmt.Println(lib.Marks(xs))
	fmt.Println(lib.First(xs))
	fmt.Println(xs)

	cs := []count{{1}, {5}}
	fmt.Println(lib.Values[count](cs), lib.Marks(cs), cs)
}
