package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type T struct{ n int }
type I interface{ M() }

func (*T) M() {}

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

// provider-style dispatch
func call(p any) string {
	switch f := p.(type) {
	case func() any:
		return fmt.Sprintf("any provider %v", f() != nil)
	case func() error:
		return "error provider"
	case func() *T:
		return "*T provider"
	case func(any):
		return "any consumer"
	case func(error):
		return "error consumer"
	case func(string) any:
		return "string->any"
	}
	return fmt.Sprintf("unknown %T", p)
}

func mk1() any { return struct{ A int }{1} }
func mk2() any { return struct{ A int }{1} }
func mk3() any { return struct{ A, B int }{1, 2} }
func sw(v any) string {
	switch v.(type) {
	case struct{ A int }:
		return "A int"
	case struct{ B int }:
		return "B int"
	case struct{ A, B int }:
		return "A,B int"
	}
	return "none"
}

func main() {
	// funcs
	fmt.Println(call(func() any { return nil }), "|", call(func() error { return nil }), "|", call(func() *T { return nil }), "|", call(func(any) {}), "|", call(func(error) {}), "|", call(func(string) error { return nil }), "|", call(func(string) any { return nil }), "|", call(func() int { return 1 }))
	var v any = func() *T { return &T{1} }
	_, a := v.(func() any)
	_, b := v.(func() I)
	_, c := v.(func() *T)
	fmt.Println("ret ptr:", a, b, c)
	v = func(any) {}
	_, a = v.(func(error))
	_, b = v.(func(I))
	_, c = v.(func(any))
	fmt.Println("param any:", a, b, c)
	v = func(io.Reader) (io.Reader, error) { return nil, nil }
	_, a = v.(func(io.Reader) (io.Reader, error))
	_, b = v.(func(*os.File) (io.Reader, error))
	_, c = v.(func(io.ReadCloser) (io.Reader, error))
	fmt.Println("reader:", a, b, c)
	v = func() string { return "" }
	_, a = v.(func() any)
	fmt.Println("ret string:", a)
	fmt.Println("func eq types:", errors.Is(nil, nil))
	// anonymous structs made in different functions
	fmt.Println("eq:", mk1() == mk2(), mk1() == mk1(), mk1() == any(struct{ A int }{1}))
	fmt.Println("sw:", sw(mk1()), sw(mk2()), sw(mk3()), sw(struct{ A int }{5}), sw(struct{ B int }{5}), sw(struct{ A string }{}))
	m := map[any]int{mk1(): 1}
	m[mk2()]++
	fmt.Println("map:", len(m), m[mk1()])
	x, ok := mk1().(struct{ A int })
	fmt.Println("same:", x, ok)
	_, ok = mk1().(struct{ B int })
	fmt.Println("diff name:", ok)
	if len(os.Args) > 5 {
	try("diff type", func() { x, ok := mk1().(struct{ A string }); fmt.Println("diff type:", x, ok) })
	}
	try("any type", func() { x, ok := mk1().(struct{ A any }); fmt.Println("any type:", x, ok) })
	try("more", func() { x, ok := mk1().(struct{ A, B int }); fmt.Println("more:", x, ok) })
	try("fewer", func() { x, ok := mk3().(struct{ A int }); fmt.Println("fewer:", x, ok) })
	try("order", func() { x, ok := mk3().(struct{ B, A int }); fmt.Println("order:", x, ok) })
	try("tag", func() {
		x, ok := mk1().(struct {
			A int `json:"a"`
		})
		fmt.Println("tag:", x, ok)
	})
	try("empty", func() { _, ok := any(struct{}{}).(struct{ A int }); fmt.Println("empty:", ok) })
	try("to empty", func() { _, ok := mk1().(struct{}); fmt.Println("to empty:", ok) })
	fmt.Println(strings.Repeat("-", 3))
}
