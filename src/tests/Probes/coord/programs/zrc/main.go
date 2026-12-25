package main

import (
	"fmt"
	"reflect"

	"example.com/zrc/lib"
)

type oneInt struct{ N int }
type overOneInt oneInt
type arr [2]int
type arr2 arr

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func conv(v any, t reflect.Type) func() any {
	return func() any {
		fmt.Println("  can", reflect.ValueOf(v).CanConvert(t))
		return reflect.ValueOf(v).Convert(t).Interface()
	}
}

func set(dst reflect.Type, v any) func() any {
	return func() any {
		p := reflect.New(dst).Elem()
		p.Set(reflect.ValueOf(v))
		return p.Interface()
	}
}

func main() {
	try("over to lib", conv(overOneInt{5}, reflect.TypeOf(lib.One{})))
	try("lib to over", conv(lib.One{6}, reflect.TypeOf(overOneInt{})))
	try("one to lib", conv(oneInt{5}, reflect.TypeOf(lib.One{})))
	try("over to one", conv(overOneInt{5}, reflect.TypeOf(oneInt{})))
	try("set unnamed", set(reflect.TypeOf(overOneInt{}), struct{ N int }{6}))
	try("set to unnamed", set(reflect.TypeOf(struct{ N int }{}), overOneInt{7}))
	try("set one unnamed", set(reflect.TypeOf(oneInt{}), struct{ N int }{6}))
	try("arr2 from array", set(reflect.TypeOf(arr2{}), [2]int{1, 2}))
	try("array from arr2", set(reflect.TypeOf([2]int{}), arr2{1, 2}))
	try("slice to array", conv([]int{1, 2}, reflect.TypeOf([2]int{})))
	try("slice to other array", conv([]int{1}, reflect.TypeOf([1]oneInt{})))
	try("strings to array", conv([]string{"a", "b"}, reflect.TypeOf([2]int{})))
	fmt.Println("end")
}
