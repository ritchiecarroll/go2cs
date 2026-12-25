package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type S struct {
	A [0][2]int
	B int
}

type G[T any] struct {
	_ [0]T
	V T
}

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "PANIC", e)
		}
	}()
	fmt.Println(n, f())
}

func js(x any) any { b, err := json.Marshal(x); return fmt.Sprint(string(b), err) }

func size[T any]() any { var v [0]T; return reflect.TypeOf(v).Len() }

func main() {
	a := [0][2]int{}
	try("println", func() any { return a })
	try("v", func() any { return fmt.Sprintf("%v %+v %d", a, a, a) })
	try("sharp", func() any { return fmt.Sprintf("%#v", a) })
	try("T", func() any { return fmt.Sprintf("%T", a) })
	try("struct", func() any { return fmt.Sprintf("%v %+v", S{B: 1}, S{B: 1}) })
	try("struct#", func() any { return fmt.Sprintf("%#v", S{B: 1}) })
	try("generic", func() any { return fmt.Sprintf("%v %+v", G[[2]int]{V: [2]int{1, 2}}, G[int]{V: 1}) })
	try("json", func() any { return js(a) })
	try("jsonS", func() any { return js(S{B: 1}) })
	try("unjson", func() any { var s S; err := json.Unmarshal([]byte(`{"A":[],"B":2}`), &s); return fmt.Sprint(s, err) })
	try("deep", func() any { return reflect.DeepEqual(a, [0][2]int{}) })
	try("deepS", func() any { return reflect.DeepEqual(S{B: 1}, S{B: 1}) })
	try("eq", func() any { return any(a) == any([0][2]int{}) })
	try("eqS", func() any { return any(S{B: 1}) == any(S{B: 1}) })
	try("map", func() any { return map[any]int{a: 1}[[0][2]int{}] })
	try("len", func() any { return reflect.TypeOf(a).Len() })
	try("vlen", func() any { return reflect.ValueOf(a).Len() })
	try("elem", func() any { return reflect.TypeOf(a).Elem().Len() })
	try("size", func() any { return reflect.TypeOf(a).Size() })
	try("fieldlen", func() any { return reflect.TypeOf(S{}).Field(0).Type.Len() })
	try("vfieldlen", func() any { return reflect.ValueOf(S{}).Field(0).Len() })
	try("sizeS", func() any { return reflect.TypeOf(S{}).Size() })
	try("sizeG", func() any { return reflect.TypeOf(G[[2]int]{}).Size() })
	try("generic len", func() any { return size[[2]int]() })
	try("inner", func() any { return fmt.Sprint([2][0][3]int{}, reflect.TypeOf([2][0][3]int{}).Len()) })
	try("zero", func() any { return reflect.Zero(reflect.TypeOf(a)).Len() })
	try("new", func() any { return reflect.New(reflect.TypeOf(a)).Elem().Len() })
	try("assert", func() any { _, ok := any(a).([0][2]int); _, no := any(a).([0][3]int); return fmt.Sprint(ok, no) })
}
