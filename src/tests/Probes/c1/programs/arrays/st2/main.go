package main

import (
	"fmt"
	"reflect"
)

type E [3]int
type E2 E
type L [][2]E2
type L1 []E2
type M map[string][2]E2
type A [2]E2
type S struct{ F [2]E2 }
type LA []A
type LS [][2]S
type LP [][2]*E2
type LG [][2][]E2

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	f()
}

func main() {
	try("empty", func() { fmt.Println(reflect.TypeOf(L{})) })
	try("nil", func() { fmt.Println(reflect.TypeOf(L(nil))) })
	try("one", func() { fmt.Println(reflect.TypeOf(L{{}})) })
	try("typefor", func() { fmt.Println(reflect.TypeFor[L](), reflect.TypeFor[L]().Elem()) })
	try("L1", func() { fmt.Printf("%#v\n", L1{{1}}) })
	try("M", func() { fmt.Printf("%#v\n", M{"a": {{1}}}) })
	try("A", func() { fmt.Printf("%#v\n", A{{1}}) })
	try("S", func() { fmt.Printf("%#v\n", S{[2]E2{{1}}}) })
	try("LA", func() { fmt.Printf("%#v\n", LA{{{1}}}) })
	try("LS", func() { fmt.Printf("%#v\n", LS{{{}}}) })
	try("LP", func() { fmt.Printf("%T\n", LP{{}}) })
	try("LG", func() { fmt.Printf("%#v\n", LG{{{{1}}}}) })
	try("unnamed", func() { fmt.Printf("%#v\n", [][2]E2{{{1}}}) })
	try("new", func() { fmt.Println(reflect.New(reflect.TypeFor[L]()).Elem().Type()) })
	try("println", func() { fmt.Println(L{{{1}}}) })
	try("ptr", func() { fmt.Println(&L{{{1}}}, reflect.TypeOf(&L{{}})) })
}
