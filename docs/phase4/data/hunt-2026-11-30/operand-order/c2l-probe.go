package main

import "fmt"

func t(s string) { fmt.Print(s, " ") }

func h() int           { t("h"); return 1 }
func k() int           { t("k"); return 2 }
func g() (int, int)    { t("g"); return 1, 2 }
func g2() (int, int)   { t("g2"); return 3, 4 }
func f(a, b int) int   { t("f"); return a + b }
func fb(a, b int) bool { t("fb"); return a < b }
func idx() int         { t("idx"); return 0 }
func ok() bool         { t("ok"); return true }
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

type T struct{ v int }

func (x T) m(a, b int) int   { t("m"); return x.v + a + b }
func (x *T) pm(a, b int) int { t("pm"); return x.v + a + b }
func mk() T                  { t("mk"); return T{} }
func mkp() *T                { t("mkp"); return &T{} }

var arr = []T{{1}, {2}}
var fns = []func(int, int) int{f}
var gx = 5

func setgx(a, b int) int { t("setgx"); gx = 100; return a + b }

// A: spread in the LEFT operand of &&, with a call before it in that operand.
func a1(p bool) bool { return h() == f(g()) && p }

// A2: nested: spread in the left operand of an inner || inside a right operand.
func a2(p, q bool) bool { return p && (h() == f(g()) || q) }

// A3: call before an && unit whose left operand holds the spread.
func a3() int { return k() + b2i(fb(g()) && ok()) }

// B: defer / go with a receiver or callee that holds a call but is not one.
func b1() { defer arr[idx()].m(g()); t("body") }
func b2() { defer fns[idx()](g()); t("body") }

// C: statements kinds.
func c1() int {
	switch h() + f(g()) {
	case 4:
		return 1
	}
	return 0
}
func c2() (n int) {
	for i := 0; i < 1; i, n = i+1, h()+f(g()) {
	}
	return
}
func c3(p bool) int {
	if p {
		return 0
	} else if h() == f(g()) {
		return 1
	}
	return 2
}
func c4() int {
	for h() < f(g()) {
		return 1
	}
	return 0
}
func c5() {
	arr[idx()].v = f(g())
	mkp().v = f(g())
	arr[idx()].v += f(g())
}
func c6() (int, int) { return h(), f(g()) }
func c7() int        { x := []int{h(), f(g())}; return x[0] }
func c8() int        { return map[int]int{h(): f(g())}[1] }
func c9() int        { var x = h() + f(g()); return x }
func c10() int       { return func() int { return h() + f(g()) }() }
func c11() int {
	s := []int{1, 2}
	for _, v := range s[:h()+f(g())-2] {
		return v
	}
	return 0
}
func c12() int { x := 1; x += h() + f(g()); return x }
func c13() int { ch := make(chan int, 1); ch <- h() + f(g()); return <-ch }
func c14() int { return gx + setgx(g()) }
func c15() int { return h() + gx + f(g()) }
func c16() int { p := mkp(); return p.pm(g()) + h() + mk().m(g2()) }
func c17() int { return (h)() + (f)(g()) }
func c18() int { var i any = h(); return i.(int) + f(g()) }
func c19() int { return len(fmt.Sprint(h())) + f(g()) }
func c20() int { return f(g()) + h() + f(g2()) }

var pv = h() + f(g())
var pv2 = k() == 2 && h() == f(g())

func main() {
	fmt.Println("pv", pv, pv2)
	fmt.Println(a1(true))
	fmt.Println(a2(true, false))
	fmt.Println(a3())
	b1()
	fmt.Println()
	b2()
	fmt.Println()
	fmt.Println(c1(), c2(), c3(false), c4())
	c5()
	fmt.Println()
	fmt.Println(c6())
	fmt.Println(c7(), c8(), c9(), c10(), c11(), c12(), c13())
	fmt.Println(c14())
	gx = 5
	fmt.Println(c15(), c16(), c17(), c18(), c19(), c20())
}
