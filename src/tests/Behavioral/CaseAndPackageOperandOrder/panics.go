// A division, a shift or an index that panics does so after the calls of its statement: gc runs the calls first. One that
// an earlier call, or a value put into an interface, holds panics in its place (inner, str, slice, assert).
package main

import "fmt"

func announce(n string) int { fmt.Println("  runs", n); return 10 }
func use(a ...any) int      { return len(a) }
func add(a, b int) int      { return a + b }

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func div(x, y int) int             { return add(x/y, announce("div")) }
func rem(x, y int) int             { return x%y + announce("rem") }
func shl(x, n int) int             { return x<<n + announce("shl") }
func ushl(x int, n uint) int       { return x<<n + announce("ushl") }
func str(s string, i int) int      { return use(s[i], announce("str")) }
func arr(i int) int                { a := [3]int{1, 2, 3}; return a[i] + announce("arr") }
func fdiv(x, y float64) int        { return use(x/y, announce("fdiv")) }
func conv(s []int) int             { return use([2]int(s), announce("conv")) }
func cmp(a, b any) int             { return use(a == b, announce("cmp")) }
func results(x, y int) (int, int)  { return x / y, announce("results") }
func cond(x, y int) bool           { return x > 0 && x/y == announce("cond") }
func after(x, y int) int           { return announce("after") + x/y }
func inner(x, y int) int           { return add(add(x/y, 1), announce("inner")) }
func opAssign(x, y int) int        { x /= y + announce("op") - 10; return x }
func lit(x, y int) []int           { return []int{x / y, announce("lit")} }
func key(m map[any]int, k any) int { return m[k] + announce("key") }
func slice(s []int, i int) int     { return len(s[i:]) + announce("slice") }
func assert(a any) int             { return a.(int) + announce("assert") }

func operations() {
	try("div", func() { fmt.Println(div(6, 3)); fmt.Println(div(1, 0)) })
	try("rem", func() { fmt.Println(rem(6, 4)); fmt.Println(rem(1, 0)) })
	try("shl", func() { fmt.Println(shl(6, 4)); fmt.Println(shl(1, -1)) })
	try("ushl", func() { fmt.Println(ushl(6, 4)) })
	try("str", func() { fmt.Println(str("abc", 1)); fmt.Println(str("abc", 5)) })
	try("arr", func() { fmt.Println(arr(1)); fmt.Println(arr(5)) })
	try("fdiv", func() { fmt.Println(fdiv(1, 0)) })
	try("conv", func() { fmt.Println(conv([]int{1, 2})); fmt.Println(conv([]int{1})) })
	try("cmp", func() { fmt.Println(cmp(1, 2)); fmt.Println(cmp([]int{1}, []int{1})) })
	try("results", func() { fmt.Println(results(6, 3)); fmt.Println(results(1, 0)) })
	try("cond", func() { fmt.Println(cond(6, 3)); fmt.Println(cond(1, 0)) })
	try("after", func() { fmt.Println(after(6, 3)); fmt.Println(after(1, 0)) })
	try("inner", func() { fmt.Println(inner(6, 3)); fmt.Println(inner(1, 0)) })
	try("op", func() { fmt.Println(opAssign(6, 3)); fmt.Println(opAssign(1, 0)) })
	try("lit", func() { fmt.Println(lit(6, 3)); fmt.Println(lit(1, 0)) })
	try("key", func() { fmt.Println(key(map[any]int{1: 2}, 1)); fmt.Println(key(map[any]int{1: 2}, []int{1})) })
	try("slice", func() { fmt.Println(slice([]int{1, 2}, 1)); fmt.Println(slice([]int{1}, 3)) })
	try("assert", func() { fmt.Println(assert(2)); fmt.Println(assert("a")) })
}
