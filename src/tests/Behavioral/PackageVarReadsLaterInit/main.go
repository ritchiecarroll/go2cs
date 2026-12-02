// Package-variable initialization guard: dependency order with side effects.
//
// Go initializes package variables in dependency order and, among the ready ones, in
// declaration order. A reads B, which is declared later, so B runs first, then A, then X.
// Each initializer prints, so the order of the effects is visible, not only the values.
package main

import "fmt"

var A = f("A", B+1)
var B = f("B", 1)
var X = f("X", 0)

func f(name string, v int) int {
	fmt.Println("init var", name, v)
	return v
}

func init() { fmt.Println("init", A, B, X) }

func main() {
	fmt.Println("main", A, B, X)
}
