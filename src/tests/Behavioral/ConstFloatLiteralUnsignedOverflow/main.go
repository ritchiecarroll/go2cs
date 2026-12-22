package main

import "fmt"

// A float literal that holds an integer is an integer constant in an integer context, and Go computes the
// product exactly at the target's width.

func declared() {
	var a uint64 = 123456789.0 * 1000
	var b uint32 = 65536.0 * 65535
	var c uint64 = 1e9 * 1000
	var d uint = 123456789 * 1000.0
	var e uintptr = 2e9 + 2e9

	fmt.Println(a, b, c, d, e)
}

func converted() {
	a := uint64(123456789.0 * 1000)
	b := uint32(65536.0 * 65535)
	c := uint64(1e9*1000) + 1

	fmt.Println(a, b, c)
	fmt.Printf("%T %T %T\n", a, b, c)
}

func argument(v uint64, w uint32) string {
	return fmt.Sprint(v, w)
}

func signed() {
	var a int64 = 123456789.0 * 1000
	var b int = 123456789.0 * 1000
	var c int64 = -123456789.0 * 1000

	fmt.Println(a, b, c)
}

func inRange() {
	var a uint64 = 3.0 + 4
	var b uint32 = 1e3 * 1000
	var c float64 = 123456789.0 * 1000
	var d uint8 = 2.0 * 100

	fmt.Println(a, b, c, d)
}

func main() {
	declared()
	converted()
	fmt.Println(argument(123456789.0*1000, 65536.0*65535))
	signed()
	inRange()
}
