package main

import "fmt"

var trace []string

func note(s string) { trace = append(trace, s) }

func flush(label string) {
	fmt.Println(label, trace)
	trace = nil
}

func h() int             { note("h"); return 1 }
func g() (int, int)      { note("g"); return 2, 3 }
func g2() (int, int)     { note("g2"); return 4, 5 }
func f(a, b int) int     { note("f"); return a + b }
func k(a, b int) int     { note("k"); return a * b }
func ok() bool           { note("ok"); return true }
func two() (bool, int)   { return h() == f(g()) && ok(), f(g2()) }
func sl() []int          { note("sl"); return []int{1, 2, 3, 4, 5, 6, 7, 8, 9} }
func anyOf(v int) any    { note("anyOf"); return v }

func main() {
	// The entry's own statement.
	fmt.Println(k(h(), f(g())), f(g2()))
	flush("symptom:")

	// The workaround as written.
	v := k(h(), f(g()))
	fmt.Println(v, f(g2()))
	flush("workaround:")

	// The && form and its workaround.
	a, b := two()
	fmt.Println(a, b)
	flush("and:")
	w := h() == f(g()) && ok()
	fmt.Println(w, f(g2()))
	flush("and workaround:")

	// One spread alone: said to be right.
	fmt.Println(k(h(), f(g())))
	flush("one spread:")

	// A slice literal, a map literal and a sum: said to be right.
	fmt.Println([]int{h(), f(g())}, f(g2()))
	flush("slice literal:")
	fmt.Println(map[int]int{h(): f(g())}, f(g2()))
	flush("map literal:")
	fmt.Println(h()+f(g()), f(g2()))
	flush("sum:")

	// The other operands the entry names.
	fmt.Println(append([]int{h()}, f(g())), f(g2()))
	flush("append:")
	fmt.Println(min(h(), f(g())), f(g2()))
	flush("min:")
	fmt.Println(len(sl()[h():f(g())]), f(g2()))
	flush("len of slice expr:")
	fmt.Println(int64(k(h(), f(g()))), f(g2()))
	flush("conversion:")
	fmt.Println(anyOf(h()).(int)+0, anyOf(f(g())).(int), f(g2()))
	flush("assertion:")

	// In an assignment, a return and a slice literal.
	x, y := k(h(), f(g())), f(g2())
	fmt.Println(x, y)
	flush("assignment:")
	fmt.Println([]int{k(h(), f(g())), f(g2())})
	flush("in a slice literal:")
}
