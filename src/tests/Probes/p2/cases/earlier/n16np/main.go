package main

import "fmt"

type node struct{ val int }

type np *node

func param(p *node, ch chan np) int {
	select {
	case p = <-ch:
	}
	return p.val
}

func local(ch chan np) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func localOk(ch chan np) (int, bool) {
	var q *node
	var ok bool
	select {
	case q, ok = <-ch:
	}
	return q.val, ok
}

func plain(p *node, ch chan np) int {
	p = <-ch
	return p.val
}

func named(ch chan *node) int {
	var r np
	select {
	case r = <-ch:
	}
	return r.val
}

func main() {
	ch := make(chan np, 1)
	ch <- &node{2}
	fmt.Println(param(&node{1}, ch))
	ch <- &node{3}
	fmt.Println(local(ch))
	ch <- &node{4}
	fmt.Println(localOk(ch))
	ch <- &node{5}
	fmt.Println(plain(&node{1}, ch))
	c2 := make(chan *node, 1)
	c2 <- &node{6}
	fmt.Println(named(c2))
}
