package main

import "fmt"

type S struct{ n int }

func (s S) two(a, b int)   { fmt.Println("two", s.n, a, b) }
func (s *S) ptwo(a, b int) { fmt.Println("ptwo", s.n, a, b) }

type H struct{ f func(a, b int) }

type I interface{ two(a, b int) }

var gs = S{1}
var gp = &S{1}
var gi I = S{1}
var gf = f1
var gh = &H{f1}
var ga = []S{{1}, {2}}
var gx = 0

func f1(a, b int) { fmt.Println("f1", a, b) }
func f2(a, b int) { fmt.Println("f2", a, b) }

func reset() { gs, gp, gi, gf, gh, ga, gx = S{1}, &S{1}, S{1}, f1, &H{f1}, []S{{1}, {2}}, 0 }

func g() (int, int) {
	gs, gp, gi, gf, gh, ga, gx = S{9}, &S{9}, S{9}, f2, &H{f2}, []S{{8}, {9}}, 1
	return 3, 4
}

func do(name string, f func()) {
	reset()
	fmt.Print(name, " ")
	f()
}

func pick() func(a, b int) { fmt.Print("pick "); return f1 }
func two(f func(a, b int)) func(a, b int) { fmt.Print("wrap "); return f }

func main() {
	do("gs", func() { defer gs.two(g()) })
	do("gp", func() { defer gp.two(g()) })
	do("gpp", func() { defer gp.ptwo(g()) })
	do("gi", func() { defer gi.two(g()) })
	do("gf", func() { defer gf(g()) })
	do("gh", func() { defer gh.f(g()) })
	do("ga", func() { defer ga[gx].two(g()) })
	do("gap", func() { defer ga[gx].ptwo(g()) })
	do("gsp", func() { defer gs.ptwo(g()) })
	do("pick", func() { defer pick()(g()) })
	do("wrap", func() { defer two(gf)(g()) })
	do("mv", func() { defer S.two(gs, 1, len(fmt.Sprint(g()))) })
	do("local", func() {
		s, f, h := S{5}, f1, &H{f1}
		w := func() (int, int) { s, f, h = S{6}, f2, &H{f2}; return 1, 2 }
		defer s.two(w())
		defer f(w())
		defer h.f(w())
		s, f = S{5}, f1
		defer s.ptwo(w())
		s, f, h = S{5}, f1, &H{f1}
		defer h.f(w())
		s, f = S{5}, f1
		defer f(w())
	})
	c := make(chan int)
	do("go", func() {
		go func(a, b int) { fmt.Println("lit", a, b, gs); c <- 1 }(g())
		<-c
	})
	for range 1 {
		do("loop", func() {
			for k := range ga {
				defer ga[k].two(g())
			}
		})
	}
}
