package main

import "fmt"

func i(n int) int { return n }

func ch(n int) chan int { c := make(chan int, 1); c <- n; return c }

func pair(a int) (int, int) { return a, a + 1 }

func vs(xs ...int) int {
	t := 0
	for _, x := range xs {
		t = t*10 + x
	}
	return t
}

func two(n int) [2]int { return [2]int{n, n + 1} }

type S struct{ A int }

func (s S) show(n int) { fmt.Println("show", s.A, n) }

func show(n int) { fmt.Println("show", n) }

func g1(sl []int) { func() { defer S{i(12)}.show(vs(vs(pair(len(sl))), len(sl))) }() }

func g2(sl []int) { func() { defer (*(&S{i(12)})).show(vs(vs(pair(len(sl))), len(sl))) }() }

func g3(sl []int) { func() { defer S{len(sl)}.show(vs(i(1), vs(pair(len(sl))), len(sl))) }() }

func g4(sl []int) { func() { defer S{i(12)}.show(vs(vs(pair((<-ch(len(sl))))), i(3))) }() }

func g5(sl []int) {
	func() { defer S{i(12)}.show(vs(min(two(i(19))[i(20)&1], 4), vs(pair(len(sl))), len(sl))) }()
}

func g6(sl []int) { func() { defer show(vs(i(1), vs(pair(len(sl))), len(sl))) }() }

func g7(sl []int) { func() { defer show(vs(vs(pair(len(sl))), append([]int{len(sl)}, i(3))[0])) }() }

func g8(sl []int) { func() { defer S{len(sl)}.show(vs(pair(len(sl)))) }() }

func g9(sl []int, n int) {
	func() {
		defer (*(&S{i(12)})).show(vs(min(two(i(19))[i(20)&1], (4 | i(23))), vs(pair((<-ch(len(sl))))), append([]int{len(sl)}, n, i(31))[min(i(33), len(sl))&1]))
	}()
}

func h1(sl []int) { func() { defer S{len(sl)}.show(vs(i(1), len(sl))) }() }

func h2(sl []int, n int) { func() { defer S{i(1)}.show(vs(min(i(2), 3), vs(pair(len(sl))), n)) }() }

func main() {
	s := []int{1, 2}
	g1(s)
	g2(s)
	g3(s)
	g4(s)
	g5(s)
	g6(s)
	g7(s)
	g8(s)
	g9(s, 5)
	h1(s)
	h2(s, 5)
}
