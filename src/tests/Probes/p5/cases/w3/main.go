package main

import (
	"fmt"
	"reflect"
)

type node struct {
	Name string
	A    int
}

func main() {
	a := reflect.ValueOf(reflect.TypeOf(map[string]any(nil))).Pointer()
	b := reflect.ValueOf(reflect.TypeOf(map[string]uint8(nil))).Pointer()
	c := reflect.ValueOf(reflect.TypeOf(map[string]any(nil))).Pointer()
	fmt.Println(a == b, a == c, a != 0)
	n1, n2 := &node{"abcdefgh1", 1}, &node{"abcdefgh2", 2}
	fmt.Println(reflect.ValueOf(n1).Pointer() == reflect.ValueOf(n2).Pointer(), reflect.ValueOf(n1).Pointer() == reflect.ValueOf(n1).Pointer())
	fmt.Println(reflect.ValueOf(reflect.TypeOf(1)).UnsafePointer() == reflect.ValueOf(reflect.TypeOf("")).UnsafePointer())
	m := map[uintptr]int{}
	for i, v := range []any{1, "s", 1.5, []int(nil), []string(nil), node{}, &node{}, struct{}{}, func() {}, make(chan int)} {
		m[reflect.ValueOf(reflect.TypeOf(v)).Pointer()] = i
	}
	fmt.Println(len(m))
	s1, s2 := reflect.ValueOf(reflect.TypeOf(n1)).Kind(), reflect.ValueOf(reflect.TypeOf(n1)).Type()
	fmt.Println(s1, s2)
}
