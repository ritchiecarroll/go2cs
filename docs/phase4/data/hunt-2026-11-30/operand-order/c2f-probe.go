package main

import "fmt"

var tr []string

func t(s string)           { tr = append(tr, s) }
func g() (int, int)        { t("g"); return 1, 2 }
func g2() (int, int)       { t("g2"); return 3, 4 }
func f(a, b int) int       { t("f"); return a + b }
func fb(a, b int) bool     { t("fb"); return a < b }
func h() int               { t("h"); return 3 }
func k() int               { t("k"); return 1 }
func p() bool              { t("p"); return true }
func q() bool              { t("q"); return false }
func c() bool              { t("c"); return true }
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
func show(name string, v any) { fmt.Println(name, tr, v); tr = nil }

func forCond() int {
	n := 0
	for h() == f(g()) && n < 2 {
		n++
	}
	return n
}

func forPost() int {
	n := 0
	for i := 0; i < 2; i += b2i(h() == f(g()) && p()) {
		n++
	}
	return n
}

func elseIf(x int) string {
	if x > 5 {
		return "big"
	} else if h() == f(g()) && p() {
		return "match"
	}
	return "none"
}

func caseLabel(x int) string {
	switch {
	case x > 5:
		return "big"
	case h() == f(g()) && p():
		return "match"
	}
	return "none"
}

func tagged(x int) string {
	switch x {
	case k() + b2i(h() == f(g()) && p()):
		return "hit"
	}
	return "miss"
}

func both() bool     { return h() == f(g()) && k() == f(g2()) }
func nearMiss() bool { return (h() == f(g()) && c()) == fb(g2()) }
func orLeft() bool   { return h() != f(g()) || q() }
func nested() bool   { return (p() && h() == f(g())) && c() }
func notLeft() bool  { return !(h() == f(g())) && p() }

func mapLit() map[int]int         { return map[int]int{h(): f(g()), k(): 2} }
func mapNested() map[string][]int { return map[string][]int{"a": {h(), f(g())}} }

func deferred() {
	defer func(b bool) { t("d") }(h() == f(g()) && p())
	t("body")
}

func sendCh() bool {
	ch := make(chan bool, 1)
	ch <- h() == f(g()) && p()
	return <-ch
}

func assign() (bool, int) {
	var a bool
	var n int
	a, n = h() == f(g()) && p(), k()
	return a, n
}

func ifInit() string {
	if v := h() == f(g()) || q(); v {
		return "yes"
	}
	return "no"
}

func closure() bool {
	fn := func() bool { return h() == f(g()) && p() }
	return fn()
}

func rangeOver() int {
	n := 0
	for range []bool{h() == f(g()) && p()} {
		n++
	}
	return n
}

var pkgv = h() == f(g()) && p()

func main() {
	show("pkgv", pkgv)
	show("forCond", forCond())
	show("forPost", forPost())
	show("elseIf", elseIf(1))
	show("caseLabel", caseLabel(1))
	show("tagged", tagged(2))
	show("both", both())
	show("nearMiss", nearMiss())
	show("orLeft", orLeft())
	show("nested", nested())
	show("notLeft", notLeft())
	show("mapLit", len(mapLit()))
	show("mapNested", len(mapNested()))
	deferred()
	show("deferred", nil)
	show("sendCh", sendCh())
	a, n := assign()
	show("assign", fmt.Sprint(a, n))
	show("ifInit", ifInit())
	show("closure", closure())
	show("rangeOver", rangeOver())
}
