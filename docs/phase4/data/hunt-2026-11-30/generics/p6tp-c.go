package main

import "fmt"

type Num interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64
}

type Celsius float64
type Small int8
type ID uint16

// 1: an integer-only source into a target that holds a float.
func IF[U Num, T ~int8 | ~int16](x T) U { return U(x) }

// 2: a float-only source into an integer-only target.
func FI[U ~int | ~int64 | ~uint8, T ~float32 | ~float64](x T) U { return U(x) }

// 3: an integer-only source into an integer-only target of the other sign.
func II[U ~uint16 | ~int64, T ~int8 | ~uint32](x T) U { return U(x) }

// 5: a type parameter converted to a NAMED numeric type.
func ToC[T Num](x T) Celsius { return Celsius(x) }
func ToS[T Num](x T) Small   { return Small(x) }
func ToID[T Num](x T) ID     { return ID(x) }

// 6: to the other basic kinds.
func ToI64[T Num](x T) int64     { return int64(x) }
func ToU[T Num](x T) uint        { return uint(x) }
func ToUP[T Num](x T) uintptr    { return uintptr(x) }
func ToF32[T Num](x T) float32   { return float32(x) }
func ToF64[T Num](x T) float64   { return float64(x) }
func ToC128[T Num](x T) complex128 { return complex(float64(x), 0) }

// 11: a single-kind set.
func One[T ~float64](x T) (int, float32, uint8) { return int(x), float32(x), uint8(x) }

// 12: inside a closure and a method of a generic type.
type Acc[T Num] struct{ sum T }

func (a *Acc[T]) Add(x int) { a.sum += T(x) }
func (a Acc[T]) Mean(n int) float64 { return float64(a.sum) / float64(n) }

func Map[U, T Num](xs []T) []U {
	f := func(x T) U { return U(x) }
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// 13: a basic unsigned and a named unsigned value into the parameter.
func FromU8[U Num](b uint8) U  { return U(b) }
func FromU[U Num](u uint) U    { return U(u) }
func FromID[U Num](i ID) U     { return U(i) }
func FromI64[U Num](i int64) U { return U(i) }
func FromF64[U Num](f float64) U { return U(f) }

func main() {
	fmt.Println(IF[float64](int8(-1)), IF[float32](int16(-300)), IF[uint8](int8(-1)), IF[Celsius](int8(-5)))
	fmt.Println(FI[int](-2.9), FI[int64](float32(7.5)), FI[uint8](258.7))
	fmt.Println(II[uint16](int8(-1)), II[int64](uint32(4000000000)), II[int64](int8(-7)))
	fmt.Println(ToC(-3), ToC(uint8(200)), ToC(float32(0.5)), ToS(300.7), ToS(uint16(200)), ToID(-1.0), ToID(int8(-1)))
	fmt.Println(ToI64(-2.5), ToI64(uint64(1<<63)), ToU(int8(-1)), ToU(3.9), ToUP(Small(-1)) == ^uintptr(0), ToUP(9.5))
	fmt.Println(ToF32(uint64(1<<64-1)), ToF32(int64(-(1<<53)-1)), ToF64(int8(-1)), ToF64(ID(7)), ToF64(float32(0.1)), ToC128(Small(-2)))
	fmt.Println(One(Celsius(-7.9)))
	var a Acc[float32]
	a.Add(-3)
	a.Add(4)
	var b Acc[uint8]
	b.Add(-1)
	fmt.Println(a.sum, a.Mean(2), b.sum, b.Mean(1))
	fmt.Println(Map[float64]([]int8{-1, 2}), Map[int8]([]float64{-1.9, 300.5}), Map[Small]([]ID{255, 256}))
	fmt.Println(FromU8[float64](255), FromU8[int8](255), FromU[float64](1<<63), FromU[int8](1<<63+5), FromID[float32](65535), FromID[int8](65535))
	fmt.Println(FromI64[float32](-(1<<40)), FromI64[uint8](-1), FromF64[int](-0.9), FromF64[float32](0.1), FromF64[uint8](255.9))
}
