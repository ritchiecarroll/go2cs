package main

import (
	"fmt"
	"reflect"
)

type logf func(string, ...any)

func main() {
	f := reflect.MakeFunc(reflect.TypeFor[logf](), func(a []reflect.Value) []reflect.Value {
		fmt.Println(a[0], a[1].Len())
		return nil
	}).Interface().(logf)
	f("x", 1, 2)
}
