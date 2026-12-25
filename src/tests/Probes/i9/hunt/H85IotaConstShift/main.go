package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

type Flag uint8

const (
	FA Flag = 1 << iota
	FB
	FC
	_
	FE
)

const (
	KB = 1 << (10 * (iota + 1))
	MB
	GB
	TB
)

const (
	x0, y0 = iota, iota * 10
	x1, y1
)

func main() {
	fmt.Println(Sunday, Monday, Tuesday)
	fmt.Printf("%T %v\n", Tuesday, Tuesday)
	fmt.Println(FA, FB, FC, FE, FA|FE, ^FA)
	fmt.Println(KB, MB, GB, TB)
	fmt.Println(x0, y0, x1, y1)
	fmt.Printf("%T %T\n", KB, FE)
	const big = 1 << 70
	fmt.Println(big>>65, float64(big))
	fmt.Println(int8(-1)<<7, uint8(1)<<7)
}
