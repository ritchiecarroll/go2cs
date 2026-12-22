// Arguments of a go or defer call that are of a defined type where the parameter has the type under it, or the reverse.
package main

import "fmt"

type node struct{ n int }
type ptr *node
type ints []int
type table map[string]int
type pipe chan int
type four [4]int

func takePtr(p *node, done chan bool)            { p.n++; done <- true }
func takeInts(s []int, m map[string]int)         { s[0]++; m["a"]++ }
func takeNamed(s ints, m table, p ptr, a four)   { s[0]++; m["a"]++; p.n++; a[0] = 9 }
func takeChan(c chan int, a [4]int, w chan bool) { c <- a[1]; a[1] = 7; w <- true }
func rest(p *node, vs ...int)                    { p.n += len(vs) }

type holder struct{}

func (holder) take(p *node, s []int) { p.n += s[0] }

func run(p ptr, s ints, m table, c pipe, a four) {
	done := make(chan bool)
	go takePtr(p, done)
	<-done
	go takeChan(c, a, done)
	fmt.Println(<-c)
	<-done
	defer takeInts(s, m)
	defer takeNamed([]int(s), map[string]int(m), (*node)(p), a)
	defer rest(p, 1, 2)
	defer rest(p, s...)
	var h holder
	defer h.take(p, s)
	defer func(q *node) { q.n++ }(p)
}

func calls() {
	p, s, m, c, a := ptr(&node{}), ints{1, 2}, table{}, make(pipe), four{1, 2, 3, 4}
	run(p, s, m, c, a)
	fmt.Println(p.n, s, m, a)
}
