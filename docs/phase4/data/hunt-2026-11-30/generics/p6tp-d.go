package main

import "fmt"

type Duration int64
type Celsius float64

const Second Duration = 1000

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Float interface{ ~float32 | ~float64 }

func Seconds[T Integer](n T) Duration { return Duration(n) * Second }

func Degrees[T Float](x T) Celsius { return Celsius(x) }

func Whole[T Float](x T) Duration { return Duration(x) }

func Back[T Integer](d Duration) T { return T(d / Second) }

func main() {
	fmt.Println(Seconds(3), Seconds(int8(-2)), Seconds(uint8(255)), Degrees(float32(0.5)), Whole(-2.9), Back[int8](3000), Back[uint16](-1000))
}
