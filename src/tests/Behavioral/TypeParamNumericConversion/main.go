package main

import "fmt"

type Num interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64
}

type Celsius float64
type Small int8
type ID uint16

// A value converted INTO a type parameter whose set holds a float.
func From[U Num](x int) U                   { return U(x) }
func FromNamed[U Num](c Celsius) U          { return U(c) }
func FromSmall[U Num](s Small) U            { return U(s) }
func FromPtr[U Num](p uintptr) U            { return U(p) }
func FromF32[U Num](f float32) U            { return U(f) }
func FromU64[U Num](u uint64) U             { return U(u) }
func Conv[U, T Num](x T) U                  { return U(x) }
func ConvInt[U ~int | ~int64, T Num](x T) U { return U(x) }

// A type-parameter value converted OUT to a basic type.
func ToInt[T Num](x T) int                 { return int(x) }
func ToU8[T Num](x T) uint8                { return uint8(x) }
func ToF32[T ~int | ~int64](x T) float32   { return float32(x) }
func ToF64[T ~uint8 | ~int16](x T) float64 { return float64(x) }

func Avg[T Num](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s / T(len(xs))
}

func Half[T ~float32 | ~float64](x T) T { return x * T(0.5) }

func Scale[T ~int | ~int64](x T, f float64) T { return T(float64(x) * f) }

func Mean[T ~int | ~float64](xs ...T) float64 {
	var s T
	for _, x := range xs {
		s += x
	}
	return float64(s) / float64(len(xs))
}

func main() {
	fmt.Println(From[float64](3), From[int8](300), From[Celsius](-2), From[uint8](-1))
	fmt.Println(FromNamed[int](-7.9), FromNamed[float32](2.5), FromNamed[Small](100.2))
	fmt.Println(FromSmall[float64](-3), FromSmall[uint16](-1), FromSmall[Celsius](5))
	fmt.Println(FromPtr[float64](12), FromPtr[int32](40), FromF32[int](-2.75), FromF32[float64](0.25))
	fmt.Println(FromU64[float64](1<<63), FromU64[int8](300))
	fmt.Println(Conv[int](2.9), Conv[uint8](int64(511)), Conv[Small](int64(-129)), Conv[float32](int64(1<<40)))
	fmt.Println(Conv[int](float32(-1.5)), Conv[float64](Small(-8)), Conv[Celsius](ID(65535)), Conv[ID](Celsius(3.7)))
	fmt.Println(Conv[uint32](int8(-1)), Conv[float32](uint64(1<<64-1)), Conv[int64](float32(-1e9)))
	fmt.Println(ConvInt[int](-6.5), ConvInt[int64](Small(-2)), ConvInt[int](uint8(9)))
	fmt.Println(ToInt(-3.99), ToInt(Celsius(8.5)), ToInt(uint8(200)), ToInt(Small(-4)))
	fmt.Println(ToU8(7.9), ToU8(Small(-1)), ToU8(ID(513)))
	fmt.Println(ToF32(-5), ToF32(int64(1<<53+1)), ToF64(uint8(250)), ToF64(int16(-2)))
	fmt.Println(Avg([]int{1, 2, 4}), Avg([]float64{1, 2, 4}), Avg([]Celsius{3, 4}))
	fmt.Println(Half(3.0), Half[float32](1), Scale(10, 0.25), Scale[int64](7, 1.5))
	fmt.Println(Mean(1, 2), Mean(1.5, 2.5, 3.5))
}
