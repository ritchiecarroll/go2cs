package main

import (
	"fmt"
	"reflect"
)

type D struct {
	A []int
	b map[string]int
}
type E [2]int

type S0 struct {
	Über [0]D
	f    map[uint8][]string
}
type S1 struct {
	Zero [0]D
	N    int
}
type S2 struct{ Über [2]D }
type S3 struct{ Zero [0]int }
type S4 struct{ Zero [0]E }
type S5 struct{ Zero [0][0]int }
type S6 struct{ Zero [3][0]D }
type S7 struct {
	_ [0]func()
	N int
}
type S8 struct{ Zero [0]struct{ N int } }

func show(v any) {
	fmt.Printf("%T %#v\n", v, v)
	t := reflect.TypeOf(v)
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Println(" ", f.Name, f.Type, f.Type.Kind())
		if f.Type.Kind() == reflect.Array {
			fmt.Println("   len", f.Type.Len(), f.Type.Elem())
		}
	}
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func main() {
	try("S0", func() { show(S0{}) })
	try("S1", func() { show(S1{}) })
	try("S2", func() { show(S2{}) })
	try("S3", func() { show(S3{}) })
	try("S4", func() { show(S4{}) })
	try("S5", func() { show(S5{}) })
	try("S6", func() { show(S6{}) })
	try("S7", func() { show(S7{}) })
	try("S8", func() { show(S8{}) })
}
