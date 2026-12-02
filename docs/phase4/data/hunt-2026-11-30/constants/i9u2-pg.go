package main

import "fmt"

const bias = 1023
const m = 0xfedcba9876543210
const low = 0xff

type Flags uint16

func kind(v interface{}) string {
	switch v.(type) {
	case int:
		return "int"
	case uint64:
		return "uint64"
	case uint8:
		return "uint8"
	case Flags:
		return "Flags"
	}
	return "other"
}

func main() {
	s := 53

	// A multiplicative operand with no parentheses, the constant second, and a count the converter can bound.
	fmt.Println(2*bias<<(s&63) < 0, 2*bias<<(s&63), bias*bias<<(s&63))
	var i interface{} = 2 * bias << (s & 63)
	fmt.Println(kind(i))

	// Bitwise operators with one typed operand keep the typed operand's type.
	var x uint64 = 0x0f0f0f0f0f0f0f0f
	var b uint8 = 0x3c
	var f Flags = 0x0ff0
	var n int = -2
	a1, a2, a3 := x&m, b|low, f^low
	fmt.Println(kind(x&m), kind(b|low), kind(f^low), kind(n&^low), kind(a1), kind(a2), kind(a3))
	fmt.Println(x&m, m&x, x|m, x^m, x&^m, b&low, low&b, f|low, n&low, n|low, n^low, n&^low)
	x &= m
	b |= low
	n ^= low
	fmt.Println(x, b, n, ^low&n, m&^low&x)
}
