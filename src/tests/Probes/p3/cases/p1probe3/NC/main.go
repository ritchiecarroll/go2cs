package main

import "fmt"

type IntPtr *int

type StrPtr *string

type Cmp interface{ comparable }

type Any2[T any] interface{ any }

type Both interface {
	Cmp
	any
}

type Alias = any

type Ptr interface{ ~*int }

type Whole interface {
	~*int
	Cmp
}

func inlineEmpty[T interface {
	~*int
	interface{}
}](p T) bool {
	return p == nil
}

func inlineCmp[T interface {
	~*int
	interface{ comparable }
}](p T) bool {
	return nil == p
}

func nested[T interface {
	~*int
	Both
}](p T) bool {
	return p != nil
}

func aliasAny[T interface {
	~*int
	Alias
}](p T) bool {
	return p == nil
}

func genericNoTerm[T interface {
	~*int
	Any2[string]
}](p T) bool {
	return p == nil
}

func named[T Whole](p T) bool { return p == nil }

func union[T interface {
	~*int | ~*string
	any
}](p T) bool {
	return p == nil
}

func termThroughName[T interface {
	Ptr
	any
}](p T) bool {
	return p == nil
}

func reversed[T interface {
	comparable
	Cmp
	any
	~*int
}](p T) bool {
	return p == nil
}

type holder[P interface {
	~*int
	Cmp
}] struct{ p P }

func (h holder[P]) empty() bool { return h.p == nil }

func zero[T interface {
	~*int
	any
}]() T {
	var z T
	if z == nil {
		return nil
	}
	return z
}

func pick[T interface {
	~*int
	Cmp
}](ps []T) int {
	n := 0
	for _, p := range ps {
		switch {
		case p == nil:
			n++
		}
	}
	return n
}

func main() {
	x := 7
	s := "s"
	var ip IntPtr = &x
	var nip IntPtr
	var sp StrPtr = &s
	fmt.Println(inlineEmpty(&x), inlineEmpty(nip), inlineCmp(ip), inlineCmp[*int](nil))
	fmt.Println(nested(&x), nested(nip), aliasAny(ip), aliasAny(nip))
	fmt.Println(genericNoTerm(&x), genericNoTerm(nip), named(ip), named[*int](nil))
	fmt.Println(union(&x), union(sp), union[StrPtr](nil), union(nip))
	fmt.Println(termThroughName(ip), termThroughName(nip), reversed(&x), reversed(nip))
	fmt.Println(holder[IntPtr]{}.empty(), holder[*int]{p: &x}.empty())
	fmt.Println(zero[IntPtr]() == nil, zero[*int]() == nil, pick([]IntPtr{nil, &x, nil}), pick([]*int{&x}))
}
