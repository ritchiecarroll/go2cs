// Package-level variables and functions named like builtin functions.
package main

import "fmt"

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

func main() {
	m := map[string]int{"k": 1}
	fmt.Println(len("abc"), cap(4), append(1, 2), min(3, 4), max(1, 2, 3), clear(m), m)
	fmt.Println(new(3), copy("a", "b"), recover(), close(5), delete(m, "k"), m, real(1), panic(1), print(1, 2))
}
