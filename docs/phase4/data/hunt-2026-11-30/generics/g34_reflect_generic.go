package main

import (
	"fmt"
	"reflect"
)

type Box[T any] struct {
	V T
	n int
}

func (b Box[T]) Get() T { return b.V }

func Name[T any]() string {
	var z T
	return reflect.TypeOf(&z).Elem().String()
}

func main() {
	t := reflect.TypeOf(Box[string]{})
	fmt.Println(t.Name(), t.Kind(), t.NumField(), t.Field(0).Type, t.NumMethod())
	fmt.Println(Name[int](), Name[[]Box[int]](), Name[map[string]float32]())
	v := reflect.ValueOf(Box[int]{7, 1})
	fmt.Println(v.Field(0).Int(), v.Method(0).Call(nil)[0].Int())
	fmt.Println(reflect.TypeOf(Box[int]{}) == reflect.TypeOf(Box[int]{}), reflect.TypeOf(Box[int]{}) == reflect.TypeOf(Box[int8]{}))
}
