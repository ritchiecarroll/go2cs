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

type N int

func (n N) m(a, b int) { note(fmt.Sprint("m", int(n), a+b)) }

type T struct{ n int }

func (t T) m(a, b int)   { note(fmt.Sprint("m", t.n, a+b)) }
func (t *T) pm(a, b int) { note(fmt.Sprint("pm", t.n, a+b)) }

type I interface{ m(a, b int) }

type W struct{ *T }

type H struct {
	t  T
	fn func(int, int)
}

func g() (int, int) { note("g"); return 1, 2 }

func f(a, b int) int { note("f"); return a + b }

func mkf(tag string) func(int, int) {
	note("mkf" + tag)
	return func(a, b int) { note(fmt.Sprint(tag, a+b)) }
}

func mk() T { note("mk"); return T{5} }

func use(b bool) { note(fmt.Sprint("use ", b)) }

func use2(fn func() int) { note(fmt.Sprint("use2 ", fn())) }

func no() bool { note("no"); return false }

var gi I = T{1}
var gn N = 1
var gm = map[string]func(int, int){"k": mkf("m1")}

func receivers() {
	n := N(1)
	defer n.m(g())
	n = 9
	defer gn.m(g())
	gn = 9
	defer gi.m(g())
	gi = T{9}
	var li I = T{1}
	defer li.m(g())
	li = T{9}
	w := W{&T{1}}
	defer w.m(g())
	w.n = 9
	h := H{t: T{1}}
	defer h.t.m(g())
	h.t = T{9}
	defer mk().m(g())
	pt := &T{1}
	defer pt.m(g())
	pt.n = 9
	bt := T{1}
	pb := &bt
	defer bt.m(g())
	pb.n = 9
	note("body")
}

func callees() {
	defer mkf("a")(g())
	defer gm["k"](g())
	gm["k"] = mkf("m2")
	lf := mkf("l1")
	pf := &lf
	defer (*pf)(g())
	lf = mkf("l2")
	var x any = mkf("x1")
	defer x.(func(int, int))(g())
	x = mkf("x2")
	note("body")
}

func nested() {
	defer use(no() && f(g()) > 0)
	defer use2(func() int { return f(g()) })
	for i := 0; i < 2; i++ {
		defer use(f(g()) > i)
	}
	t := T{1}
	defer t.m(f(g()), f(g()))
	t.n = 9
	note("body")
}

func main() {
	receivers()
	flush("receivers")
	callees()
	flush("callees")
	nested()
	flush("nested")
}
