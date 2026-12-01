package main

import "fmt"

var tr []string

func t(s string)                      { tr = append(tr, s) }
func k() int                          { t("k"); return 1 }
func both(fn func() bool, n int) bool { t("both"); return fn() && n > 0 }

type node struct{ kind int }

func (n node) Val() bool { t("val"); return n.kind == 1 }

func a(ok bool, q *node) bool { return ok && both(q.Val, k()) }
func b(q *node) bool          { return both(q.Val, k()) }

func safe(name string, fn func() bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, tr, "panic")
			tr = nil
		}
	}()
	fmt.Println(name, tr, fn())
}

func main() {
	safe("a", func() bool { return a(true, nil) })
	safe("b", func() bool { return b(nil) })
}
