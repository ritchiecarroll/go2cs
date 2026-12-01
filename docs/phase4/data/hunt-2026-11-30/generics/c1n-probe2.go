package main

import (
	"fmt"
	"time"
)

type Count int
type Celsius float64

func toCount[T ~int | ~int64 | ~float64](v T) Count       { return Count(v) }
func toCelsius[T ~int | ~float64](v T) Celsius            { return Celsius(v) }
func toDur[T ~int | ~int64 | ~float64](v T) time.Duration { return time.Duration(v) * time.Millisecond }
func intToCount[T ~int | ~int64](v T) Count               { return Count(v) }
func intToDur[T ~int | ~int64](v T) time.Duration         { return time.Duration(v) }
func isOne[T ~int | ~float64 | ~complex128](v T) bool     { return v == 1 }
func isZeroC[T ~complex64 | ~complex128](v T) bool        { return v == 0 }
func scaleC[T ~float64 | ~complex128](v T) T              { return v*2 + 1 }

func main() {
	fmt.Println(toCount(3.9), toCelsius(7), toDur(1.5), intToCount(int64(4)), intToDur(5))
	fmt.Println(isOne(1), isOne(1.0), isOne(complex(1, 0)), isZeroC(complex(0, 0)), scaleC(1.5), scaleC(complex(1, 1)))
}
