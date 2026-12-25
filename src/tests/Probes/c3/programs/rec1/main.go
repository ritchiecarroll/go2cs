package main

import (
	"fmt"
	"reflect"
)

type T1 struct{ n int }

func (t *T1) M() { fmt.Println("T1.M", recover()) }
func (t *T1) N() { helper() }

type T2 uintptr

func (T2) M() { fmt.Println("T2.M", recover()) }

type T3 struct{ a, b string }

func (t T3) M()            { fmt.Println("T3.M", recover(), t.a) }
func (t T3) P(s string) int { fmt.Println("T3.P", recover(), s); return 1 }

type I interface{ M() }

func helper() { fmt.Println("helper", recover()) }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "went on:", r)
		}
	}()
	f()
}

func main() {
	run("ptr", func() {
		f := reflect.TypeOf(&T1{}).Method(0).Func.Interface().(func(*T1))
		defer f(&T1{})
		panic(1)
	})
	run("helper", func() {
		f := reflect.TypeOf(&T1{}).Method(1).Func.Interface().(func(*T1))
		defer f(&T1{})
		panic(2)
	})
	run("num", func() {
		f := reflect.TypeOf(T2(0)).Method(0).Func.Interface().(func(T2))
		defer f(0)
		panic(3)
	})
	run("struct", func() {
		f := reflect.TypeOf(T3{}).Method(0).Func.Interface().(func(T3))
		defer f(T3{a: "a"})
		panic(4)
	})
	run("args", func() {
		f := reflect.TypeOf(T3{}).Method(1).Func.Interface().(func(T3, string) int)
		defer f(T3{a: "a"}, "s")
		panic(5)
	})
	run("value method through pointer", func() {
		f := reflect.TypeOf(&T3{}).Method(0).Func.Interface().(func(*T3))
		defer f(&T3{a: "p"})
		panic(6)
	})
	run("iface", func() {
		m, _ := reflect.TypeOf((*I)(nil)).Elem().MethodByName("M")
		fmt.Println(m.Func.IsValid())
		defer reflect.ValueOf(&T1{}).MethodByName("M").Interface().(func())()
		panic(7)
	})
	run("by name", func() {
		m, _ := reflect.TypeOf(&T1{}).MethodByName("M")
		defer m.Func.Interface().(func(*T1))(&T1{})
		panic(8)
	})
	run("not deferred", func() {
		f := reflect.TypeOf(&T1{}).Method(0).Func.Interface().(func(*T1))
		defer func() { f(&T1{}) }()
		panic(9)
	})
	run("Call", func() {
		v := reflect.TypeOf(&T1{}).Method(0).Func
		defer v.Call([]reflect.Value{reflect.ValueOf(&T1{})})
		panic(10)
	})
}
