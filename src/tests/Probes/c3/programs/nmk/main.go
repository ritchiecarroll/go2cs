package main

import (
	"fmt"
	"reflect"
)

func try(name string, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	q := new(map[[2]int32]bool)
	try("q", func() int { return reflect.TypeOf(q).Elem().Key().Len() })
	try("new", func() int { return reflect.TypeOf(new(map[[2]int32]bool)).Elem().Key().Len() })
	var m map[[2]int32]bool
	try("&m", func() int { return reflect.TypeOf(&m).Elem().Key().Len() })
	var k map[string][3]int
	try("&k", func() int { return reflect.TypeOf(&k).Elem().Elem().Len() })
	try("new2", func() int { return reflect.TypeOf(new(map[string][3]int)).Elem().Elem().Len() })
	try("new3", func() int { return reflect.TypeOf(new([][][4]int)).Elem().Elem().Elem().Len() })
	var a [2][][3]int
	try("&a", func() int { return reflect.TypeOf(&a).Elem().Elem().Elem().Len() })
	try("a", func() int { return reflect.TypeOf(a).Elem().Elem().Len() })
}
