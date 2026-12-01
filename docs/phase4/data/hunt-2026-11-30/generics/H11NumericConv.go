package main

import "fmt"

type Num interface {
	~int | ~int8 | ~uint8 | ~float64 | ~int64
}

func Conv[U, T Num](x T) U { return U(x) }

type Celsius float64

func main() {
	fmt.Println(Conv[int8](300), Conv[uint8](-1), Conv[int](3.99), Conv[int](-3.99))
	fmt.Println(Conv[float64](int8(-128)), Conv[int64](Celsius(2.5)), Conv[Celsius](7))
	fmt.Printf("%T %v\n", Conv[Celsius](int8(3)), Conv[Celsius](int8(3)))
	var big int64 = 1 << 40
	fmt.Println(Conv[int8](big+5), Conv[uint8](big-1))
}
