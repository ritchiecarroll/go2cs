package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type S struct {
	N [][][2]int
	M map[string][][3]int
}

func show(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func gen[T any](v T) { err := json.Unmarshal([]byte(`[[1,2]]`), &v); fmt.Println("gen", v, err) }
func genp[T any](v []T) { err := json.Unmarshal([]byte(`[[1,2]]`), &v); fmt.Println("genp", v, err) }

func main() {
	n := [][][2]int{{{1, 2}}}
	show("set", func() { m := [][][2]int{{{5, 6}}}; reflect.ValueOf(&n).Elem().Set(reflect.ValueOf(m)); fmt.Println("set", n) })
	show("setvar", func() { var v [][][2]int; m := [][][2]int{{{5, 6}}}; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf(m)); fmt.Println("setvar", v, reflect.TypeOf(&v).Elem() == reflect.TypeOf(m)) })
	show("assignable", func() { fmt.Println("assignable", reflect.TypeOf(n).AssignableTo(reflect.TypeOf(&n).Elem()), reflect.TypeOf(&n).Elem().AssignableTo(reflect.TypeOf(n))) })
	show("append", func() { e := reflect.ValueOf(&n).Elem(); e.Set(reflect.Append(e, reflect.ValueOf([][2]int{{7, 8}}))); fmt.Println("append", n) })
	show("deepptr", func() { var a, b [][][2]int; json.Unmarshal([]byte(`[[[1,2]]]`), &a); b = [][][2]int{{{1, 2}}}; fmt.Println("deepptr", reflect.DeepEqual(a, b), reflect.DeepEqual(&a, &b)) })
	show("iface", func() { v := reflect.ValueOf(&n).Elem().Interface().([][][2]int); fmt.Println("iface", v) })
	show("field N", func() { var s S; err := json.Unmarshal([]byte(`{"N":[[[1,2]]]}`), &s); fmt.Println("field N", s, err) })
	show("field M", func() { var s S; err := json.Unmarshal([]byte(`{"M":{"k":[[1,2,3]]}}`), &s); fmt.Println("field M", s, err) })
	show("field &N", func() { var s S; err := json.Unmarshal([]byte(`[[[1,2]]]`), &s.N); fmt.Println("field &N", s, err) })
	show("gen", func() { gen[[][2]int](nil) })
	show("genp", func() { genp[[2]int](nil) })
	show("mapmap", func() { m := map[string]map[string][2]int(nil); err := json.Unmarshal([]byte(`{"a":{"b":[1,2]}}`), &m); fmt.Println("mapmap", m, err) })
	show("ifacefield", func() { var x any = &struct{ A [][2]int }{}; err := json.Unmarshal([]byte(`{"A":[[1,2]]}`), x); fmt.Println("ifacefield", x, err) })
	show("chan", func() { var c chan [4]int; fmt.Println("chan", reflect.TypeOf(&c).Elem().Elem().Len(), reflect.TypeOf(&c).Elem() == reflect.TypeOf(c)); d := make(chan [4]int, 1); fmt.Println(reflect.TypeOf(&d).Elem() == reflect.TypeOf(d)) })
	show("mapsliceptr", func() { m := map[int][][2]int{1: {{1, 2}}}; fmt.Println("mapsliceptr", reflect.TypeOf(&m).Elem() == reflect.TypeOf(m), reflect.TypeOf(m).Elem() == reflect.TypeOf([][2]int{})) })
	show("makemap", func() { m := map[int][][2]int{}; r := reflect.MakeMap(reflect.TypeOf(m)); fmt.Println("makemap", r.Type() == reflect.TypeOf(m), reflect.DeepEqual(r.Interface(), m)) })
	show("ptrptr", func() { p := &n; q := &p; fmt.Println("ptrptr", reflect.TypeOf(q).Elem() == reflect.TypeOf(p)); x := [][2]int(nil); px := &x; ppx := &px; err := json.Unmarshal([]byte(`[[1,2]]`), ppx); fmt.Println(x, err, reflect.TypeOf(ppx).Elem() == reflect.TypeOf(px)) })
	show("makeslice", func() { fmt.Println("makeslice", reflect.MakeSlice(reflect.TypeOf([][2]int(nil)), 2, 2)) })
}
