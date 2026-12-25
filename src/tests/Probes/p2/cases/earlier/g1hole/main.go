package main

import "fmt"

var g [2]int

func mutate() { g[0] = 9 }

func show[T ~[2]int](t T) int {
	mutate()
	return t[0]
}

func sum[T ~[2]int](a T) (s int) {
	for _, x := range a {
		s += x
	}
	return
}

func sumWrites[T ~[2]int](a T) (s int) {
	for i, x := range a {
		a[1-i] = 100
		s += x
	}
	return
}

func sumCalls[T ~[2]int](a T) (s int) {
	for _, x := range a {
		mutate()
		s += x
	}
	return
}

func scale[T ~[2]int](a T, k int) T {
	var f T
	for i := range a {
		f[i] = a[i] * k
	}
	return f
}

func pass[T ~[2]int](t T) int { return show(t) }

func main() {
	fmt.Println(show(g), g[0])
	g = [2]int{1, 2}
	fmt.Println(sum(g), sumWrites(g), g)
	g = [2]int{1, 2}
	fmt.Println(sumCalls(g), g)
	g = [2]int{1, 2}
	fmt.Println(scale(g, 3))
	g = [2]int{1, 2}
	fmt.Println(pass(g), g)
}
