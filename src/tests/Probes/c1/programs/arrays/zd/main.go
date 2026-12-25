package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// Values of defined array types that have an empty level, alone and in everything that can hold one.
type D [0][2]int
type E [2][0][3]string
type F [0][0]int
type A D
type G[T any] [0][2]T
type H struct {
	D D
	E E
	N int
}

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "PANIC", e)
		}
	}()
	fmt.Println(n, f())
}

func all[T comparable](n string) {
	var v T
	try(n+" fmt", func() any { return fmt.Sprintf("%T %v %+v %#v", v, v, v, v) })
	try(n+" type", func() any { t := reflect.TypeOf(v); return fmt.Sprint(t, t.Size(), t == reflect.TypeFor[T]()) })
	try(n+" deep", func() any { return reflect.DeepEqual(v, *new(T)) })
	try(n+" any", func() any { _, ok := any(v).(T); return fmt.Sprint(ok, any(v) == any(*new(T)), map[any]int{v: 1}[v]) })
	try(n+" in", func() any { return fmt.Sprintf("%v %v %v %T", []T{v}, [1]T{v}, map[string]T{"k": v}, &v) })
	try(n+" elem", func() any { return reflect.TypeOf([]T{v}).Elem() == reflect.TypeOf(v) })
	try(n+" new", func() any { return reflect.New(reflect.TypeOf(v)).Elem().Interface() == any(v) })
	try(n+" json", func() any { b, err := json.Marshal(v); return fmt.Sprint(string(b), err) })
}

func main() {
	all[D]("D")
	all[E]("E")
	all[F]("F")
	all[A]("A")
	all[G[int]]("G")
	all[H]("H")
	for _, v := range []any{D{}, E{}, F{}, A{}} {
		try("len", func() any {
			return fmt.Sprint(reflect.TypeOf(v).Len(), reflect.TypeOf(v).Elem().Len(), reflect.ValueOf(v).Len())
		})
	}
}
