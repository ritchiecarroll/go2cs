package main

import (
	"fmt"
	"strings"
)

var tr []string

func note(s string) { tr = append(tr, s) }

func flush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(tr, ","))
	tr = nil
}

type T struct{ n int }

func (t T) m(a, b int)   { note(fmt.Sprint("m", t.n, a+b)) }
func (t *T) pm(a, b int) { note(fmt.Sprint("pm", t.n, a+b)) }

type W struct{ *T }

type H struct {
	t  T
	fn func(int, int)
}

func g() (int, int) { note("g"); return 1, 2 }

func f(a, b int) int { note("f"); return a + b }

func mkf(tag string) func(int, int) {
	return func(a, b int) { note(fmt.Sprint(tag, a+b)) }
}

func mkt(n int) T { note("mkt"); return T{n} }

func use(b bool) { note(fmt.Sprint("use ", b)) }

func useT(t T) { note(fmt.Sprint("useT ", t.n)) }

func wrap(n int) int { note("wrap"); return n }

var gp = &T{1}
var gt = T{1}
var gw = W{&T{1}}
var gh = H{t: T{1}, fn: mkf("gh1 ")}

func receivers() {
	defer gp.m(g())
	gp.n = 9
	defer gt.pm(g())
	gt = T{9}
	defer gw.m(g())
	gw.n = 9
	defer gh.t.m(g())
	gh.t = T{9}
	defer gh.fn(g())
	gh.fn = mkf("gh2 ")
	pt := &T{1}
	defer pt.pm(g())
	pt = &T{9}
	lf := mkf("lf1 ")
	pl := &lf
	defer lf(g())
	*pl = mkf("lf2 ")
	note("body")
}

func nested() {
	xs := []int{0, 0, 0, 7}
	defer mkt(f(g())).m(1, 2)
	defer use(xs[f(g())] > 0)
	defer useT(T{f(g())})
	defer use(wrap(f(g())) > 0)
	defer use(float64(f(g())) > 0)
	defer fmt.Sprint(f(g()), f(g()))
	if x := 1; x > 0 {
		defer use(f(g()) > x)
	}
	switch {
	case true:
		defer use(f(g()) > 5)
	}
	func() {
		defer func() {
			defer use(f(g()) > 6)
		}()
	}()
	note("body")
}

func spawned() {
	done := make(chan bool)
	go func(v int, d chan bool) { note(fmt.Sprint("go ", v)); close(d) }(f(g()), done)
	<-done
	done = make(chan bool)
	go gp.gom(done, g)
	gp.n = 3
	<-done
}

func (t T) gom(d chan bool, _ func() (int, int)) { note(fmt.Sprint("gom", t.n)); close(d) }

func main() {
	receivers()
	flush("receivers")
	nested()
	flush("nested")
	spawned()
	flush("spawned")
}
