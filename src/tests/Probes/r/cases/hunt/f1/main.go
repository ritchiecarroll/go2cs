package main

import "fmt"

type namer interface{ Name() string }

type sizer interface{ Size() int }

type both interface {
	namer
	sizer
}

type item struct{ n int }

func (i item) Name() string { return "item" }
func (i item) Size() int    { return i.n }

var nop = struct {
	namer
	sizer
}{item{1}, item{2}}

type output struct {
	both
	id int
}

func main() {
	o := &output{both: nop, id: 3}
	fmt.Println(o.Name(), o.Size(), o.id)
}
