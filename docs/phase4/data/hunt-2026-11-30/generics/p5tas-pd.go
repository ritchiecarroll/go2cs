package main

import (
	"fmt"
	"sort"
)

type trio [3]int

type keep struct{ s []int }

func rest[T ~[3]int](a T) []int { return a[1:] }

func app[T ~[3]int](a T) []int { return append(a[:0], 9) }

func cp[T ~[3]int](a T) int { return copy(a[:], []int{7, 7}) }

func srt[T ~[3]int](a T) int {
	sort.Ints(a[:])
	return a[0]
}

func stash[T ~[3]int](a T, k *keep) { k.s = a[:2] }

func send[T ~[3]int](a T, ch chan []int) { ch <- a[1:] }

func lit[T ~[3]int](a T) [][]int { return [][]int{a[:1], a[2:]} }

func clo[T ~[3]int](a T) func() []int { return func() []int { return a[:] } }

func ranged[T ~[3]int](a T) int {
	n := 0
	for _, v := range a[1:] {
		n += v
	}
	return n + len(a[:2])
}

func viaVar[T ~[3]int](a T, lo int) []int {
	s := a[lo:]
	return s
}

func multi[T ~[3]int](a T) ([]int, int) { return a[:], a[0] }

func main() {
	t := trio{3, 2, 1}
	q := [3]int{6, 5, 4}
	r1, r2 := rest(t), rest(q)
	r1[0], r2[0] = 90, 91
	fmt.Println("rest:", r1, r2, t, q)
	fmt.Println("app:", app(t), app(q), t, q)
	fmt.Println("cp:", cp(t), cp(q), t, q)
	fmt.Println("srt:", srt(t), srt(q), t, q)
	var k1, k2 keep
	stash(t, &k1)
	stash(q, &k2)
	k1.s[0], k2.s[0] = 80, 81
	fmt.Println("stash:", k1.s, k2.s, t, q)
	ch := make(chan []int, 2)
	send(t, ch)
	send(q, ch)
	c1, c2 := <-ch, <-ch
	c1[0], c2[0] = 70, 71
	fmt.Println("send:", c1, c2, t, q)
	l1, l2 := lit(t), lit(q)
	l1[0][0], l2[1][0] = 60, 61
	fmt.Println("lit:", l1, l2, t, q)
	f1, f2 := clo(t), clo(q)
	f1()[0], f2()[0] = 50, 51
	fmt.Println("clo:", f1(), f2(), t, q)
	fmt.Println("ranged:", ranged(t), ranged(q))
	v1, v2 := viaVar(t, 1), viaVar(q, 2)
	v1[0], v2[0] = 40, 41
	fmt.Println("viaVar:", v1, v2, t, q)
	m1, n1 := multi(t)
	m2, n2 := multi(q)
	m1[1], m2[1] = 30, 31
	fmt.Println("multi:", m1, n1, m2, n2, t, q)
}
