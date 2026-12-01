package main

import "fmt"

var trace []string

func t(s string)     { trace = append(trace, s) }
func g() (int, int)  { t("g"); return 1, 2 }
func f(a, b int) int { t("f"); return a + b }
func idx() int       { t("idx"); return 0 }
func li() int        { t("li"); return 0 }
func wrap(a, b int) any {
	t("wrap")
	return a + b
}
func show(name string) {
	fmt.Println(name, trace)
	trace = nil
}

func main() {
	m := map[int]int{3: 30}
	arr := make([]int, 2)
	oks := make([]bool, 2)

	switch v, ok := m[idx()+f(g())]; x := wrap(g()).(type) {
	case int, string:
		fmt.Println("init comma-ok, guard spread", v, ok, x)
	}
	show("type switch")

	switch arr[li()], oks[li()] = m[f(g())]; f(g()) {
	case 3:
		fmt.Println("init assign, tag spread", arr, oks)
	}
	show("tag switch")

	func() {
		defer fmt.Println("deferred", f(g()))
		switch {
		case f(g()) == 3:
			v, ok := m[idx()+f(g())]
			fmt.Println("label spread, body comma-ok", v, ok)
		}
		show("in closure")
	}()
	show("after defer")

	done := make(chan bool)
	go func(n int) {
		if v, ok := wrap(g()).(int); ok {
			t("go body")
			_ = v
		}
		done <- n == 3
	}(f(g()))
	fmt.Println(<-done)
	show("go")
}
