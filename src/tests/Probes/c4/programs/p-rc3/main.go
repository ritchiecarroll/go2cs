package main

import (
	"fmt"
	"reflect"
)

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

type S struct{ F [][2]int }

func main() {
	try("lit", func() {
		d, s := [][2]int{{1, 1}}, [][3]int{{4, 5, 6}}
		fmt.Println(reflect.Copy(reflect.ValueOf(d), reflect.ValueOf(s)), d)
	})
	try("make", func() {
		d, s := make([][2]int, 2), make([][3]int, 2)
		fmt.Println(reflect.Copy(reflect.ValueOf(d), reflect.ValueOf(s)), d)
	})
	try("append", func() {
		var d [][2]int
		d = append(d, [2]int{1, 1})
		var s [][3]int
		s = append(s, [3]int{4, 5, 6})
		fmt.Println(reflect.Copy(reflect.ValueOf(d), reflect.ValueOf(s)), d)
	})
	try("field", func() {
		d, s := S{F: [][2]int{{1, 1}}}, [][3]int{{4, 5, 6}}
		fmt.Println(reflect.Copy(reflect.ValueOf(d).Field(0), reflect.ValueOf(s)), d)
	})
	try("nested", func() {
		d, s := [][][2]int{{{1, 1}}}, [][][3]int{{{4, 5, 6}}}
		fmt.Println(reflect.Copy(reflect.ValueOf(d), reflect.ValueOf(s)), len(d[0][0]))
	})
	try("array", func() {
		d, s := [1][2]int{{1, 1}}, [][3]int{{4, 5, 6}}
		fmt.Println(reflect.Copy(reflect.ValueOf(&d).Elem(), reflect.ValueOf(s)), d)
	})
}
