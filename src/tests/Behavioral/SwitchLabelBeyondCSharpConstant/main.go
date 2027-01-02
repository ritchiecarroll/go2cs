package main

import (
	"fmt"
	"math"
)

type word uint

const allOnes = ^uint(0)

const top = math.MaxInt64

// A case label that Go folds to a constant is not always one C# accepts in a case label: a conversion of a
// constant C# declares as a field, or a complement at Go's int or uint width.

func widestLabels(v uint64) string {
	switch v {
	case uint64(math.MaxUint64) - 1:
		return "max - 1"
	case uint64(math.MaxUint64):
		return "max"
	case 0:
		return "zero"
	}

	return "no case"
}

func complementLabels(v int) string {
	switch v {
	case ^int(0):
		return "^int(0)"
	case ^int(1):
		return "^int(1)"
	case ^0 - 5:
		return "^0 - 5"
	case 0:
		return "zero"
	}

	return "no case"
}

func unsignedComplementLabels(v uint) string {
	switch v {
	case ^uint(0):
		return "^uint(0)"
	case ^uint(0) - 1:
		return "^uint(0) - 1"
	case allOnes >> 1:
		return "allOnes >> 1"
	}

	return "no case"
}

func definedLabels(v word) string {
	switch v {
	case ^word(0):
		return "^word(0)"
	case word(allOnes) - 1:
		return "word(allOnes) - 1"
	case 3:
		return "three"
	}

	return "no case"
}

func signedLabels(v int64) string {
	switch v {
	case int64(top) - 1:
		return "top - 1"
	case -int64(top):
		return "-top"
	case -(1 << 40):
		return "-(1 << 40)"
	}

	return "no case"
}

// Another package's untyped constant, beside a typed one and with no conversion in the Go source.

const flag uint16 = 1 << 15

func flaggedLabels(v uint16) string {
	switch v {
	case math.MaxInt8 | flag:
		return "MaxInt8 | flag"
	}

	return "no case"
}

func plainLabels(v int) string {
	switch v {
	case ^0:
		return "^0"
	case ^5:
		return "^5"
	case 1 << 4:
		return "1 << 4"
	case -(7):
		return "-(7)"
	}

	return "no case"
}

func main() {
	for _, v := range []uint64{0, 1, math.MaxUint64 - 1, math.MaxUint64} {
		fmt.Println("widest", v, widestLabels(v))
	}

	for _, v := range []int{0, -1, -2, -6, 7} {
		fmt.Println("complement", v, complementLabels(v))
	}

	for _, v := range []uint{0, ^uint(0), ^uint(0) - 1, ^uint(0) >> 1} {
		fmt.Println("unsigned complement", v, unsignedComplementLabels(v))
	}

	for _, v := range []word{0, 3, ^word(0), ^word(0) - 1} {
		fmt.Println("defined", v, definedLabels(v))
	}

	for _, v := range []int64{0, math.MaxInt64 - 1, -math.MaxInt64, -(1 << 40)} {
		fmt.Println("signed", v, signedLabels(v))
	}

	for _, v := range []uint16{math.MaxInt8, math.MaxInt8 | flag} {
		fmt.Println("flagged", v, flaggedLabels(v))
	}

	for _, v := range []int{0, -1, -6, 16, -7} {
		fmt.Println("plain", v, plainLabels(v))
	}
}
