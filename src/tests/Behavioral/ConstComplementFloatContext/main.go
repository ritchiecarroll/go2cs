package main

import "fmt"

// `^` takes an integer constant whatever type the context gives the result: Go complements the integer and
// converts the result.

func declared() {
	var a float32 = ^0
	var b float64 = ^0
	var c float64 = ^5 + 1
	var d float32 = -(^0)
	var e float64 = ^0 * 2.5
	var f complex128 = ^0

	fmt.Println(a, b, c, d, e, f)
}

func converted() {
	a := float64(^0)
	b := float32(^7)
	c := float64(^(2 + 3))

	fmt.Println(a, b, c)
	fmt.Printf("%T %T %T\n", a, b, c)
}

func wide() {
	var a float64 = ^0x7FFFFFFF
	var b float64 = ^0xFFFFFFFF
	var c float64 = ^(1 << 40)

	fmt.Println(a, b, c)
}

func argument(v float64, w float32) string {
	return fmt.Sprint(v, w)
}

func integers() {
	var a int = ^0
	var b int64 = ^5
	var c uint8 = ^0 & 0xF

	fmt.Println(a, b, c)
}

func main() {
	declared()
	converted()
	wide()
	fmt.Println(argument(^0, ^1))
	integers()
}
