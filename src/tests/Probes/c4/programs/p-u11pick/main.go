package main

import (
	"fmt"
	"reflect"
	"u11pick/lib"
)

func main() {
	f := lib.Pick[int, struct{ A int }]
	g := lib.Pick[int, struct{ A int }]
	fmt.Println(reflect.ValueOf(f).Pointer() == lib.Ptr(), reflect.ValueOf(f).Pointer() == reflect.ValueOf(g).Pointer(), f(1, struct{ A int }{2}))
}
