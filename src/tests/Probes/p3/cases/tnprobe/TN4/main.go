package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Setter[T any] interface {
	*T
	Set(string)
}

type Rec[record any, PT Setter[record]] struct{ v record }

func (r *Rec[record, PT]) Put(s string) { PT(&r.v).Set(s) }

type Uni[union any, P interface {
	*union
	Set(string)
}] struct{ v union }

func main() {
	var r Rec[Label, *Label]
	r.Put("x")
	var u Uni[Label, *Label]
	fmt.Printf("%T %v\n%T\n", r, r, u)
}
