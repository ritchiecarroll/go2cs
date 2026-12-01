package main

import "fmt"

func t(s string) { fmt.Print(s, " ") }

func h() int           { t("h"); return 1 }
func g() (int, int)    { t("g"); return 1, 2 }
func f(a, b int) int   { t("f"); return a + b }
func fb(a, b int) bool { t("fb"); return a > b }
func p() bool          { t("p"); return false }
func q() bool          { t("q"); return true }
func idx() int         { t("idx"); return 0 }
func cnt(xs []any) int { t("cnt"); return len(xs) }
func getch() chan int  { t("getch"); return ch }

type T struct{ v int }

func (x T) m(a, b int) int   { t(fmt.Sprint("m", x.v)); return x.v + a + b }
func (x *T) pm(a, b int) int { t(fmt.Sprint("pm", x.v)); return x.v + a + b }

var arr = []T{{1}, {2}}
var gt = T{1}
var gpt = &T{1}
var ch = make(chan int, 4)
var chans = []chan int{ch}
var ba, bb = true, false
var ia, ib = 1, 2
var b1, b2 byte = 3, 5

// P1: an && unit left of a spread, inside a right operand.
func p1(ok bool) bool { return ok && (p() && q()) == fb(g()) }

// P2: a boxed bool comparison left of a spread, inside a right operand.
func p2(ok bool) bool { return ok && cnt([]any{ba == bb, f(g())}) > 0 }
func p2i(ok bool) bool { return ok && cnt([]any{ia == ib, f(g())}) > 0 }

// P8: a boxed byte expression.
func p8(ok bool) bool { return ok && cnt([]any{b1 & b2, f(g())}) > 0 }

// P4: case label.
func p4() int {
	switch {
	case (p() || q()) == fb(g()):
		return 1
	}
	return 0
}

// P7: the same unit in a statement prelude.
func p7() bool { x := (p() && q()) == fb(g()); return x }

// P10
func p10(ok bool) bool { return ok && !p() == fb(g()) }

// P5: defer's own spread call, receiver read time.
func d1() {
	x := T{1}
	defer x.m(g())
	x = T{9}
	t("body")
}
func d2() {
	defer gt.m(g())
	gt = T{9}
	t("body")
}
func d3() {
	i := 0
	defer arr[i].m(g())
	i++
	t("body")
}
func d4() {
	defer gpt.pm(g())
	gpt = &T{9}
	t("body")
}
func d5() {
	defer arr[idx()].m(1, 2)
	t("body")
}
func d6() {
	i := 0
	defer arr[i].m(1, 2)
	i++
	t("body")
}
func d7() {
	defer gt.m(1, 2)
	gt = T{9}
	t("body")
}

// P6: sends.
func s1() { getch() <- f(g()); chans[idx()] <- f(g()) }

var pr = (p() && q()) == fb(g())
var pq = cnt([]any{ia == ib, f(g())})

func main() {
	fmt.Println("pkg", pr, pq)
	fmt.Println(p1(true))
	fmt.Println(p2(true), p2i(true), p8(true))
	fmt.Println(p4(), p7(), p10(true))
	d1()
	fmt.Println()
	gt = T{1}
	d2()
	fmt.Println()
	d3()
	fmt.Println()
	d4()
	fmt.Println()
	d5()
	fmt.Println()
	d6()
	fmt.Println()
	gt = T{1}
	d7()
	fmt.Println()
	s1()
	fmt.Println()
}

var fv = f

func f9(a, b int) int { t("f9"); return 9 }

func d8() {
	defer fv(g())
	fv = f9
	t("body")
}

func d9() {
	done := make(chan int)
	go func() { <-done }()
	i := 0
	go arr[i].m(g())
	i++
	close(done)
}
