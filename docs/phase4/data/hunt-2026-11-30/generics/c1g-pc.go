package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Number interface{ ~int | ~int8 | ~float64 }
type MyC complex128
type Celsius float64

func declNum[T Number](v T) bool { var o T = 1; return v == o }
func declVal[T Cplx](v, w T) bool { var o T = w; return v == o }
func declZero[T Cplx](v T) bool { var o T; return v == o }

func main() {
	fmt.Println(declNum(1), declNum(int8(2)), declNum(1.0), declNum(Celsius(1)))
	fmt.Println(declVal(complex(1, 0), complex(1, 0)), declVal(complex64(1i), complex64(2i)), declVal(MyC(1), MyC(1)))
	fmt.Println(declZero(complex(0, 0)), declZero(complex64(1)), declZero(MyC(0)))
}
