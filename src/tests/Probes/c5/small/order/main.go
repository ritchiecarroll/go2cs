package main

import "fmt"

var c = make(chan int, 9)

type s struct{ n int }

func wait(p *int) int { c <- 1; <-c; *p += 10; return *p }

func chk(x ...any) { fmt.Println(x...) }

func main() {
	a := 1
	fmt.Println(a, wait(&a))
	b := 1
	b += wait(&b)
	fmt.Println(b)
	t := &s{1}
	fmt.Println(t.n, wait(&t.n), t.n)
	x := []int{1, 2}
	fmt.Println(x[0], wait(&x[0]))
	d := 1
	e := d + wait(&d)
	fmt.Println(e)
	m := map[string]int{"k": 1}
	f := func() int { c <- 1; <-c; m["k"] = 5; return 7 }
	fmt.Println(m["k"], f())
	g := 1
	chk(g, wait(&g), g)
	var i any = g
	h := func() int { <-func() chan int { c <- 1; return c }(); i = "x"; return 1 }
	fmt.Println(i, h())
	arr := [2]int{1, 2}
	arr[0], arr[1] = arr[1], wait(&arr[1])
	fmt.Println(arr)
	k := 0
	x[k], k = wait(&k), 1
	fmt.Println(x, k)
}
