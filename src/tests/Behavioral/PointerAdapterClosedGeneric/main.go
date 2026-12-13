package main

import (
	"fmt"
	"sync/atomic"
)

type Value[T any] interface {
	Get() (value T, etag string, err error)
}

// Replaceable is a generic interface the generic carriers below satisfy only at one instantiation in this package.
type Replaceable[T any] interface {
	Value[T]
	Store(Value[T])
}

type bytesValue struct {
	b    []byte
	etag string
}

func (v bytesValue) Get() ([]byte, string, error) { return v.b, v.etag, nil }

// Atomic is k8s.io/kube-openapi's pkg/cached Atomic: a pointer carrier recorded only as Atomic[[]byte].
type Atomic[T any] struct {
	value atomic.Pointer[Value[T]]
}

var _ Replaceable[[]byte] = &Atomic[[]byte]{}

func (x *Atomic[T]) Store(val Value[T])      { x.value.Store(&val) }
func (x *Atomic[T]) Get() (T, string, error) { return (*x.value.Load()).Get() }

// LastSuccess embeds Atomic and so reaches Store by promotion.
type LastSuccess[T any] struct {
	Atomic[T]
	gets int
}

var _ Replaceable[[]byte] = &LastSuccess[[]byte]{}

func (c *LastSuccess[T]) Get() (T, string, error) {
	c.gets++
	return c.Atomic.Get()
}

func show(name string, r Replaceable[[]byte]) {
	r.Store(bytesValue{b: []byte(name), etag: "e-" + name})
	v, e, err := r.Get()
	fmt.Println(name, string(v), e, err)
}

func main() {
	a := &Atomic[[]byte]{}
	show("atomic", a)

	l := &LastSuccess[[]byte]{}
	show("last", l)
	show("again", l)
	fmt.Println("gets:", l.gets)

	var r1, r2 Replaceable[[]byte] = a, a
	var r3 Replaceable[[]byte] = &Atomic[[]byte]{}
	fmt.Println("same pointer equal:", r1 == r2, "different pointer equal:", r1 == r3)

	_, isAtomic := r1.(*Atomic[[]byte])
	_, isLast := r1.(*LastSuccess[[]byte])
	fmt.Println("asserts:", isAtomic, isLast)
}
