package main

import "fmt"

type age int

func (a age) Less(b age) bool { return a < b }

func (o Ord[T]) Above(t T) bool { return t.Less(o.v) }

type Ord[T interface{ Less(T) bool }] struct{ v T }

func main() {
	o := Ord[age]{v: 3}
	o.Set(4)
	fmt.Println(o.Below(5), o.Below(2), o.Above(1))
}
