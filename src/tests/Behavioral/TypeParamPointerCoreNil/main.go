// TypeParamPointerCoreNil guards a nil comparison on a type parameter whose type set is all pointers and is
// approximate (`[T ~*int]`, `[T ~*int | ~*string]`): a defined pointer type such as `type IntPtr *int` is a type
// argument too, so the parameter is not erased to the pointer and has no operator to bind (CS8761 on `p == default`).
// Both directions of the comparison, a switch case of nil, a generic type's field, a typed nil read out of a slice,
// nil returned or assigned as T, a constraint that embeds comparable beside the pointer term (directly, through a
// named interface, or as any), and a parenthesized nil, against Go's own answers.
package main

import "fmt"

type IntPtr *int

type node struct{ v int }

type NodePtr *node

func isNil[T ~*int](p T) bool { return p == nil }

func notNil[T ~*int](p T) bool { return nil != p }

func none[T ~*int]() T { return nil }

func assigned[T ~*int](p T) bool {
	var z T = nil
	if p == nil {
		z = p
	}
	return z == nil
}

func either[T ~*int | ~*string](p T) bool { return p != nil }

func kind[T ~*node](p T) string {
	switch p {
	case nil:
		return "nil"
	}
	return "set"
}

func comparableNil[T interface {
	~*int
	comparable
}](p T) bool {
	return p == nil
}

type Cmp interface{ comparable }

func namedCmpNil[T interface {
	~*int
	Cmp
}](p T) bool {
	return p == nil
}

func anyNil[T interface {
	~*int
	any
}](p T) bool {
	return p != nil
}

func parenNil[T ~*int](p T) bool { return p == (nil) || (nil) == p }

type holder[P ~*int] struct{ p P }

func (h holder[P]) empty() bool { return h.p == nil }

func main() {
	x, s := 3, "s"
	var ip IntPtr
	fmt.Println(isNil(&x), isNil[*int](nil), isNil(ip), isNil(IntPtr(&x)))
	fmt.Println(notNil(&x), notNil(ip), none[*int]() == nil, none[IntPtr]() == nil, assigned(&x), assigned(ip))
	fmt.Println(either(&x), either[*string](nil), either(&s), either[IntPtr](nil))
	var np NodePtr
	fmt.Println(kind(np), kind(NodePtr(&node{1})), kind(&node{2}), kind[*node](nil))
	fmt.Println(holder[*int]{}.empty(), holder[IntPtr]{p: &x}.empty())
	fmt.Println(isNil([]IntPtr{nil, &x}[0]), isNil([]IntPtr{nil, &x}[1]))
	fmt.Println(comparableNil(&x), comparableNil(ip), parenNil(&x), parenNil(ip), parenNil[*int](nil))
	fmt.Println(namedCmpNil(&x), namedCmpNil(ip), anyNil(&x), anyNil(ip))
}
