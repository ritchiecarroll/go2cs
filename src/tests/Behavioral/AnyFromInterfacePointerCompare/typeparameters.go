package main

import (
	"fmt"
	"unsafe"
)

// A value of a type parameter beside an interface: its type argument can be a pointer, and that one nil.
func eqAny[T comparable](s any, v T) (bool, bool, bool) {
	return s == v, v == s, s != v
}

func swGen[T comparable](s any, v T) string {
	switch s {
	case v:
		return "v"
	case nil:
		return "nil"
	}
	return "none"
}

func tagGen[T comparable](v T, s any) string {
	switch v {
	case s:
		return "s"
	}
	return "none"
}

type set[T any, P interface {
	*T
	comparable
}] struct{ p P }

func (x set[T, P]) eq(s any, p P) (bool, bool) { return s == p, p == s }

func (x set[T, P]) has(s any, p P) string {
	switch s {
	case p, x.p:
		return "p"
	case nil:
		return "nil"
	}
	return "none"
}

func eqStar[T any](s any, p *T) (bool, string) {
	switch s {
	case p:
		return s == p, "p"
	case nil:
		return s == p, "nil"
	}
	return s == p, "none"
}

type num interface{ ~int | ~string }

func eqNum[T num](s any, v T) (bool, string) {
	switch s {
	case v:
		return s == v, "v"
	}
	return v == s, "none"
}

func two[T comparable](v, w T) (bool, string) {
	switch v {
	case w:
		return v == w, "w"
	}
	return v == w, "none"
}

func eqInFunc[T comparable](v T) func(any) bool { return func(s any) bool { return v == s } }

func eqCalls[T comparable](get func() T, s any) (bool, string) {
	switch get() {
	case s:
		return get() == s, "s"
	}
	switch s {
	case get():
		return s == get(), "get"
	}
	return s == get(), "none"
}

func typeParameters() {
	x := 1
	var ip *int
	var np unsafe.Pointer
	var none *sq
	var nc chan int
	fmt.Println(eqAny(ip, ip))
	fmt.Println(eqAny(nil, ip))
	fmt.Println(eqAny(&x, ip))
	fmt.Println(eqAny(np, np))
	fmt.Println(eqAny(nc, nc))
	fmt.Println(eqAny(none, ip))
	fmt.Println(eqAny[any](nil, nil))
	fmt.Println(eqAny[any](ip, ip))
	fmt.Println(swGen(ip, ip), swGen(nil, ip), swGen(&x, &x), swGen(&x, ip), swGen(1, 1), swGen(nil, 1))
	fmt.Println(swGen(np, np), swGen(nc, nc), swGen(none, none), swGen(none, ip), swGen[any](nil, nil), swGen[any](none, none))
	fmt.Println(tagGen(ip, ip), tagGen(ip, nil), tagGen(&x, &x), tagGen(1, 1), tagGen(np, np), tagGen(nc, nc), tagGen[any](nil, nil))
	s := set[int, *int]{}
	fmt.Println(s.eq(ip, ip))
	fmt.Println(s.eq(nil, ip))
	fmt.Println(s.has(ip, ip), s.has(nil, ip), s.has(&x, &x), s.has(&x, ip))
	one := &sq{1}
	fmt.Println(eqStar(any(ip), ip))
	fmt.Println(eqStar(nil, ip))
	fmt.Println(eqStar(none, ip))
	fmt.Println(eqNum(1, 1))
	fmt.Println(eqNum("a", "a"))
	fmt.Println(eqNum(nil, 0))
	fmt.Println(two(ip, ip))
	fmt.Println(two(none, one))
	fmt.Println(two[any](none, none))
	fmt.Println(two[any](none, ip))
	fmt.Println(two[any](nil, ip))
	fmt.Println(two[shape](none, nil))
	fmt.Println(eqInFunc(ip)(ip), eqInFunc(ip)(nil), eqInFunc(none)(ip), eqInFunc[any](nil)(nil))
	fmt.Println(eqCalls(func() *int { return nil }, ip))
	fmt.Println(eqCalls(func() *int { return nil }, nil))
	fmt.Println(eqCalls(func() sq { return sq{} }, sq{}))
	var ro <-chan int
	fmt.Println(eqAny(ro, ro))
	fmt.Println(eqAny(nc, ro))
}
