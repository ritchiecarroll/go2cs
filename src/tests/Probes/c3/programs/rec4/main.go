package main

import (
	"fmt"
	"reflect"
)

func withInt(args []reflect.Value) []reflect.Value {
	fmt.Println("withInt", recover(), args[0].Int())
	return []reflect.Value{args[0]}
}

func plain(args []reflect.Value) []reflect.Value { fmt.Println("plain", recover()); return nil }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "went on:", r)
		}
	}()
	f()
}
func main() {
	run("args", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func(int) int { return 0 }), withInt).Interface().(func(int) int)
		defer f(7)
		panic(3)
	})
	run("plain", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func() {}), plain).Interface().(func())
		defer f()
		panic(4)
	})
}
