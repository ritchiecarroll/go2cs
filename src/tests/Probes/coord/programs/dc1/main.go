package main

import "fmt"

var log []string

func i(n int) int { log = append(log, fmt.Sprint("i", n)); return n }

func pair(a int) (int, int) { log = append(log, fmt.Sprint("pair", a)); return a, a + 1 }

func vs(xs ...int) int {
	t := 0
	for _, x := range xs {
		t = t*10 + x
	}
	log = append(log, fmt.Sprint("vs", t))
	return t
}

func two(a, b int) int { return a*100 + b }

type S struct{ A int }

func (s S) show(n int) { fmt.Println("show", s.A, n) }

func show(n int) { fmt.Println("show", n) }

func f1(sl []int) { func() { defer show(vs(pair(len(sl)))) }() }

func f2(sl []int) { func() { defer show(two(pair(len(sl)))) }() }

func f3(sl []int) {
	func() { defer S{i(1)}.show(vs(vs(pair(len(sl))), append([]int{len(sl)}, i(2))[0])) }()
}

func f4(sl []int) { defer show(vs(pair(len(sl)))); sl = append(sl, 1) }

func f5(sl []int) { func() { go func(n int) { fmt.Println("go", n) }(vs(pair(len(sl)))) }() }

func f6(sl []int) {
	done := make(chan bool)
	func() { go func(n int) { fmt.Println("go", n); done <- true }(two(pair(len(sl)))) }()
	<-done
}

func f7(sl []int, st S) { func() { defer st.show(two(pair(st.A + len(sl)))); st.A = 9 }() }

func main() {
	f1([]int{1, 2})
	f2([]int{1, 2})
	f3([]int{1, 2})
	f4([]int{1, 2})
	f6([]int{1, 2, 3})
	f7([]int{1}, S{4})
	fmt.Println(log)
	_ = f5
}
