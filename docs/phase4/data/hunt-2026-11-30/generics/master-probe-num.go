package main

import "fmt"

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}
type Integer interface{ Signed | Unsigned }
type Float interface{ ~float32 | ~float64 }
type Number interface{ Integer | Float }
type Direct interface{ ~int | ~float64 }
type Wrapped interface{ Direct }

func isZero[T Number](v T) bool { return v == 0 }
func double[T Number](v T) T    { return v * 2 }
func clamp[T Number](v T) T {
	if v > 100 {
		return 100
	}
	return v
}
func sum[T Number](vs ...T) T {
	var s T
	for _, v := range vs {
		s += v
	}
	return s
}
func inc[T Integer](v T) T { return v + 1 }
func abs[T Signed | Float](v T) T {
	if v < 0 {
		return -v
	}
	return v
}
func isZeroD[T Direct](v T) bool  { return v == 0 }
func doubleD[T Direct](v T) T     { return v * 2 }
func isZeroW[T Wrapped](v T) bool { return v == 0 }
func doubleW[T Wrapped](v T) T    { return v * 2 }
func half[T Float](v T) T         { return v / 2 }

func main() {
	fmt.Println(isZero(0), isZero(1.5), double(21), double(1.25), clamp(250), clamp(7.5))
	fmt.Println(sum(1, 2, 3), sum(1.5, 2.5), inc(uint8(255)), abs(-3), abs(-2.5))
	fmt.Println(isZeroD(0), doubleD(4), isZeroW(0), doubleW(2.5), half(float32(3)))
}
