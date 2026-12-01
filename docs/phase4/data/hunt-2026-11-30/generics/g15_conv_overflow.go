package main

import "fmt"

type Integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~int | ~uint
}

func Add[T Integer](a, b T) T { return a + b }
func Neg[T Integer](a T) T    { return -a }
func Shl[T Integer](a T, n uint) T { return a << n }
func Div[T Integer](a, b T) T { return a / b }
func Max[T Integer]() T {
	var z T
	return ^z
}

func main() {
	fmt.Println(Add[int8](127, 1), Add[uint8](255, 1), Add[uint16](65535, 2))
	fmt.Println(Neg[int8](-128), Neg[uint32](1))
	fmt.Println(Shl[int8](1, 7), Shl[uint8](3, 7), Shl[int32](1, 40))
	fmt.Println(Div[int8](-128, -1), Div[int](-7, 2))
	fmt.Println(Max[uint8](), Max[int16](), Max[uint64]())
}
