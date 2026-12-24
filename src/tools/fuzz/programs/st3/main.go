package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type E [3]int
type E2 E
type F2 [2]E2
type W struct {
	X []E2
	Y E2
	Z map[E2]E2
}

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	f()
}

func main() {
	try("len", func() { fmt.Println(reflect.TypeFor[E2]().Len(), reflect.TypeFor[E]().Len()) })
	try("size", func() {
		fmt.Println(reflect.TypeFor[E2]().Size(), reflect.TypeFor[F2]().Size(), reflect.TypeFor[W]().Size(), unsafe.Sizeof(W{}))
	})
	try("elem", func() { fmt.Println(reflect.TypeOf([]E2{}).Elem().Len(), reflect.TypeFor[F2]().Elem().Len()) })
	try("zero", func() { fmt.Printf("%#v\n", reflect.Zero(reflect.TypeFor[E2]())) })
	try("new", func() { fmt.Printf("%#v\n", reflect.New(reflect.TypeFor[E2]()).Elem()) })
	try("ptr", func() { fmt.Println(reflect.TypeOf((*E2)(nil)).Elem().Len()) })
	try("make", func() { fmt.Println(reflect.MakeSlice(reflect.TypeOf([]E2(nil)), 1, 1)) })
	try("mapkey", func() {
		fmt.Println(reflect.TypeFor[map[E2]E2]().Key().Len(), reflect.TypeFor[map[E2]E2]().Elem().Len())
	})
	try("fields", func() {
		fmt.Println(reflect.TypeFor[W]().Field(0).Type.Elem().Len(), reflect.TypeFor[W]().Field(1).Type.Len())
	})
	try("same", func() {
		fmt.Println(reflect.TypeOf([]E2{}) == reflect.TypeFor[[]E2](), reflect.TypeOf([][2]E2{}) == reflect.TypeFor[[][2]E2](), reflect.TypeOf(map[int]E2{}) == reflect.TypeFor[map[int]E2]())
	})
}
