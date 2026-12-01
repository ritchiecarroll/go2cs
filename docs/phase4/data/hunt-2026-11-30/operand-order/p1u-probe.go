package main

import "fmt"

var tr []string

func t(s string)                   { tr = append(tr, s) }
func g() (int, int)                { t("g"); return 1, 2 }
func f(a, b int) int               { t("f"); return a + b }
func h() int                       { t("h"); return 3 }
func p() bool                      { t("p"); return true }
func apply(fn func() bool) bool    { t("apply"); return fn() }
func both(fn func() bool, n int) bool { t("both"); return fn() && n > 0 }
func show(name string, v any)      { fmt.Println(name, tr, v); tr = nil }

type node struct{ kind int }

func (n node) Val() bool { t("val"); return n.kind == 1 }

func pick() *node { t("pick"); return &node{kind: 1} }

func a1(ok bool, q *node) bool { return ok && h() == f(g()) && apply(q.Val) }
func a2(ok bool, q *node) bool { return ok && both(q.Val, f(g())) }
func a3(ok bool, q *node) bool { return ok && apply(q.Val) == (f(g()) == 3) }
func a4(q *node) bool          { return h() == f(g()) && apply(q.Val) }
func a5(ok bool) bool          { return ok && both(pick().Val, f(g())) }
func a6(q *node) string {
	switch {
	case h() == f(g()) && apply(q.Val):
		return "hit"
	}
	return "miss"
}

func safe(name string, fn func() any) {
	defer func() {
		if r := recover(); r != nil {
			show(name, "panic")
		}
	}()
	show(name, fn())
}

func main() {
	q := &node{kind: 1}
	safe("a1", func() any { return a1(true, q) })
	safe("a2", func() any { return a2(true, q) })
	safe("a3", func() any { return a3(true, q) })
	safe("a4", func() any { return a4(q) })
	safe("a5", func() any { return a5(true) })
	safe("a6", func() any { return a6(q) })
	safe("a2nil", func() any { return a2(true, nil) })
	safe("a3nil", func() any { return a3(true, nil) })
	safe("a1off", func() any { return a1(false, nil) })
}
