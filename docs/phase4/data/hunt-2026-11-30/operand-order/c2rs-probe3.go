package main

import (
	"fmt"
	"strings"
)

var log []string

func note(s string) { log = append(log, s) }
func flush(tag string, v any) {
	fmt.Println(tag+":", strings.Join(log, ","), v)
	log = nil
}

var s = []int{10, 20, 30, 40}
var m = map[int]int{0: 10, 3: 7}

func idx() int       { note("idx"); return 0 }
func g() (int, int)  { note("g"); return 1, 2 }
func f(a, b int) int { note("f"); return a + b }

func main() {
	v, ok := m[idx()+f(g())]
	flush("comma ok key", fmt.Sprint(v, ok))
	w := m[idx()+f(g())]
	flush("map key", w)
	x := s[idx()+f(g())]
	flush("slice key", x)
	var i any = 3
	n, ok2 := i.(int)
	_ = n
	y, ok3 := m[idx()+f(g())], ok2
	flush("pair", fmt.Sprint(y, ok3))
	m[idx()+f(g())] = 1
	flush("store key", m[3])
	if v2, ok4 := m[idx()+f(g())]; ok4 {
		flush("if comma ok", v2)
	}
	z := idx() + f(g())
	flush("plain", z)
}
