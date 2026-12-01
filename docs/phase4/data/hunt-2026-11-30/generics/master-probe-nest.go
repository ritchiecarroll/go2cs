package main

import "fmt"

type Ints interface{ ~[]int }
type Ints2 interface{ Ints }
type Signed interface{ ~int | ~int64 }
type Float interface{ ~float32 | ~float64 }
type Number interface{ Signed | Float }
type Maps interface{ ~map[string]int }
type Maps2 interface{ Maps }

func sumS[T Ints2](t T) int {
	n := len(t) + t[0]
	for _, v := range t {
		n += v
	}
	t = append(t, 9)
	return n + len(t[1:])
}

func toF[T Number](v T) float64 { return float64(v) }
func toI[T Number](v T) int     { return int(v) }
func from[T Number](n int) T    { return T(n) }
func conv[T, U Number](v T) U   { return U(v) }
func neg[T Number](v T) T       { return -v }
func add[T Number](a, b T) T    { return a + b }
func zero[T Number]() T         { var z T; return z }
func lit[T Number]() []T        { return []T{1, 2, 3} }
func cmpz[T Number](v T) bool   { return v != 0 && v >= 1 }
func getM[T Maps2](m T) int     { return m["a"] + len(m) }

func main() {
	fmt.Println(sumS([]int{1, 2, 3}), toF(3), toI(2.9), from[float64](7), conv[int, float32](5))
	fmt.Println(neg(4), add(1.5, 2), zero[int64](), lit[float32](), cmpz(2), getM(map[string]int{"a": 5}))
}
