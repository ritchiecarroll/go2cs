// ArrayAliasScalarField guards Go's array pointer over the address of a struct field whose type is the
// array's element type, `(*[N]T)(unsafe.Pointer(&x.f))`: the array starts at the field and runs on into the
// fields after it, so a read sees them and a write lands in them.
package main

import (
	"fmt"
	"unsafe"
)

type P struct{ A, B int }

type Q struct {
	H    uint8
	X, Y uint16
	Z    uint16
	Tail uint32
}

type inner struct{ U, V uint32 }

type outer struct {
	In inner
	W  int
}

var shared P

// j is the shape golang.org/x/sys writes in its J1939 sockaddr: a one-element view of a byte field.
type j struct {
	Ifindex int
	Name    uint64
	PGN     uint32
	Addr    uint8
}

func main() {
	p := &P{1, 2}
	ar := (*[2]int)(unsafe.Pointer(&p.A))
	fmt.Println("1 first field as [2]int:", ar[0], ar[1], len(ar))

	ar[1] = 9
	fmt.Println("2 write through to the next field:", p.B, *ar)

	fmt.Println("3 same address as the struct read as [2]int:", ar == (*[2]int)(unsafe.Pointer(p)))

	q := &Q{1, 2, 3, 4, 5}
	y := (*[1]uint16)(unsafe.Pointer(&q.Y))
	yz := (*[2]uint16)(unsafe.Pointer(&q.Y))
	fmt.Println("4 later field as [1]uint16 and [2]uint16:", y[0], yz[0], yz[1])

	yz[1] = 30
	y[0] = 20
	fmt.Println("5 writes from a later field:", q.Y, q.Z, q.X)

	s := &j{}
	addr := (*[1]byte)(unsafe.Pointer(&s.Addr))
	addr[0] = 7
	fmt.Println("6 one-element view of a byte field:", s.Addr)

	var v P
	va := (*[2]int)(unsafe.Pointer(&v.A))
	va[1] = 5
	fmt.Println("7 a struct variable:", v.B, *va)

	sum := 0
	for i, x := range ar {
		sum += (i + 1) * x
	}
	fmt.Println("8 range over the view:", sum)

	deep := &outer{In: inner{U: 1, V: 2}}
	uv := (*[2]uint32)(unsafe.Pointer(&deep.In.U))
	uv[1] = 8
	fmt.Println("9 two selections deep:", uv[0], deep.In.V)

	shared.B = 3
	sh := (*[2]int)(unsafe.Pointer(&shared.A))
	sh[0] = 4
	fmt.Println("10 a package variable:", shared.A, sh[1])
}
