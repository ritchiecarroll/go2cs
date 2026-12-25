package main

import (
	"fmt"
	"math"
)

//go:noinline
func id(f float64) float64 { return f }

//go:noinline
func id32(f float32) float32 { return f }

type level uint32
type cell int32

func main() {
	for _, f := range []float64{-1, -1.5, -0.5, 300, -129, 70000, 1 << 31, 1 << 32, -(1 << 32), 5e9, -5e9, 1 << 40, 1 << 63, 1 << 64, 1e300, -1e300, math.Inf(1), math.Inf(-1), math.NaN()} {
		f = id(f)
		fmt.Println(f, "int8", int8(f), "int16", int16(f), "int32", int32(f), "int64", int64(f), "int", int(f), "uint8", uint8(f), "uint16", uint16(f), "uint32", uint32(f), "uint64", uint64(f), "uint", uint(f), "uintptr", uintptr(f), "defined", level(f), cell(f))
	}
	for _, f := range []float32{-1, 1 << 31, 1 << 32, float32(math.NaN())} {
		f = id32(f)
		fmt.Println("32:", f, "int32", int32(f), "int64", int64(f), "uint8", uint8(f), "uint32", uint32(f), "uint64", uint64(f))
	}
}
