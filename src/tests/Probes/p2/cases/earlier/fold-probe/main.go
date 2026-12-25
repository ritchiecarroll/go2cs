package main

import (
	"fmt"
	"reflect"
)

type M map[[2]int32]bool
type PM *map[[2]int32]bool

func try(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "refused")
		}
	}()
	fmt.Println(tag, f())
}

func main() {
	var m map[[2]int32]bool
	try("a1 &nilmap", func() any { return reflect.TypeOf(&m).Elem().Key().Len() })
	q := new(map[[2]int32]bool)
	try("a2 new(map)", func() any { return reflect.TypeOf(q).Elem().Key().Len() })
	try("a3 TypeFor[*M]", func() any { return reflect.TypeFor[*M]().Elem().Key().Len() })
	try("a4 TypeFor[M]", func() any { return reflect.TypeFor[M]().Key().Len() })
	var pm PM
	try("a5 PM nil", func() any { return reflect.TypeOf(pm).Elem().Key().Len() })
	var dm M
	try("a6 TypeOf(&dm)", func() any { return reflect.TypeOf(&dm).Elem().Key().Len() })
	dm2 := M{}
	try("a7 TypeOf(M{})", func() any { return reflect.TypeOf(dm2).Key().Len() })
	m2 := map[[2]int32]bool{}
	try("a8 &livemap", func() any { return reflect.TypeOf(&m2).Elem().Key().Len() })
}
