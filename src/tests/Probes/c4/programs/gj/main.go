package main

import "fmt"

type (
	Small uint8
	I8 int8
	I16 int16
	U16 uint16
	I32 int32
	U32 uint32
	I64 int64
	U64 uint64
	Up uintptr
	In int
	Ui uint
	F32 float32
	F64 float64
	C64 complex64
	C128 complex128
)

func two[T any](a, b T) T { return b }

func main() {
	fmt.Printf("%T\n", two(Small(5), 1+2))
	fmt.Printf("%T\n", two(uint8(5), 1+2))
	fmt.Printf("%T\n", two(I8(5), 1+2))
	fmt.Printf("%T\n", two(int8(5), 1+2))
	fmt.Printf("%T\n", two(I16(5), 1+2))
	fmt.Printf("%T\n", two(int16(5), 1+2))
	fmt.Printf("%T\n", two(U16(5), 1+2))
	fmt.Printf("%T\n", two(uint16(5), 1+2))
	fmt.Printf("%T\n", two(int32(5), 1+2))
	fmt.Printf("%T\n", two(I64(5), 1+2))
	fmt.Printf("%T\n", two(int64(5), 1+2))
	fmt.Printf("%T\n", two(In(5), 1+2))
	fmt.Printf("%T\n", two(int(5), 1+2))
	fmt.Printf("%T\n", two(float32(5), 1+2))
	fmt.Printf("%T\n", two(float64(5), 1+2))
	fmt.Printf("%T\n", two(complex64(5), 1+2))
	fmt.Printf("%T\n", two(complex128(5), 1+2))
}
