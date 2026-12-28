// A program that imports a module whose path starts "go." (go.uber.org, go.etcd.io, go.yaml.in, ...): lib, by a
// replace. lib's namespace makes go.go exist, so a bare go.X spelled inside any go.* namespace -- main's own `go`
// included -- binds under go.go.
package main

import (
	"fmt"
	"unsafe"

	"go.example.org/lib"
)

// zap's objects[T zapcore.ObjectMarshaler]: a generic slice whose constraint is a type of a go.-prefixed module.
type objects[T lib.Marshaler] []T

// A pointer-receiver method, reached through a box, takes the ж-forwarder that repeats the constraint.
func (os *objects[T]) push(v T) { *os = append(*os, v) }

// A value-receiver method on the same type.
func (os objects[T]) marks() string {
	s := ""
	for _, v := range os {
		s += v.Mark()
	}
	return s
}

// Named numerics converted to each other: the implicit conversion names its target by the full type name.
type level int
type other int

type wide uint64
type narrow int64

// A struct viewed in a byte slice (pebble's and badger's arena skip lists) holds its arrays inline: the file names go.arrays
// and go.golib, each a namespace under the root, from inside namespace go.
type link struct{ next, prev uint32 }

type node struct {
	_     [0][2]uint32
	off   uint32
	links [3]link
}

func nodeAt(arena []byte, i int) *node {
	return (*node)(unsafe.Pointer(&arena[uintptr(i)*unsafe.Sizeof(node{})]))
}

func main() {
	os := &objects[lib.Tag]{}
	os.push("a")
	os.push(lib.Tag("b"))
	fmt.Println(os.marks(), len(*os))

	var l level = 7
	o := other(l)
	fmt.Println(o + 1)

	var w wide = 40
	n := narrow(w)
	fmt.Println(n + 2)

	arena := make([]byte, 2*unsafe.Sizeof(node{}))
	first, second := nodeAt(arena, 0), nodeAt(arena, 1)
	*first = node{links: [3]link{{1, 2}, {next: 3}}}
	second.off = 9
	second.links[2].prev = first.links[1].next + 4
	fmt.Println(len(arena), first.links[0].prev, second.off, nodeAt(arena, 1).links[2].prev)
}
