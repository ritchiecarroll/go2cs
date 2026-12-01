package main

import (
	"fmt"
	"reflect"
)

type Box[T any] struct {
	V   T
	Ptr *T
}

func main() {
	t := reflect.TypeOf(Box[int]{})
	fmt.Println(t.Name(), t.Kind(), t.NumField(), t.Field(0).Type, t.Field(1).Type)
	fmt.Println(reflect.TypeOf(Box[string]{}) == reflect.TypeOf(Box[string]{}), reflect.TypeOf(Box[string]{}) == t)
	fmt.Println(reflect.ValueOf(Box[float64]{V: 2.5}).Field(0).Float())
}
