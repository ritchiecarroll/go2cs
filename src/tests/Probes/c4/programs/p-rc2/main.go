package main

import (
	"fmt"
	"reflect"
)

type T struct{ name string }

func (t *T) M()  { fmt.Println("pointer method", t.name, "recovered:", recover()) }

type V struct{ name string }

func (v V) M() { fmt.Println("value method", v.name, "recovered:", recover()) }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "left over:", recover()) }()
	f()
}

func main() {
	for i := 0; i < 3; i++ {
		try("type's method", func() {
			x := &T{"t"}
			defer reflect.TypeOf(x).Method(0).Func.Interface().(func(*T))(x)
			panic("p1")
		})
		try("type's method, value", func() {
			x := V{"v"}
			defer reflect.TypeOf(x).Method(0).Func.Interface().(func(V))(x)
			panic("p2")
		})
		try("type's method, promoted to the pointer", func() {
			x := &V{"v"}
			defer reflect.TypeOf(x).Method(0).Func.Interface().(func(*V))(x)
			panic("p3")
		})
		try("value's method", func() {
			defer reflect.ValueOf(&T{"t"}).Method(0).Interface().(func())()
			panic("p4")
		})
	}
}
