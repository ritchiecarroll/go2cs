package main

import "fmt"

type Integer interface{ ~int | ~int64 | ~uint8 }
type Float interface{ ~float32 | ~float64 }
type Number interface{ Integer | Float }

func Sum[T Number](xs ...T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func Half[T Integer](x T) T { return x / 2 }

func main() {
	fmt.Println(Sum(1, 2, 3), Sum(1.5, 2), Sum[uint8](200, 100), Half(int64(7)), Half(uint8(255)))
}
