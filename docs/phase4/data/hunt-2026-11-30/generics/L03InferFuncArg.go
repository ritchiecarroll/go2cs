package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Apply[A, B any](f func(A) B, a A) B { return f(a) }

func Twice[T any](f func(T) T) func(T) T { return func(x T) T { return f(f(x)) } }

func main() {
	fmt.Println(Apply(strconv.Itoa, 3), Apply(strings.ToUpper, "x"), Apply(func(x float64) int { return int(x) }, 2.7))
	fmt.Println(Twice(strings.TrimSpace)("  a  "), Twice(func(i int) int { return i * 3 })(2))
	n, err := Apply(strconv.Atoi, "12")
	_ = n
	_ = err
}
