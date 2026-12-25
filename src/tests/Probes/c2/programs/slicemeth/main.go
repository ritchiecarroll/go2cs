package main

import "fmt"

type Item struct{ N int }

func (i *Item) Add() { i.N++ }

func each[S ~[]Item](s S) {
	s[0].Add()
	p := &s[1]
	p.Add()
}

func main() {
	c := []Item{{1}, {2}}
	each(c)
	fmt.Println(c)
}
