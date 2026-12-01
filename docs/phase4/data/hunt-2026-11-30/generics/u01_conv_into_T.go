package main

import "fmt"

type Num interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

type Celsius float64
type Small int8

func From[U Num](x int) U { return U(x) }

func Conv[U, T Num](x T) U { return U(x) }

func Avg[T Num](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s / T(len(xs))
}

func Half[T ~float32 | ~float64](x T) T { return x * T(0.5) }

func Scale[T ~int | ~int64](x T, f float64) T { return T(float64(x) * f) }

func main() {
	fmt.Println(From[float64](3), From[int8](300), From[Celsius](-2), From[uint8](-1))
	fmt.Println(Conv[int](2.9), Conv[uint8](int64(511)), Conv[Small](int64(-129)), Conv[float32](int64(1<<40)))
	fmt.Println(Conv[int](float32(-1.5)))
	fmt.Println(Avg([]int{1, 2, 4}), Avg([]float64{1, 2, 4}), Avg([]Celsius{3, 4}))
	fmt.Println(Half(3.0), Half[float32](1), Scale(10, 0.25), Scale[int64](7, 1.5))
}
