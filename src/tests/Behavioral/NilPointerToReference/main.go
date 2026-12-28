// A nil pointer to a slice, map, interface, func, channel or pointer, written as a nil literal, a conversion, an argument
// or a result: reading and storing through it panics in Go, and no store shows through another nil pointer.
package main

import (
	"errors"
	"fmt"
)

type names []string

type named *[]string

type options struct {
	names *[]string
	other *[]string
	limit *map[string]int
	err   *error
	any   *any
	next  **int
	call  *func() string
	in    *chan int
	named named
}

var global = (*[]string)(nil)

func find(ok bool) *[]string {
	if !ok {
		return nil
	}
	return &[]string{"found"}
}

func try(what string, f func()) {
	defer func() {
		r := recover()
		if e, ok := r.(error); ok {
			r = e.Error()
		}
		fmt.Println(what+":", r)
	}()
	f()
}

func both[T any](what string, p *T) {
	var zero T
	try(what+" read", func() { v := *p; fmt.Println("read", any(v) == nil) })
	try(what+" stored", func() { *p = zero; fmt.Println("stored") })
}

func set(p *[]string, v ...string) { *p = v }

func main() {
	o := options{names: nil, other: nil, limit: nil, err: nil, any: nil, next: nil, call: nil, in: nil, named: nil}
	var z options

	// The store must not show in any other nil pointer.
	try("store", func() { *o.names = []string{"x"} })
	try("append", func() { *o.names = append(*o.names, "y") })
	try("the same field", func() { fmt.Println(*o.names) })
	try("another field", func() { fmt.Println(*o.other) })
	try("a result", func() { fmt.Println(*find(false)) })
	try("a global", func() { fmt.Println(*global) })
	fmt.Println(o.names == nil, o.other == nil, find(false) == nil, global == nil)

	try("map", func() { *o.limit = map[string]int{"a": 1} })
	try("map read", func() { fmt.Println(*o.limit) })
	try("map element", func() { fmt.Println((*o.limit)["a"]) })
	try("map set", func() { (*o.limit)["a"] = 2 })
	try("error", func() { *o.err = errors.New("kept") })
	try("error read", func() { fmt.Println(*o.err) })
	try("any", func() { *o.any = 1 })
	try("any read", func() { fmt.Println(*o.any) })
	try("pointer", func() { *o.next = new(int) })
	try("pointer read", func() { fmt.Println(*o.next == nil) })
	try("func", func() { *o.call = func() string { return "called" } })
	try("func call", func() { fmt.Println((*o.call)()) })
	try("chan", func() { *o.in = make(chan int, 1) })
	try("chan read", func() { fmt.Println(*o.in == nil) })
	try("named pointer", func() { *o.named = nil })
	try("len", func() { fmt.Println(len(*o.names)) })
	try("index", func() { fmt.Println((*o.names)[0]) })
	try("range", func() {
		for range *o.names {
		}
	})
	try("discard", func() { _ = *o.names })
	try("assertion", func() { var i any = find(false); fmt.Println(len(*i.(*[]string))) })
	try("element", func() { list := []*[]string{nil}; *list[0] = nil })
	try("map value", func() { m := map[string]*[]string{"a": nil}; *m["a"] = nil })
	try("argument", func() { set(nil, "a") })
	try("argument of conversion", func() { set((*[]string)(nil), "a") })
	try("zero field", func() { *z.names = []string{"x"} })

	both("slice", (*[]int)(nil))
	both("defined slice", (*names)(nil))
	both("map", (*map[int]int)(nil))
	both("chan", (*chan int)(nil))
	both("func", (*func())(nil))
	both("error", (*error)(nil))
	both("pointer", (**int)(nil))
	both("int", (*int)(nil))
	both("string", (*string)(nil))

	// A pointer that is not nil to a value that is: nothing panics.
	var none []string
	p := &none
	fmt.Println(*p == nil, len(*p))
	*p = append(*p, "a")
	fmt.Println(none)
	e := new(error)
	fmt.Println(*e == nil)
	*e = errors.New("set")
	fmt.Println(*e)
	pp := new(*int)
	fmt.Println(*pp == nil)
	*pp = new(int)
	fmt.Println(**pp)
	m := new(map[string]int)
	fmt.Println(*m == nil, (*m)["a"])
	f := new(func() string)
	fmt.Println(*f == nil)
	*f = func() string { return "called" }
	fmt.Println((*f)())
}
