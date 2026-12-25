package main

import (
	"fmt"
	"reflect"
)

type I interface{ M() }
type T1 struct{ n int }
type T2 uintptr
type T3 struct{ a, b int }
type T4 struct{ *T1 }
type T5 struct{ T3 }
type T6 struct{ I }

func (*T1) M() { fmt.Println("T1", recover()) }
func (T2) M()  { fmt.Println("T2", recover()) }
func (T3) M()  { fmt.Println("T3", recover()) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "not recovered:", r)
		}
	}()
	f()
}

func main() {
	for _, i := range []I{&T1{}, T2(1), T3{1, 2}, &T3{1, 2}, T4{&T1{}}, &T4{&T1{}}, T5{T3{1, 2}}, &T5{T3{1, 2}}, T6{T3{}}, &T6{&T1{}}} {
		name := fmt.Sprintf("%T", i)
		try(name+" call", func() { defer i.M(); panic(9) })
		try(name+" value", func() { f := i.M; defer f(); panic(9) })
		try(name+" expr", func() { defer I.M(i); panic(9) })
		try(name+" reflect", func() { f := reflect.ValueOf(i).Method(0).Interface().(func()); defer f(); panic(9) })
		try(name+" reflect call", func() { defer reflect.ValueOf(i).Method(0).Call(nil); panic(9) })
	}
	try("type", func() { f := reflect.TypeOf(&T1{}).Method(0).Func.Interface().(func(*T1)); defer f(&T1{}); panic(9) })
	try("type3", func() { f := reflect.TypeOf(T3{}).Method(0).Func.Interface().(func(T3)); defer f(T3{}); panic(9) })
	try("func", func() { f := func() { fmt.Println("func", recover()) }; defer reflect.ValueOf(f).Call(nil); panic(9) })
	try("makefunc", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func() {}), func([]reflect.Value) []reflect.Value { fmt.Println("mf", recover()); return nil }).Interface().(func())
		defer f()
		panic(9)
	})
	try("nested", func() { defer func() { func() { fmt.Println("nested", recover()) }() }(); panic(9) })
}
