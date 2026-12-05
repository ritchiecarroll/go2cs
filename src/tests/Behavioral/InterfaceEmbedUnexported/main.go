// Program InterfaceEmbedUnexported embeds UNEXPORTED interfaces in exported ones, the way
// google.golang.org/protobuf seals its descriptor interfaces: `type FileDescriptor interface{
// isFileDescriptor; ... }`, where `type isFileDescriptor interface{ ProtoType(FileDescriptor) }`.
// C# turns the embed into a base interface, and a base must be at least as accessible as the
// interface that inherits it.
package main

import "fmt"

// The protobuf marker: an unexported interface whose one method names the exported type.
type isDescriptor interface{ ProtoType(Descriptor) }

type Descriptor interface {
	isDescriptor
	FullName() string
}

// A chain: the exported interface embeds an unexported one that embeds another.
type isBase interface{ base() int }

type isMiddle interface {
	isBase
	middle() int
}

type Layered interface {
	isMiddle
	Top() int
}

// A generic marker, instantiated with an unexported type argument.
type secret struct{ v int }

type holder[T any] interface{ Hold() T }

type Holder interface {
	holder[secret]
	Label() string
}

// A method-less unexported type-set term: Number is a constraint, not a base interface.
type number interface{ ~int | ~int64 }

type Number interface{ number }

func sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

type desc struct{ name string }

func (d desc) ProtoType(Descriptor) {}
func (d desc) FullName() string     { return d.name }

type layer struct{ n int }

func (l layer) base() int   { return l.n }
func (l layer) middle() int { return l.n * 10 }
func (l layer) Top() int    { return l.n * 100 }

type box struct{ s secret }

func (b box) Hold() secret  { return b.s }
func (b box) Label() string { return "box" }

func describe(d Descriptor) string {
	d.ProtoType(d)
	return d.FullName()
}

func depth(l Layered) int {
	return l.base() + l.middle() + l.Top()
}

func main() {
	var d Descriptor = desc{"google.protobuf.Any"}
	fmt.Println(describe(d))

	if _, ok := d.(isDescriptor); ok {
		fmt.Println("marker ok")
	}

	var l Layered = layer{2}
	fmt.Println(depth(l))

	var m isMiddle = l
	fmt.Println(m.middle())

	var h Holder = box{secret{42}}
	fmt.Println(h.Label(), h.Hold().v)

	fmt.Println(sum(1, 2, 3), sum[int64](4, 5))
}
