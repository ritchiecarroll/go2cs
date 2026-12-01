package main

import "fmt"

var tr []string

func t(s string)       { tr = append(tr, s) }
func g() (int, int)    { t("g"); return 1, 2 }
func f(a, b int) int   { t("f"); return a + b }
func h() int           { t("h"); return 3 }
func p() bool          { t("p"); return true }
func use(b bool, n int) { t("use") }

func deferred() {
	defer func(b bool) { t("d") }(h() == f(g()) && p())
	t("body")
}

func deferPlain() {
	defer func(b bool) { t("d") }(h() == f(g()))
	t("body")
}

func deferMap() {
	defer func(m map[int]int) { t("d") }(map[int]int{h(): f(g())})
	t("body")
}

func goStmt(done chan bool) {
	go func(b bool) { done <- b }(h() == f(g()) && p())
}

func deferTwo() {
	defer use(h() == f(g()) && p(), h())
	t("body")
}

func main() {
	deferred()
	deferPlain()
	deferMap()
	deferTwo()
	done := make(chan bool)
	goStmt(done)
	<-done
	fmt.Println(tr)
}
