package main

import "fmt"

func sw[T ~string](t T) int {
	switch {
	case t == "a":
		return 1
	case t > "m":
		return 2
	}
	return 0
}

func swn[T ~int | ~float64](v T) int {
	switch {
	case v == 5:
		return 1
	case v > 7:
		return 2
	}
	return 0
}

func ifs[T ~string](t T) bool { return t == "a" || t > "m" }

func main() {
	fmt.Println(sw("a"), sw("z"), swn(5), swn(9.5), ifs("b"))
}
