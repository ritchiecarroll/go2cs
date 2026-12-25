package main

import (
	"fmt"
	"reflect"
)

func give() <-chan int { return nil }

func try(n string, t reflect.Type) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic:", e)
		}
	}()
	c := (<-chan int)(make(chan int, 3))
	f := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(c)} })
	fmt.Println(n, t, f.Call(nil)[0].Cap())
}

func main() {
	var f func() <-chan int
	try("declared", reflect.TypeOf(give))
	try("literal", reflect.TypeOf(func() <-chan int { return nil }))
	try("nil", reflect.TypeOf(f))
	try("pointer", reflect.TypeOf(&f).Elem())
}
