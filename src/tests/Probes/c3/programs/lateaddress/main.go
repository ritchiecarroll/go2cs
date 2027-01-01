package main

import "fmt"

type Doer interface{ Do() int }

func wait(f func() int) int {
	d := make(chan int)
	go func() { d <- f() }()
	return <-d
}
func run(d Doer) int { return d.Do() }

type rd struct{ name string }

// the address of a variable that moves, read before and after
type S struct{ A [2]int }

var w = wait(func() int { return 5 })
var mid = run(rd{"mid"})
var s1 S
var s2 = s1
var p = &s2
var q = &s2.A
var all = []*S{&s2, &s1}

func (r rd) Do() int {
	p.A[1]++
	fmt.Println(r.name, p.A, q[1], len(q), *all[0])
	return q[1]
}

func main() { run(rd{"main"}); s2.A[0] = 9; fmt.Println(w, mid, *p, *q, *all[0]) }
