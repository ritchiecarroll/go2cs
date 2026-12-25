package main

import "fmt"

type S struct{ A int }

func i(k int) int { fmt.Println("i", k); return k }

func pair(k int) (int, int) { fmt.Println("pair", k); return k, k + 1 }

func vs(v ...int) int { fmt.Println("vs", v); return len(v) }

func two(k int) []int { fmt.Println("two", k); return []int{k, 9} }

func at(k int) *S { fmt.Println("at", k); return &S{k} }

func ch(k int) chan int { fmt.Println("ch", k); c := make(chan int, 1); c <- k; return c }

func (s *S) show(k int) { fmt.Println("show", s.A, k) }

func (s *S) get(k int) int { fmt.Println("get", s.A, k); return k }

func main() {
	x, y, n := 0, 0, 3
	a := []int{1, 2, 3, 4}
	sl := []int{5, 6}
	m := map[int]int{}
	fmt.Println("1")
	x, y = vs(i(1), vs(pair(2)), 5), i(4)
	fmt.Println("2")
	at(vs(i(1), vs(pair(2)))).A, m[1] = i(3), i(4)
	fmt.Println("3")
	at(vs(i(1), vs(pair(2)))).A = i(3)
	fmt.Println("4")
	at(vs(i(1), vs(pair(len(sl))))).A, m[i(7)] = i(3), i(4)
	fmt.Println("5")
	at(vs(i(1), any(vs(pair(2))).(int))).A, m[1] = 3, 4
	fmt.Println("6")
	x, y = vs(i(1), any(vs(pair(2))).(int)), 4
	fmt.Println("7")
	func() { defer at(i(1)).show(two(vs(pair(2)))[at(3).A&1]) }()
	fmt.Println("8")
	func() { defer at(i(1)).show(two(vs(pair(2)))[1]) }()
	fmt.Println("9")
	at(i(1)).show(two(vs(pair(2)))[at(3).A&1])
	fmt.Println("10")
	a[two(0)[i(1)&1]&3], a[i(2)&3] = map[int]int{i(3): i(n), 1: vs(pair(0))}[1], len(sl)
	fmt.Println("11")
	a[i(1)&3], a[2] = vs(pair(0)), len(sl)
	fmt.Println("12")
	at(vs(i(1), vs(pair(2)))).A, m[1] = <-ch(3), at(4).get(n)
	fmt.Println("13")
	x, y = vs(i(1), vs(pair(2))), two(3)[i(4)&1]
	fmt.Println("14")
	fmt.Println(vs(i(1), vs(pair(2))), <-ch(3), x, y, a, m)
}
