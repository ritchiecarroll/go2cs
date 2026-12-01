package main

import "fmt"

var tr []string

func t(s string)       { tr = append(tr, s) }
func g() (int, int)    { t("g"); return 1, 2 }
func g2() (int, int)   { t("g2"); return 3, 4 }
func f(a, b int) int   { t("f"); return a + b }
func h() int           { t("h"); return 3 }
func k() int           { t("k"); return 1 }
func i0() int          { t("i"); return 0 }
func p() bool          { t("p"); return true }
func c() bool          { t("c"); return true }
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
func use(b bool, n int) bool  { t("use"); return b }
func show(name string, v any) { fmt.Println(name, tr, v); tr = nil }

type T struct {
	a bool
	n int
}

func selSend() bool {
	ch := make(chan bool, 1)
	select {
	case ch <- h() == f(g()) && p():
	}
	return <-ch
}

func swTag() string {
	switch b2i(h() == k() && p()) + f(g()) {
	case 4:
		return "four"
	}
	return "other"
}

func forInit() int {
	n := 0
	for i := b2i(h() == f(g()) && p()); i < 2; i++ {
		n++
	}
	return n
}

func labeled() bool {
	var x bool
L:
	x = h() == f(g()) && p()
	if !x {
		goto L
	}
	return x
}

func lit() T        { return T{a: h() == f(g()) && p(), n: k()} }
func index() int    { arr := [2]int{7, 8}; return arr[b2i(h() == f(g()) && p())] }
func arg() bool     { return use(h() == f(g()) && p(), k()) }
func opAssign() int { x := 1; x += b2i(h() == f(g()) && p()); return x }

func store() []bool {
	xs := make([]bool, 1)
	xs[i0()] = h() == f(g()) && p()
	return xs
}

func orAnd(ok bool) bool { return !ok || h() == f(g()) && p() }

func two() (bool, int) { return h() == f(g()) && c(), f(g2()) }

func twoAdd() int { return b2i(h() == f(g()) && c()) + f(g2()) }

func ifBoth() string {
	if x := k(); h() == f(g()) && p() && x > 0 {
		return "yes"
	}
	return "no"
}

func main() {
	show("selSend", selSend())
	show("swTag", swTag())
	show("forInit", forInit())
	show("labeled", labeled())
	show("lit", lit())
	show("index", index())
	show("arg", arg())
	show("opAssign", opAssign())
	show("store", store())
	show("orAnd", orAnd(true))
	a, n := two()
	show("two", fmt.Sprint(a, n))
	show("twoAdd", twoAdd())
	show("ifBoth", ifBoth())
}
