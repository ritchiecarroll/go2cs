package main

import "fmt"

type age int

func (a age) Less(b age) bool { return a < b }

type Ord[T interface{ Less(T) bool }] struct{ v T }

func (o Ord[T]) Below(t T) bool { return o.v.Less(t) }

func main() {
	o := Ord[age]{v: 3}
	fmt.Println(o.Below(5), o.Below(2))
}
