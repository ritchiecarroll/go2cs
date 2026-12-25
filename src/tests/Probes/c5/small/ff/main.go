package main

import (
	"fmt"
	"reflect"
)

type GS[T any] [][3]T
type SF []func([2]int)
type MV map[string]map[[2]int]bool

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

type session struct{ N int }

func main() {
	try("gs", func() { fmt.Println(reflect.TypeFor[GS[int]]().Elem().Len()) })
	try("sf", func() { fmt.Println(reflect.TypeFor[SF]().Elem().In(0).Len()) })
	try("mv", func() { fmt.Println(reflect.TypeFor[MV]().Elem().Key().Len()) })
	try("val", func() { fmt.Println(reflect.TypeOf(GS[int]{}).Elem().Len()) })
	try("ff", func() { fmt.Println(reflect.TypeFor[func() [3]int]().Out(0).Len()) })
	var s []map[[2]int]bool
	fmt.Println(reflect.TypeOf(s))
	n, v := 1, 2
	fmt.Println(n, v)
}
