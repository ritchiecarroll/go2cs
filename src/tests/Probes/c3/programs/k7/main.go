package main

import "fmt"

type pt struct{ x, y int }

func main() {
	b := []byte("foo")
	m := map[string]int{}
	for m[string(b)] = range "abc" {
	}
	fmt.Println(m)
	a := make([]int, 3)
	i := 0
	for a[i] = range 3 {
		i = a[i]
	}
	fmt.Println(a, i)
	var p pt
	for p.x, p.y = range []int{7, 8, 9} {
	}
	fmt.Println(p)
	q := &pt{}
	for q.x = range 5 {
	}
	for _, q.y = range []int{4, 6} {
	}
	fmt.Println(*q)
	var n int
	r := &n
	for *r = range []string{"a", "b"} {
	}
	fmt.Println(n)
	for m["k"] = range []int{1, 2, 3} {
	}
	for _, m["v"] = range []int{1, 2, 3} {
	}
	for m["x"], m["y"] = range [2]int{5, 6} {
	}
	ch := make(chan int, 2)
	ch <- 3
	ch <- 4
	close(ch)
	for m["c"] = range ch {
	}
	ks := map[int]string{}
	for ks[0], ks[1] = range map[string]string{"key": "val"} {
	}
	var e any
	for e = range 3 {
	}
	fmt.Println(m, ks, e)
	fmt.Printf("%T %T\n", real('a'), imag(2i))
}
