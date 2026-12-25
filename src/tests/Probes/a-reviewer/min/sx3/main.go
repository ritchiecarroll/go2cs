// Builtin names declared again at package level: every use in the package means the package's own.
package main

import "fmt"

type error interface{ Fail() string }
type any struct{ v int }
type failure struct{}

func (failure) Fail() string { return "failed" }

const true = 1 == 2
const iota = 100

var nil = 7
var len = func(s string) int { return 42 }
var print = fmt.Sprint

func new(n int) []int                          { return make([]int, n) }
func cap(x int) int                            { return x * 2 }
func append(a, b int) int                      { return a + b }
func panic(s int) int                          { return s + 1 }
func min(a, b int) int                         { return a * b }
func max(xs ...int) int                        { return -1 }
func clear(m map[string]int) int               { return 99 }
func copy(a, b string) string                  { return a + b }
func recover() string                          { return "not the builtin" }
func close(n int) int                          { return -n }
func delete(m map[string]int, k string) string { return "kept " + k }
func real(c int) int                           { return c + 1000 }

const (
	A = iota
	B
	C = iota + 1
)

func main() {
	var e error = failure{}
	a := any{5}
	m := map[string]int{"k": 1}
	fmt.Println("01", len("abc"), cap(4), append(1, 2), min(3, 4), max(1, 2, 3), clear(m), m)
	fmt.Println("02", new(3), copy("a", "b"), recover(), close(5), delete(m, "k"), m, real(1), panic(1))
	fmt.Println("03", true, !true, nil, nil+1, iota, A, B, C, e.Fail(), a.v, print(1, 2))
	if true {
		fmt.Println("04 true branch")
	} else {
		fmt.Println("04 else branch")
	}
	x := true
	for i := 0; i < 2 && !x; i++ {
		fmt.Println("05 loop", i, x == false, x || false)
	}
	var p *int
	fmt.Println("06", p == (*int)(p), nil == 7, fmt.Sprintf("%T %T %T", true, nil, a))
}
