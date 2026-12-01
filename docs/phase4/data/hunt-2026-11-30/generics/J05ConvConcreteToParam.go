package main

import "fmt"

type Num interface{ ~int | ~int8 | ~float64 }

func From[U Num](x int) U      { return U(x) }
func To[T Num](x T) float64    { return float64(x) }
func Twice[T Num](x T) T       { return T(2) * x }

func main() {
	fmt.Println(From[int8](300), From[float64](3), To(int8(-2)), To(2.5), Twice(int8(100)), Twice(1.25))
}
