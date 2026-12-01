package main

import "fmt"

type List[T any] struct{ items []T }

func (l *List[T]) Add(v T)  { l.items = append(l.items, v) }
func (l List[T]) Len() int  { return len(l.items) }

type IntList = List[int]

func Build() IntList {
	var l IntList
	l.Add(1)
	l.Add(2)
	return l
}

func main() {
	l := Build()
	fmt.Println(l.Len(), l.items)
	fmt.Printf("%T\n", l)
	var p *IntList = &l
	p.Add(3)
	fmt.Println(p.Len())
}
