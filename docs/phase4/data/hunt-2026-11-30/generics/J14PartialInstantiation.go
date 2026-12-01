package main

import "fmt"

type Num interface{ ~int | ~int64 | ~float64 | ~float32 }

func Convert[To, From Num](f From) To { return To(f) }

func Sum[R Num, T Num](xs ...T) R {
	var r R
	for _, x := range xs {
		r += R(x)
	}
	return r
}

func main() {
	fmt.Println(Convert[float64](3), Convert[int](2.9), Convert[float32](int64(7)))
	fmt.Printf("%T %v\n", Sum[float64](1, 2, 3), Sum[float64](1, 2, 3))
	fmt.Printf("%T %v\n", Sum[int](1.5, 2.5), Sum[int](1.5, 2.5))
}
