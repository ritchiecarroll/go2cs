package main

import "fmt"

type Float interface{ ~float32 | ~float64 }

func Sum[T Float](xs ...T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func Div[T Float](a, b T) T { return a / b }
func Mul3[T Float](a, b, c T) T { return a * b * c }

func main() {
	fmt.Println(Sum[float32](0.1, 0.2, 0.3), Sum(0.1, 0.2, 0.3))
	fmt.Println(Div[float32](1, 3), Div(1.0, 3))
	fmt.Println(Mul3[float32](16777216, 1, 1)+1, Mul3[float32](1e20, 1e20, 1))
	x := Div[float32](1, 0)
	fmt.Println(x, -x, Div[float32](0, 0) == Div[float32](0, 0))
	fmt.Printf("%v %g %.10f\n", Sum[float32](1.1), Sum[float32](1.1), Sum[float32](1.1))
}
