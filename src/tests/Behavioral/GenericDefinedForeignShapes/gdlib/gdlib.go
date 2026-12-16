// Package gdlib holds the two generic shapes a consumer package reaches across a
// package boundary: a generic defined type over a basic type, and a generic struct
// that promotes a method through an embedded pointer.
package gdlib

import "strconv"

// ID is a generic defined type over int. Its C# declaration must carry the
// type-parameter list, or every use of ID<T> is CS0308.
type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

// Key carries two type parameters.
type Key[K comparable, V any] string

func (k Key[K, V]) String() string { return "key:" + string(k) }

// Small carries a constraint the declaration must keep.
type Small[T ~int | ~int8] uint8

func Grow[T ~int | ~int8](s Small[T], by T) Small[T] { return s + Small[T](by) }

// Code has a pointer-receiver method beside a value-receiver one.
type Code[T any] int64

func (c *Code[T]) Bump() { *c += 10 }

func (c Code[T]) String() string { return "code" + strconv.Itoa(int(c)) }

func First[T any]() ID[T] { return 1 }

type Namer interface{ Name() string }

type Inner struct{ S string }

func (i *Inner) Name() string { return "inner:" + i.S }

// ViaPtr promotes Inner's pointer-receiver Name through an embedded pointer, so a
// ViaPtr value satisfies Namer. Its value adapter must find the foreign value
// receiver methods of the open generic type.
type ViaPtr[T any] struct {
	*Inner
	V T
}
