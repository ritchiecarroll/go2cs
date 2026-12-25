// Reinterpret classification probe (3c, COORD's runs-like-Go condition): for each conversion reflect routes through
// golib's two-type reinterprets, write through one view and read the other. A shared write means Go ALIASES (a copy
// would change behaviour); an unshared one means Go COPIES.
package main

import (
	"fmt"
	"reflect"
)

type A struct {
	X int `a:"1"`
	Y string
}

type B struct {
	X int `b:"2"`
	Y string
}

type MyInt int

type Buf struct{ n [4]byte }

type MyBuf Buf

func main() {
	// TryConvertPointer: (*B)(pa) between pointers whose pointees have one representation.
	pa := &A{X: 1, Y: "a"}
	pb := reflect.ValueOf(pa).Convert(reflect.TypeOf((*B)(nil))).Interface().(*B)
	pb.X, pb.Y = 2, "b"
	fmt.Printf("ptr *A->*B: wrote via *B, read via *A: X=%d Y=%s alias=%v\n", pa.X, pa.Y, pa.X == 2 && pa.Y == "b")

	i := 5
	pm := reflect.ValueOf(&i).Convert(reflect.TypeOf((*MyInt)(nil))).Interface().(*MyInt)
	*pm = 6
	fmt.Printf("ptr *int->*MyInt: wrote via *MyInt, read via *int: %d alias=%v\n", i, i == 6)

	pbuf := &Buf{}
	pmb := reflect.ValueOf(pbuf).Convert(reflect.TypeOf((*MyBuf)(nil))).Interface().(*MyBuf)
	pmb.n[2] = 9
	fmt.Printf("ptr *Buf->*MyBuf (array field): wrote via *MyBuf, read via *Buf: %d alias=%v\n", pbuf.n[2], pbuf.n[2] == 9)

	// And the reverse direction, written through the SOURCE and read through the converted pointer.
	pa.X = 7
	fmt.Printf("ptr *A->*B reverse: wrote via *A, read via *B: X=%d alias=%v\n", pb.X, pb.X == 7)

	// TryReinterpretValue: a value conversion between structs identical up to tags.
	va := A{X: 1, Y: "a"}
	vb := reflect.ValueOf(va).Convert(reflect.TypeOf(B{})).Interface().(B)
	vb.X, vb.Y = 3, "c"
	fmt.Printf("value A->B: wrote via B, read via A: X=%d Y=%s copy=%v\n", va.X, va.Y, va.X == 1 && va.Y == "a")

	// The value conversion through an ADDRESSABLE source (reflect.ValueOf(&va).Elem()): still a copy in Go.
	src := reflect.ValueOf(&va).Elem()
	conv := src.Convert(reflect.TypeOf(B{}))
	va.X = 4
	fmt.Printf("value A->B from addressable source: wrote via A after convert, read via B: X=%d copy=%v\n", conv.Field(0).Int(), conv.Field(0).Int() == 1)
}
