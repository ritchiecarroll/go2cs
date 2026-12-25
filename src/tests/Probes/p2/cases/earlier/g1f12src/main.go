package main

import "fmt"

func sw[T ~[2]int](x any) {
	switch v := x.(type) {
	case T:
		v[0] = 9
		fmt.Println("type switch write:", v, x)
	}
}

func swRet[T ~[2]int](x any) T {
	switch v := x.(type) {
	case T:
		return v
	}
	var zero T
	return zero
}

func swAddr[T ~[2]int](x any) {
	switch v := x.(type) {
	case T:
		p := &v
		(*p)[0] = 8
		fmt.Println("type switch addressed:", v, x)
	}
}

func asrt[T ~[2]int](x any) {
	v := x.(T)
	v[0] = 7
	w, _ := x.(T)
	w[1] = 6
	fmt.Println("assertion write:", v, w, x)
}

func loop[T ~[2]int](start T) {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	fmt.Print("for clause:")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	sw[[2]int]([2]int{1, 2})
	fmt.Println("switch return:", swRet[[2]int]([2]int{3, 4}))
	swAddr[[2]int]([2]int{1, 2})
	asrt[[2]int]([2]int{1, 2})
	loop([2]int{0, 5})
}
