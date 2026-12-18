// Package gdlib holds the generic shapes a consumer package reaches across a
// package boundary: a generic defined type over a basic type, a generic struct
// that promotes a method through an embedded pointer, and a generic struct whose
// own method shadows the one its embedded interface promotes.
package gdlib

import (
	"fmt"
	"strconv"
)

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

type embeddedNamer struct{}

func (embeddedNamer) Name() string { return "embedded" }

// W embeds Namer and declares its own Name, which shadows the promoted one. Its
// value adapter must see W's own value-receiver Name on the open generic type,
// or it forwards to the embedded interface and answers "embedded".
type W[T any] struct {
	Namer
	V T
}

func (w W[T]) Name() string { return "own:" + fmt.Sprint(w.V) }

func NewW[T any](v T) W[T] { return W[T]{Namer: embeddedNamer{}, V: v} }

// UID is a generic defined type over another generic defined type over int. Its
// declaration flattens to the basic underlying, as `type P Plain` does, or int(u)
// and every conversion of a UID does not build (CS0030).
type UID[T any] ID[T]

func (u UID[T]) Int() int { return int(u) }

// UKey carries two type parameters over a two-parameter base.
type UKey[K comparable, V any] Key[K, V]

// IntID is a non-generic defined type over an instantiation.
type IntID ID[int]
