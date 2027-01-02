// A matrix in a struct that the program also reads through unsafe: in the converted program it lies in the struct, and not apart. Every
// way to it gives one pointer with one number, the struct's and the offset, and reads and writes the one matrix.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type cell struct {
	A int32
	B int16
	C [2]uint64
}

type sheet struct {
	H    int16
	Arr  [4]cell
	Mat  [3][2]int32
	Nam  [3]cell
	Z    int64
	Back [2][2]cell
}

type way struct {
	name string
	of   func(x *sheet) *[3][2]int32
}

func at(u uintptr) unsafe.Pointer { return unsafe.Pointer(u) }

func field(x *sheet) reflect.Value { return reflect.ValueOf(x).Elem().FieldByName("Mat") }

const offset = 104 // of Mat

var ways = []way{
	{"moved from the struct", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(unsafe.Add(unsafe.Pointer(x), offset)) }},
	{"the struct's number", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(at(uintptr(unsafe.Pointer(x)) + offset)) }},
	{"reflect", func(x *sheet) *[3][2]int32 { return field(x).Addr().Interface().(*[3][2]int32) }},
	{"UnsafePointer", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(field(x).Addr().UnsafePointer()) }},
	{"UnsafeAddr", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(at(field(x).UnsafeAddr())) }},
	{"converted", func(x *sheet) *[3][2]int32 {
		return (*[3][2]int32)(unsafe.Pointer(field(x).Addr().Interface().(*[3][2]int32)))
	}},
}

func main() {
	fmt.Println("offset:", field(new(sheet)).Addr().Pointer() != 0, unsafe.Offsetof(sheet{}.Z)-unsafe.Offsetof(sheet{}.Nam), offset)

	for _, a := range ways {
		for _, b := range ways {
			x, y, z, u, v := new(sheet), new(sheet), new(sheet), new(sheet), new(sheet)
			a.of(v)[1][1] = 7

			fmt.Println(a.name, "and", b.name+":", a.of(x) == b.of(x), unsafe.Pointer(a.of(y)) == unsafe.Pointer(b.of(y)),
				uintptr(unsafe.Pointer(a.of(z))) == uintptr(unsafe.Pointer(b.of(z))), (map[*[3][2]int32]bool{a.of(u): true})[b.of(u)],
				b.of(v)[1][1], *(*int32)(unsafe.Add(unsafe.Pointer(v), offset+12)))
		}

		x, y, z := new(sheet), new(sheet), new(sheet)
		z.Nam[0].A = 9

		fmt.Println(a.name+":", uintptr(unsafe.Pointer(a.of(x)))-uintptr(unsafe.Pointer(x)) == offset,
			unsafe.Pointer(&a.of(y)[1][1]) == unsafe.Add(unsafe.Pointer(y), offset+12), *(*int32)(unsafe.Add(unsafe.Pointer(a.of(z)), 24)))
	}

	// A slice of the matrix, and a store of the whole.
	x := new(sheet)
	whole := ways[2].of(x)
	rows := field(x).Slice(0, 3).Interface().([][2]int32)
	fmt.Println("slice:", (*[3][2]int32)(rows) == whole, unsafe.Pointer(&rows[1]) == unsafe.Add(unsafe.Pointer(x), offset+8))
	rows[2] = [2]int32{8, 9}
	fmt.Println("through the slice:", x.Mat)
	*whole = [3][2]int32{{1}, {2}, {3}}
	fmt.Println("the whole:", x.Mat, rows)
}
