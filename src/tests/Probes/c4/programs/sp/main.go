package main

import "fmt"

var log string

func h(n int) int        { log += fmt.Sprint("h", n, " "); return n }
func g(n int) (int, int) { log += fmt.Sprint("g", n, " "); return n, n + 1 }
func f(a, b int) int     { log += fmt.Sprint("f", a, " "); return a + b }
func k(xs ...int) int    { log += "k "; return len(xs) }
func ok(n int) bool      { log += fmt.Sprint("ok", n, " "); return true }
func show(name string)   { fmt.Println(name, log); log = "" }

type P struct{ a, b int }

func main() {
	var v, w int
	var m map[int]int
	var x any
	v, w = map[int]int{h(1): 1, 2: f(g(2))}[2], 0
	show("map 2 vars")
	v = map[int]int{h(1): 1, 2: f(g(2))}[2]
	show("map 1 var")
	m, w = map[int]int{h(1): h(2), h(3): f(g(4))}, h(5)
	show("map whole")
	v, w = len(map[int]int{h(1): 1, 2: f(g(2))}), 0
	show("len map")
	v, w = []int{h(1), f(g(2))}[1], 0
	show("slice 2 vars")
	v, w = P{h(1), f(g(2))}.b, 0
	show("struct 2 vars")
	v, w = h(1)+f(g(2)), 0
	show("sum 2 vars")
	v, w = k(h(1), f(g(2))), 0
	show("call 2 vars")
	v, w = k(h(1), f(g(2))), f(g(3))
	show("call 2 spreads")
	fmt.Print(k(h(1), f(g(2))), f(g(3)), "\n")
	show("println")
	fmt.Print(len([]int{h(1), f(g(2))}), f(g(3)), "\n")
	show("len")
	fmt.Print(append([]int{h(1)}, f(g(2))), f(g(3)), "\n")
	show("append")
	fmt.Print(min(h(1), f(g(2))), f(g(3)), "\n")
	show("min")
	fmt.Print(float64(h(1)+f(g(2))), f(g(3)), "\n")
	show("conversion")
	fmt.Print([]int{1, 2, 3, 4, 5, 6}[h(1):f(g(1))], f(g(3)), "\n")
	show("slice expr")
	x = any(k(h(1), f(g(2)))).(int) + f(g(3))
	show("assertion")
	b := h(1) == f(g(2)) && ok(3)
	show("and")
	b, c := h(1) == f(g(0)) && ok(3), f(g(4))
	show("and, later spread")
	b, c = h(1) == f(g(0)) || ok(3), f(g(4))
	show("or, later spread")
	fmt.Print(map[int]int{h(1): 1, 2: f(g(2))}, f(g(3)), "\n")
	show("map, later spread")
	fmt.Print([]int{h(1), f(g(2))}, f(g(3)), "\n")
	show("slice, later spread")
	var q struct{ a, b map[int]int }
	q.a, q.b = map[int]int{h(1): f(g(2))}, map[int]int{h(3): f(g(4))}
	show("two maps")
	v, w = h(9), map[int]int{h(1): 1, 2: f(g(2))}[2]
	show("map second")
	_, _, _, _, _, _ = v, w, m, x, b, c
}
