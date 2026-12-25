package main

import "fmt"

var B = trace("B", C*2)
var D, E = pairOf("DE")
var log []string
var reg = map[string]int{}

func compute() int { log = append(log, "compute"); return base + 1 }

var base = 2

func init() { log = append(log, "b.init"); reg["b"] = len(reg) }

func locB() any {
	type item struct{ a int }
	return item{1}
}
func locC() any {
	type item struct{ b string }
	return item{"x"}
}
func locGen[T any](v T) any {
	type item struct{ v T }
	return item{v}
}
func pairOf(s string) (string, string) { log = append(log, s); return s[:1], s[1:] }
func late()                            { fmt.Print("late ") }
