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

type S struct {
	N int
	A [2]int
	B struct{ C [2]string }
}

var w = wait(func() int { return 5 })
var mid = run(rd{"mid"})
var s1 S
var s2 = s1

func (r rd) Do() int {
	fmt.Println(r.name, s2, s2.A[1], len(s2.B.C), s2 == S{})
	return s2.A[0]
}

func main() { run(rd{"main"}); fmt.Println(w, mid) }
