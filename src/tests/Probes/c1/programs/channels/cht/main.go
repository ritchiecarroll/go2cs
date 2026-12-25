package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) Recv(c <-chan int) bool { return c == nil }
func recv(c <-chan int) bool     { return c == nil }

type I interface{ Recv(<-chan int) bool }

func main() {
	fmt.Println(reflect.TypeOf(recv), reflect.TypeOf(func(c <-chan int) bool { return c == nil }), reflect.TypeOf(T{}.Recv), reflect.TypeOf(T.Recv))
	var i I = T{}
	fmt.Println(reflect.ValueOf(T{}).Method(0).Type(), reflect.TypeOf(T{}).Method(0).Type, reflect.TypeFor[I]().Method(0).Type, reflect.ValueOf(&i).Elem().Method(0).Type())
}
