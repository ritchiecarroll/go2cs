package main

import "fmt"

type S struct{ A int }

func i(k int) int { fmt.Println("i", k); return k }

func pair(k int) (int, int) { fmt.Println("pair", k); return k, k + 1 }

func add(a, b int) int { fmt.Println("add", a, b); return a + b }

func at(k int) *S { fmt.Println("at", k); return &S{k} }

func (s *S) show(k int) { fmt.Println("show", s.A, k) }

func (s *S) next(k int) *S { fmt.Println("next", s.A, k); return &S{s.A + k} }

func main() {
	x, y := 0, 0
	m := map[int]int{}
	fmt.Println("1")
	x, y = i(1), add(pair(2))
	fmt.Println("2")
	at(1).A, y = add(pair(2)), i(3)
	fmt.Println("3")
	at(1).A, m[add(pair(2))] = i(3), i(4)
	fmt.Println("4")
	m[i(1)], m[i(2)] = add(pair(3)), i(4)
	fmt.Println("5")
	m[i(1)+add(pair(2))], x = i(3), i(4)
	fmt.Println("6")
	m[i(1)] += add(pair(2))
	fmt.Println("7")
	func() { defer at(1).show(add(pair(2))) }()
	fmt.Println("8")
	func() { defer at(1).show(at(2).next(add(pair(3))).A) }()
	fmt.Println("9")
	func() { defer at(i(1)).next(i(2)).show(add(pair(3)) + i(4)) }()
	fmt.Println("10")
	func() { defer fmt.Println(i(1), add(pair(2)), i(3)) }()
	fmt.Println("11")
	at(1).next(add(pair(2))).show(i(3))
	fmt.Println("12")
	at(1).show(at(2).next(add(pair(3))).A)
	fmt.Println("13")
	x, y = pair(add(pair(i(1))))
	fmt.Println("14")
	at(1).A, x = pair(add(pair(i(1))))
	fmt.Println("15")
	fmt.Println(at(add(i(1), i(2))).A, any(add(pair(3))).(int), x, y)
}
