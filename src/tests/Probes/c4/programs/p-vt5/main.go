package main

import "fmt"

type L[T any] []T
type G[T any] []func(...T) T

func main() {
	l := L[func(...int) int]{func(a ...int) int { return len(a) }}
	fmt.Println(l[0](1, 2))
	g := G[int]{func(a ...int) int { return len(a) }}
	g = append(g, func(a ...int) int { return a[0] })
	fmt.Println(g[0](1, 2), g[1](7, 8))
}
