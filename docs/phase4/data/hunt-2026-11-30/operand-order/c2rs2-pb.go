package main

import "fmt"

var trace []string

func note(s string)  { trace = append(trace, s) }
func g() (int, int)  { note("g"); return 1, 2 }
func f(a, b int) int { note("f"); return a + b }
func idx() int       { note("idx"); return 0 }
func li() int        { note("li"); return 0 }
func show(name string, vs ...any) {
	fmt.Println(name, trace, vs)
	trace = nil
}

func main() {
	m := map[int]int{3: 7}
	arr := []int{0, 0}
	var ok bool

	// a call on the left, a spread on the right, nothing else to order
	arr[li()], ok = m[f(g())]
	show("left call, bare spread", arr[0], ok)
	// the single-value twin
	arr[li()] = m[f(g())]
	show("single value twin", arr[0])
	arr[li()] = m[idx()+f(g())]
	show("single value twin, left call", arr[0])

	// continue in a loop whose post statement has spills
	n := 0
	for w, wok := m[idx()+f(g())]; wok && n < 3; w, wok = m[idx()+f(g())] {
		n++
		if n == 2 {
			continue
		}
		show("comma-ok post, body", w, n)
	}
	show("comma-ok post, after")
	c := 0
	for i := 0; i < 6; i = i + f(g()) - 1 {
		c++
		if i == 2 {
			continue
		}
		show("single post, body", i)
	}
	show("single post, after", c)
outer:
	for i := 0; i < 4; i = i + f(g()) - 1 {
		for j := 0; j < 2; j++ {
			if j == 1 {
				continue outer
			}
		}
		show("never")
	}
	show("labeled continue")
}
