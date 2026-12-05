// A program that imports a module whose path starts "go." (go.uber.org, go.etcd.io, go.yaml.in, ...): lib, by a
// replace. lib's namespace makes go.go exist, so a bare go.X spelled inside any go.* namespace -- main's own `go`
// included -- binds under go.go.
package main

import (
	"fmt"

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
}
