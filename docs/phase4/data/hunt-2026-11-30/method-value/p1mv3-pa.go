package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

type W struct{ C }
type PW struct{ *C }

var pc C
var log []string

func use(a int, f func() int) int         { return a*100 + f() }
func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func ok() bool                            { log = append(log, "ok"); return true }
func no() bool                            { return false }
func bump() int                           { pc.n += 10; return pc.n }

func loops() {
	var c C
	n := 0
	for use1(c.Get) < 3 {
		c.Inc()
		n++
		if n > 10 {
			break
		}
	}
	fmt.Println("for cond", n, c.n)

	var d C
	m := 0
	for i := 0; use(d.Inc(), d.Get) < 303 && m < 10; i++ {
		m++
	}
	fmt.Println("for cond left call", m, d.n)

	var e C
	k := 0
	for i := 0; i < 3; i, k = i+1, k+use(e.Inc(), e.Get) {
	}
	fmt.Println("for post", k, e.n)
}

func conds() {
	var c C
	if no() && use(c.Inc(), c.Get) > 0 {
		fmt.Println("never")
	}
	fmt.Println("&& skipped", c.n)
	if ok() || use(c.Inc(), c.Get) > 0 {
		fmt.Println("|| skipped", c.n)
	}
	if ok() && use(c.Inc(), c.Get) == 101 {
		fmt.Println("&& taken", c.n)
	}
	x := 0
	if v := use(c.Inc(), c.Get); v > 0 {
		x = v
	}
	fmt.Println("if init", x, c.n)
	switch use(c.Inc(), c.Get) {
	case 303:
		fmt.Println("switch tag 303")
	default:
		fmt.Println("switch tag other")
	}
	switch {
	case use(c.Inc(), c.Get) == 404:
		fmt.Println("case 404")
	default:
		fmt.Println("case other")
	}
}

func rets() (int, func() int) {
	var c C
	return c.Inc(), c.Get
}

func ret1() int {
	var c C
	return use(c.Inc(), c.Get)
}

func stmts() {
	var c C
	fmt.Println("three", use3(c.Inc(), c.Get, c.Inc()))
	fmt.Println("right only", use3(0, c.Get, c.Inc()))
	var w W
	fmt.Println("promoted", use(w.Inc(), w.Get))
	pw := PW{&C{}}
	fmt.Println("ptr promoted", use(pw.Inc(), pw.Get))
	fmt.Println("pkg", use(bump(), pc.Get))
	a, f := rets()
	fmt.Println("rets", a, f())
	fmt.Println("ret1", ret1())
	s := []C{{}, {}}
	s[use(s[0].Inc(), s[0].Get)%2] = C{7}
	fmt.Println("store", s)
	var x C
	fs := []func() int{x.Get}
	x.Inc()
	fs = append(fs, x.Get)
	fmt.Println("append", fs[0](), fs[1](), use(x.Inc(), fs[1]))
	var y C
	defer func() { fmt.Println("after defer", y.n) }()
	defer fmt.Println("defer", use(y.Inc(), y.Get))
	y.Inc()
	var z C
	func() { fmt.Println("in lit", use(z.Inc(), z.Get)) }()
	g := func(v C) int { return use(v.Inc(), v.Get) }
	fmt.Println("param", g(z))
	for i, v := range []C{{1}, {2}} {
		fmt.Println("range", i, use(v.Inc(), v.Get))
	}
	var q C
	q.n = use(q.Inc(), q.Get)
	fmt.Println("assign field", q.n)
	var r C
	r = C{use(r.Inc(), r.Get)}
	fmt.Println("assign self", r.n)
}

func main() {
	loops()
	conds()
	stmts()
	fmt.Println(len(log))
}
