package main

import (
	"fmt"
	"math"
)

type Kind uint8

type Word uint

const KB = 1024

const name = "go"

const word Word = 3

func same[T comparable](a, b T) bool {
	return a == b
}

func labelMixedNumbers(v bool) string {
	switch v {
	case 1 == 1.0:
		return "1 == 1.0"
	}

	return "no case"
}

func labelNamedString(v bool) string {
	switch v {
	case name == "go":
		return "name == go"
	}

	return "no case"
}

func labelNamedNumber(v bool) string {
	switch v {
	case KB == 1:
		return "KB == 1"
	}

	return "no case"
}

const p, q bool = true, false

const lo, hi uint8 = 1, 4

func labelTypedBools(v bool) string {
	switch v {
	case p && q:
		return "p && q"
	}

	return "no case"
}

func labelTypedBits(v uint8) string {
	switch v {
	case lo | hi:
		return "lo | hi"
	case hi &^ lo:
		return "hi &^ lo"
	case 2:
		return "two"
	}

	return "no case"
}

func labelMaxUint64(v uint64) string {
	switch v {
	case uint64(math.MaxUint64) - 1:
		return "max - 1"
	case 7:
		return "seven"
	}

	return "no case"
}

func labelComplement(v int) string {
	switch v {
	case ^int(0):
		return "^int(0)"
	case 7:
		return "seven"
	}

	return "no case"
}

func main() {
	for _, v := range []bool{false, true} {
		fmt.Println(v, labelMixedNumbers(v), labelNamedString(v), labelNamedNumber(v))
	}

	fmt.Println(labelMaxUint64(math.MaxUint64-1), labelMaxUint64(7), labelMaxUint64(8))
	fmt.Println(labelComplement(-1), labelComplement(7), labelComplement(8))

	fmt.Println(labelTypedBools(false), labelTypedBools(true), labelTypedBits(5), labelTypedBits(4), labelTypedBits(2), labelTypedBits(3))

	var t5 uint64 = 123456789.0 * 1000
	fmt.Println("t5", t5)

	var t6 float32 = ^0
	fmt.Println("t6", t6)

	var t7 Kind = (1 << 40) >> 38
	fmt.Println("t7", t7)

	const c8 = word * 5000000000
	fmt.Printf("c8 %T %v\n", c8, c8)

	v := "ab"
	fmt.Println("same", same(v, "a"+"b"), same(v, "a"+"c"))
}
