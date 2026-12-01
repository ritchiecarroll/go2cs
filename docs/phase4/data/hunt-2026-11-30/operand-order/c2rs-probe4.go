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
var chs = []chan int{nil, nil, nil, make(chan int, 4)}
var ifs = []any{0, 1, 2, 3}

func idx() int       { note("idx"); return 0 }
func g() (int, int)  { note("g"); return 1, 2 }
func f(a, b int) int { note("f"); return a + b }

func main() {
	chs[3] <- 9
	v, ok := <-chs[idx()+f(g())]
	flush("comma ok receive", fmt.Sprint(v, ok))
	n, ok2 := ifs[idx()+f(g())].(int)
	flush("comma ok assert", fmt.Sprint(n, ok2))
	var v3 int
	var ok3 bool
	v3, ok3 = m[idx()+f(g())]
	flush("comma ok assign", fmt.Sprint(v3, ok3))
	sl := s[idx()+f(g()):]
	flush("slice bound", len(sl))
	lit := map[int]int{idx() + f(g()): 1}
	flush("literal key", len(lit))
	chs[3] <- 8
	w := <-chs[idx()+f(g())]
	flush("receive", w)
	for range s[:idx()+f(g())-2] {
		note("it")
	}
	flush("range", 0)
	delete(m, idx()+f(g()))
	flush("delete", len(m))
}
