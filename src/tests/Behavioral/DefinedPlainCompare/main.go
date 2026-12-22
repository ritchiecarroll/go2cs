// A value of a defined array, channel or pointer type compared with a value of the plain type below it.
package main

import "fmt"

type grid [2]int
type pair[T comparable] [2]T
type queue chan int
type ref *int
type point struct{ x, y int }
type spot *point

func arrays() {
	g := grid{0, 9}
	a := [2]int{0, 9}
	p := &a
	fmt.Println(g == a, a != g, g == [2]int{0, 9}, [2]int{} == g, *p == g, g == make1())
	if g != a || (a) != g {
		fmt.Println("differ")
	}
	a[1] = 8
	fmt.Println(g == a, a != g, pair[string]{"a", "b"} == [2]string{"a", "b"})
	switch g {
	case a:
		fmt.Println("a")
	case [2]int{0, 9}:
		fmt.Println("literal")
	}
	switch {
	case a == g:
		fmt.Println("a == g")
	default:
		fmt.Println("default")
	}
	rows := []grid{{1, 2}, {8, 8}}
	for i := range rows {
		fmt.Print(rows[i] == [2]int{8, 8}, " ")
	}
	fmt.Println(g == grid{0, 9}, a == [2]int{0, 8})
}

func make1() [2]int { return [2]int{0, 9} }

func channels() {
	q := make(queue, 1)
	var c chan int = q
	var r <-chan int = q
	other := make(chan int)
	fmt.Println(q == c, c != q, q == other, queue(nil) == c, r == q, q != r, q != nil)
	switch c {
	case q:
		fmt.Println("q")
	}
	c = nil
	q = nil
	fmt.Println(c == q, q == nil)
}

func pointers() {
	x, y := 1, 1
	var p ref = &x
	q := &x
	fmt.Println(p == q, q != p, p == &x, &y == p, p != nil)
	s := spot(&point{1, 2})
	t := (*point)(s)
	fmt.Println(s == t, t != s, s == &point{1, 2})
	switch q {
	case p:
		fmt.Println("p")
	}
	p, q = nil, nil
	fmt.Println(p == q, p == nil)
}

func main() {
	arrays()
	channels()
	pointers()
}
