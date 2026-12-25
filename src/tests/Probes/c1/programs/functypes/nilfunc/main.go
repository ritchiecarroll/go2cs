package main

import (
	"fmt"
	"reflect"
)

type F func() [2]int

type G func(int) int

type H func([2]int) string

func newF() (r F) { return }

func newG() (r G) { return }

func newH() (r H) { return }

func main() {
	f := F(func() (r [2]int) { return })
	g := G(func(n int) int { return n })
	h := H(func(p [2]int) string { return "h" })
	fmt.Println(reflect.TypeOf(f) == reflect.TypeOf(newF()), reflect.TypeOf(g) == reflect.TypeOf(newG()), reflect.TypeOf(h) == reflect.TypeOf(newH()))
	var x, y F
	fmt.Println(reflect.TypeOf(x) == reflect.TypeOf(y), reflect.TypeOf(x) == reflect.TypeOf(f), reflect.TypeOf(x) == reflect.TypeFor[F](), reflect.TypeOf(f) == reflect.TypeFor[F]())
	fmt.Println(reflect.TypeOf(x), reflect.TypeOf(f), reflect.TypeOf(x).Out(0), reflect.TypeOf(f).Out(0))
	m := map[reflect.Type]string{reflect.TypeOf(f): "F"}
	fmt.Printf("%q\n", m[reflect.TypeOf(newF())])
	_, ok := any(newF()).(F)
	fmt.Println(ok)
}
