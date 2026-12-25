package main

import "fmt"

type flag bool

func isTrue[T ~bool](v T) bool  { return v == true }
func notTrue[T ~bool](v T) bool { return v != true }

func sw[T ~bool](v T) string {
	switch v {
	case true:
		return "on"
	case false:
		return "off"
	}
	return "neither"
}

func eqAny[T ~bool | ~int](v, w T) bool { return v == w }

func main() {
	fmt.Println(isTrue(true), isTrue(flag(true)), notTrue(flag(true)))
	fmt.Println(sw(true), sw(flag(true)), sw(flag(false)))
}
