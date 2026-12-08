// Elided array literals whose element slot is a non-empty interface.
//
// Go lets a composite literal drop the type of an inner array literal: the key in
// map[[1]Type]int{{proto.TypeEcho}: 1}, the value in map[int][1]Type{1: {proto.TypeEcho}} and the
// element in [][1]Type{{proto.TypeEcho}}. Each inner element is still assigned to an interface
// slot, so a value whose C# type does not implement the interface itself (a foreign defined type,
// which needs a value adapter, or a local pointer receiver, which needs a pointer adapter) has to
// be converted. The explicit form [1]Type{proto.TypeEcho} always converted; the elided form passed
// the element through unconverted and did not compile.
package main

import (
	"fmt"

	"ElidedArrayIfaceCrossPackage/proto"
)

// Type is a non-empty interface declared in the consumer.
type Type interface{ Protocol() int }

type local int

// Protocol has a pointer receiver, so only *local implements Type.
func (l *local) Protocol() int { return int(*l) }

// holder carries an array-of-interface field: a struct field cannot itself be elided, so this
// is the explicit-array control inside an elided struct literal.
type holder struct {
	arr [1]Type
}

func main() {
	l := local(3)

	// Map key: a foreign constant, and a local pointer.
	keys := map[[1]Type]int{{proto.TypeEcho}: 1, {&l}: 2}
	fmt.Println("key:", len(keys), keys[[1]Type{proto.TypeEcho}], keys[[1]Type{&l}], keys[[1]Type{proto.TypeReply}])

	// Map value.
	vals := map[int][1]Type{1: {proto.TypeEcho}, 2: {&l}}
	fmt.Println("value:", vals[1][0].Protocol(), vals[2][0].Protocol())

	// Slice element.
	elems := [][1]Type{{proto.TypeEcho}, {&l}}
	fmt.Println("element:", len(elems), elems[0][0].Protocol(), elems[1][0].Protocol())

	// Nested elision: two elements in each inner array, mixed foreign and local.
	pairs := [][2]Type{{proto.TypeEcho, &l}, {&l, proto.TypeReply}}
	fmt.Println("nested:", pairs[0][0].Protocol(), pairs[0][1].Protocol(), pairs[1][0].Protocol(), pairs[1][1].Protocol())

	// Slice of slices: the same element context serves an elided inner slice.
	rows := [][]Type{{proto.TypeEcho, &l}}
	fmt.Println("slice:", len(rows[0]), rows[0][0].Protocol(), rows[0][1].Protocol())

	// Array of arrays, elided at both levels.
	grid := [2][1]Type{{proto.TypeReply}, {proto.TypeEcho}}
	fmt.Println("grid:", grid[0][0].Protocol(), grid[1][0].Protocol())

	// Control: explicit array inside an elided struct literal.
	held := []holder{{arr: [1]Type{proto.TypeEcho}}, {arr: [1]Type{&l}}}
	fmt.Println("field:", held[0].arr[0].Protocol(), held[1].arr[0].Protocol())

	// The adapter keeps the dynamic value: a type switch and an assertion see the original types.
	for _, e := range elems {
		switch v := e[0].(type) {
		case proto.ICMPType:
			fmt.Println("dynamic: proto.ICMPType", int(v))
		case *local:
			fmt.Println("dynamic: *local", int(*v), v == &l)
		}
	}
	l = 5
	fmt.Println("alias:", vals[2][0].Protocol(), elems[1][0].Protocol(), pairs[0][1].Protocol())
}
