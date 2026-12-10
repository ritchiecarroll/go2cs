// UnsafeInteriorReach: two interior-pointer shapes that refused over storage
// with no machine address (a struct or element that holds a reference).
//
// Cases 1-5, element stride: go-toml/v2's unstable.Node.Next and Child step
// from one element of a []Node to a sibling with internal/danger.Stride.
// Cases 6-9, size-equal pun: json-iterator encodes an int or a defined int64
// field with its int64 codec, reading the field through *int64 at the field's
// offset (reflect2's add over the eface data word).
// Case 10, interface header: go-toml/v2's internal/danger.MakeTypeID reads a
// reflect.Type variable as [2]unsafe.Pointer and keys a map with word 1.
//
// An argument runs one case; no argument runs them all.
package main

import (
	"fmt"
	"os"
	"reflect"
	"unsafe"
)

// go-toml/v2 v2.2.4 internal/danger.Stride, verbatim.
func Stride(ptr unsafe.Pointer, size uintptr, offset int) unsafe.Pointer {
	return unsafe.Pointer(uintptr(ptr) + uintptr(int(size)*offset))
}

type Range struct{ Offset, Length uint32 }

// unstable.Node's shape: Data makes it reference-bearing.
type Node struct {
	Kind  int
	Raw   Range
	Data  []byte
	next  int
	child int
}

func (n *Node) Next() *Node {
	if n.next == 0 {
		return nil
	}
	return (*Node)(Stride(unsafe.Pointer(n), unsafe.Sizeof(Node{}), n.next))
}

func (n *Node) Child() *Node {
	if n.child == 0 {
		return nil
	}
	return (*Node)(Stride(unsafe.Pointer(n), unsafe.Sizeof(Node{}), n.child))
}

// reflect2 v1.0.2's eface, unpackEFace and add, verbatim.
type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj interface{}) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func add(p unsafe.Pointer, x uintptr, whySafe string) unsafe.Pointer {
	return unsafe.Pointer(uintptr(p) + x)
}

// go-toml/v2 v2.2.4 internal/danger.TypeID and MakeTypeID, verbatim.
type TypeID unsafe.Pointer

func MakeTypeID(t reflect.Type) TypeID {
	return TypeID((*[2]unsafe.Pointer)(unsafe.Pointer(&t))[1])
}

type MyInt int64

type Rec struct {
	N  int
	S  string
	M  MyInt
	U  uint64
	Ok bool
}

func run(tag string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "PANIC:", r)
		}
	}()
	f()
}

func main() {
	which := ""
	if len(os.Args) > 1 {
		which = os.Args[1]
	}
	on := func(s string) bool { return which == "" || which == s }
	rt := reflect.TypeOf(Rec{})

	if on("1") {
		run("1", func() {
			nodes := []Node{{Kind: 10, next: 1, Data: []byte("a")}, {Kind: 11, child: 1}, {Kind: 12, child: -2}}
			n1 := nodes[0].Next()
			n2 := n1.Child()
			fmt.Println("1 stride forward:", n1.Kind, n2.Kind)
			n2.Kind = 22
			fmt.Println("1 write lands:", nodes[2].Kind, n2 == &nodes[2])
		})
	}
	if on("2") {
		run("2", func() {
			nodes := []Node{{Kind: 10, Data: []byte("a")}, {Kind: 11}, {Kind: 12, child: -2}}
			back := nodes[2].Child()
			fmt.Println("2 stride backward:", back.Kind, string(back.Data), back == &nodes[0])
		})
	}
	if on("3") {
		run("3", func() {
			nodes := []Node{{Kind: 10}, {Kind: 11, Data: []byte("b")}}
			p := (*Node)(unsafe.Add(unsafe.Pointer(&nodes[0]), unsafe.Sizeof(Node{})))
			fmt.Println("3 unsafe.Add:", p.Kind, string(p.Data))
		})
	}
	if on("4") {
		run("4", func() {
			var nodes []Node
			for i := 0; i < 40; i++ {
				nodes = append(nodes, Node{Kind: 100 + i, next: 1})
			}
			nodes[39].next = 0
			c, sum := 0, 0
			for n := &nodes[0]; n != nil; n = n.Next() {
				c++
				sum += n.Kind
			}
			fmt.Println("4 appended backing:", c, sum)
		})
	}
	if on("5") {
		run("5", func() {
			nodes := make([]Node, 4, 8)
			for i := range nodes {
				nodes[i].Kind = i
			}
			sub := nodes[1:3]
			p := (*Node)(Stride(unsafe.Pointer(&sub[0]), unsafe.Sizeof(Node{}), 2))
			fmt.Println("5 stride past a reslice:", p.Kind, p == &nodes[3])
		})
	}
	if on("6") {
		run("6", func() {
			v := &Rec{N: 7, S: "s", M: 8, U: 9, Ok: true}
			fmt.Println("6 int via *int64 at offset 0:", *(*int64)(unsafe.Pointer(v)))
		})
	}
	if on("7") {
		run("7", func() {
			v := &Rec{N: 7, S: "s", M: 8, U: 9, Ok: true}
			p := unpackEFace(v).data
			n := *(*int64)(add(p, rt.Field(0).Offset, ""))
			m := *(*int64)(add(p, rt.Field(2).Offset, ""))
			u := *(*int64)(add(p, rt.Field(3).Offset, ""))
			fmt.Println("7 int, MyInt, uint64 via *int64 at field offsets:", n, m, u)
		})
	}
	if on("8") {
		run("8", func() {
			v := &Rec{N: 7, S: "s", M: 8}
			p := unpackEFace(v).data
			*(*int64)(add(p, rt.Field(2).Offset, "")) = 80
			*(*int64)(p) = 70
			fmt.Println("8 writes land:", v.N, v.M)
		})
	}
	if on("9") {
		run("9", func() {
			type W struct {
				M MyInt
				S string
			}
			w := W{M: 5, S: "t"}
			fmt.Println("9 MyInt via *int64 at offset 0:", *(*int64)(unpackEFace(&w).data))
		})
	}
	if on("10") {
		run("10", func() {
			a := MakeTypeID(reflect.TypeOf(Rec{}))
			b := MakeTypeID(reflect.TypeOf(Rec{}))
			c := MakeTypeID(reflect.TypeOf(Node{}))
			cache := map[TypeID]string{a: "Rec", c: "Node"}
			fmt.Println("10 type ids:", a == b, a != c, a != nil, cache[b], cache[MakeTypeID(reflect.TypeOf(Node{}))], len(cache))
		})
	}
}
