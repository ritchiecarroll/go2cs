package main

import "fmt"

type leaf struct{ n int }

func (l *leaf) Add() { l.n++ }

type mid struct{ leaf }
type near struct {
	*leaf
	mid
}
type T struct{ *near }

func main() {
	t := T{&near{leaf: &leaf{}}}
	var a interface{ Add() } = t
	a.Add()
	fmt.Println(t.near.leaf.n, t.mid.leaf.n)
}
