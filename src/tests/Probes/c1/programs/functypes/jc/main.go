package main

import (
	"fmt"
	"reflect"
)

type F func()

func (f F) N() bool { return f == nil }

type I interface{ N() bool }

func main() {
	fmt.Println(new(F).N())
	fmt.Println(reflect.New(reflect.TypeFor[F]()).Interface().(I).N())
}
