package main

import (
	"fmt"
	"reflect"
	"sync"
)

func handler(args []reflect.Value) []reflect.Value {
	fmt.Println("handler", recover(), len(args))
	return nil
}
func withInt(args []reflect.Value) []reflect.Value {
	fmt.Println("withInt", recover(), args[0].Int())
	return []reflect.Value{args[0]}
}

type H struct{ n int }

func (h H) do(args []reflect.Value) []reflect.Value {
	fmt.Println("do", recover(), h.n)
	return nil
}
func onceF() { fmt.Println("onceF", recover()) }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "went on:", r)
		}
	}()
	f()
}
func main() {
	run("named", func() {
		f := reflect.MakeFunc(reflect.TypeOf((func())(nil)), handler).Interface().(func())
		defer f()
		panic(1)
	})
	run("literal", func() {
		f := reflect.MakeFunc(reflect.TypeOf((func())(nil)), func([]reflect.Value) []reflect.Value {
			fmt.Println("lit", recover())
			return nil
		}).Interface().(func())
		defer f()
		panic(2)
	})
	run("args", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func(int) int { return 0 }), withInt).Interface().(func(int) int)
		defer f(7)
		panic(3)
	})
	run("method", func() {
		f := reflect.MakeFunc(reflect.TypeOf((func())(nil)), H{4}.do).Interface().(func())
		defer f()
		panic(4)
	})
	run("var", func() {
		var f func()
		reflect.ValueOf(&f).Elem().Set(reflect.MakeFunc(reflect.TypeOf(f), handler))
		defer f()
		panic(5)
	})
	run("once", func() {
		f := sync.OnceFunc(onceF)
		defer f()
		panic(6)
	})
	run("valueof func", func() {
		f := reflect.ValueOf(onceF).Interface().(func())
		defer f()
		panic(7)
	})
	run("convert", func() {
		type F func()
		f := reflect.ValueOf(onceF).Convert(reflect.TypeOf(F(nil))).Interface().(F)
		defer f()
		panic(8)
	})
}
