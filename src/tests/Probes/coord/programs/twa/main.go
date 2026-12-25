package main

import "fmt"

type S struct{ A int }

var c = make(chan int)

func w(k int) int { return k + <-c*0 }

func at(k int) *S { <-c; return &S{k} }

func pair(k int) (int, int) { <-c; return k, k + 1 }

func f1(a []int) { a[w(1)], a[w(2)] = w(5), w(6) }

func f2(a []int) { x := 0; a[w(1)], x = 5, w(6); a[0] = x }

func f3(a []int) { at(1).A, a[w(2)] = w(5), w(6) }

func f4(a []int) { a[1], at(2).A = pair(7) }

func f5(a []int) { a[w(1)] = w(5); a[w(2)] += w(6); at(3).A = w(1) }

func f6(a []int) { i, j := w(1), w(2); a[i], a[j] = w(5), w(6) }

func f7(a []int) { m := map[int]int{}; m[w(1)], m[w(2)] = w(5), w(6); a[0] = m[1] + m[2] }

func f8(a []int) { var x, y int; x, y = pair(w(3)); a[0], a[1] = y, x }

func f9(a []int) { p := &S{}; p.A, a[w(1)] = 3, 4; a[0] = p.A }

func main() {
	go func() {
		for {
			c <- 1
		}
	}()
	for i, f := range []func([]int){f1, f2, f3, f4, f5, f6, f7, f8, f9} {
		a := make([]int, 4)
		f(a)
		fmt.Println(i+1, a)
	}
}
