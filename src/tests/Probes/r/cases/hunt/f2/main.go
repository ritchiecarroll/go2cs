package main

import "fmt"

type item struct{ n int }

func (i item) Name() string { return "item" }
func (i item) Size() int    { return i.n }

func main() {
	o := &output{both: nop, id: 3}
	fmt.Println(o.Name(), o.Size(), o.id)
	var b both = nop
	fmt.Println(b.Size())
}
