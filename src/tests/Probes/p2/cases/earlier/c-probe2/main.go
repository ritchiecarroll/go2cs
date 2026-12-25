package main

import (
	"fmt"
	"reflect"
)

type NS [][4]int
type PS []*[4]int

func try(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "PANIC")
		}
	}()
	fmt.Println(tag, f())
}

func main() {
	ns := NS{{}}
	try("d1 named slice of arrays NS{{}}", func() any { return reflect.TypeOf(ns).Elem().Len() })
	var nse NS = NS{}
	try("d2 named empty NS{}", func() any { return reflect.TypeOf(nse).Elem().Len() })
	ps := PS{nil}
	try("d3 PS{nil}", func() any { return reflect.TypeOf(ps).Elem().Elem().Len() })
	arr := [2]*[4]int{}
	try("d4 array of ptr TypeOf.Elem.Elem", func() any { return reflect.TypeOf(arr).Elem().Elem().Len() })
	mk := make([]*[4]int, 0, 4)
	mk = append(mk, nil)
	try("d5 append within cap", func() any { return reflect.TypeOf(mk).Elem().Elem().Len() })
	ap := append([]*[4]int{}, nil)
	try("d6 append past cap", func() any { return reflect.TypeOf(ap).Elem().Elem().Len() })
	ap2 := append([][4]int{}, [4]int{})
	try("d7 control append [][4]int", func() any { return reflect.TypeOf(ap2).Elem().Len() })
	var e [][4]int
	e = append(e[:0:0], [4]int{})
	try("d8 control append onto nil [][4]int", func() any { return reflect.TypeOf(e).Elem().Len() })
}
