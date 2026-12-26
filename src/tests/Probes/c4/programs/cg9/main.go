package main

import (
	"fmt"
	"reflect"
)

func toAny[T any](v T) any { return v }

func none() <-chan int { return nil }

func main() {
	fmt.Println(reflect.DeepEqual(toAny(none()), none()))
	fmt.Println(reflect.TypeOf(toAny(none())) == reflect.TypeOf(none()))

	var nothing <-chan int
	fmt.Println(reflect.DeepEqual(toAny(none()), nothing))
	fmt.Println(reflect.TypeOf(toAny(none())) == reflect.TypeOf(nothing))

	fmt.Println(toAny(none()) == any(none()), toAny(none()) == any(nothing))
	fmt.Println(reflect.ValueOf(toAny(none())).IsNil())
}
