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

type named [2]int

func (n named) Sum() int { return n[0] + n[1] }

var w = wait(func() int { return 5 })
var mid = run(rd{"mid"})
var n1 named
var n2 = n1
var g1 [2][2]int
var g2 = g1
var i2 any = g1
var t2 = [1]named{n1}
var arr = [2]int(n1)

func (r rd) Do() int {
	fmt.Println(r.name, n2.Sum(), n2, g2, g2[1][1], i2 == nil, t2, t2[0].Sum(), arr, arr == [2]int{})
	return 1
}

func main() { run(rd{"main"}); fmt.Println(w, mid) }
