package main

import (
	"fmt"
	"reflect"
)

type T struct{ n int }

func (t *T) M() { fmt.Println("M", t.n, recover()) }

func helper() any { return recover() }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "outer", recover()) }()
	func() {
		defer f()
		panic(name)
	}()
	fmt.Println(name, "went on")
}

func main() {
	void := reflect.TypeOf(func() {})
	try("direct", reflect.MakeFunc(void, func([]reflect.Value) []reflect.Value {
		fmt.Println("direct got", recover())
		return nil
	}).Interface().(func()))
	try("helper", reflect.MakeFunc(void, func([]reflect.Value) []reflect.Value {
		fmt.Println("helper got", helper())
		return nil
	}).Interface().(func()))
	try("literal", reflect.MakeFunc(void, func([]reflect.Value) []reflect.Value {
		func() { fmt.Println("literal got", recover()) }()
		return nil
	}).Interface().(func()))

	t := &T{3}
	try("type method", func() {})
	func() {
		defer func() { fmt.Println("type method outer", recover()) }()
		defer reflect.TypeOf(t).Method(0).Func.Interface().(func(*T))(t)
		panic("type method")
	}()
	try("value method", reflect.ValueOf(t).Method(0).Interface().(func()))
	try("method value", t.M)
}
