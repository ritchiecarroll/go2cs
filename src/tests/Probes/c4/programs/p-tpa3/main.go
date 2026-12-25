package main

import (
	"fmt"
	"reflect"
)

type GS[T any] [][3]T
type SF []func([2]int)
type MV map[string]map[[2]int]bool

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}
func main() {
	try("gs", func() any { return reflect.TypeFor[GS[int]]().Elem().Len() })
	try("gs name", func() any { return reflect.TypeFor[GS[int]]().Elem().String() })
	try("sf", func() any { return reflect.TypeFor[SF]().Elem().In(0).Len() })
	try("mv", func() any { return reflect.TypeFor[MV]().Elem().Key().Len() })
	var s []map[[2]int]bool
	try("nil", func() any { return reflect.TypeOf(s).String() })
	try("nil len", func() any { return reflect.TypeOf(s).Elem().Key().Len() })
}
