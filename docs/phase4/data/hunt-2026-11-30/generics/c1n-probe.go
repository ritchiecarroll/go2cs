package main

import (
	"fmt"
	"time"
)

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}
type Integer interface{ Signed | Unsigned }
type Float interface{ ~float32 | ~float64 }
type Number interface{ Integer | Float }
type Complex interface{ ~complex64 | ~complex128 }
type Scalar interface{ Number | Complex }
type Count int
type Celsius float64

func toCount[T Number](v T) Count           { return Count(v) }
func toCelsius[T Number](v T) Celsius       { return Celsius(v) }
func toDur[T Number](v T) time.Duration     { return time.Duration(v) * time.Millisecond }
func toU8[T Number](v T) uint8              { return uint8(v) }
func toF32[T Number](v T) float32           { return float32(v) }
func intToCount[T Integer](v T) Count       { return Count(v) }
func half[T Number](v T) T                  { return v / 2 }
func neg[T Number](v T) T                   { return -v }
func abs[T Number](v T) T {
	if v < 0 {
		return -v
	}
	return v
}
func sum[T Number](xs ...T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}
func avg[T Number](xs []T) float64 { return float64(sum(xs...)) / float64(len(xs)) }
func clamp[T Number](v, lo, hi T) T { return min(max(v, lo), hi) }
func inc[T Number](v T) T {
	v++
	return v
}
func mod[T Integer](v T) T      { return v % 3 }
func shl[T Integer](v T) T      { return v<<2 | 1 }
func isOne[T Scalar](v T) bool  { return v == 1 }
func pct[T Float](v T) T        { return v * 0.01 }
func fromF[T Number](f float64) T { return T(f) }
func signedToU[T Signed, U Unsigned](v T) U { return U(v) }
func sw[T Number](v T) string {
	switch v {
	case 0:
		return "zero"
	case 1:
		return "one"
	}
	return "many"
}

func main() {
	fmt.Println(toCount(3.9), toCount(int8(-2)), toCelsius(7), toCelsius(float32(0.5)), toDur(1.5), toDur(uint8(3)))
	fmt.Println(toU8(300), toU8(-1.5), toU8(Celsius(255.9)), toF32(1<<24+1), toF32(0.1), intToCount(uint64(1<<63)))
	fmt.Println(half(7), half(-7), half(7.0), half(Count(9)), neg(int8(-128)), neg(2.5), abs(-3), abs(Celsius(-1.5)))
	fmt.Println(sum(1, 2, 3), sum(0.1, 0.2), avg([]int{1, 2}), clamp(5, 1, 3), clamp(Celsius(-4), -1, 1), inc(int8(127)), inc(1.5))
	fmt.Println(mod(-7), mod(uint8(200)), shl(int8(33)), isOne(1), isOne(1.0), isOne(complex(1, 0)), isOne(Count(2)))
	fmt.Println(pct(float32(50)), pct(Celsius(250)), fromF[int](-2.9), fromF[uint8](3.9), fromF[Celsius](1.25), signedToU[int8, uint16](-1))
	fmt.Println(sw(0), sw(1.0), sw(Count(5)), sw(uint8(1)))
}
