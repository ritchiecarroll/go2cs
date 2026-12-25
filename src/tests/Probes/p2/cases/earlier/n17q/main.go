package main

import "fmt"

type node struct{ val int }
type np *node
type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

type stringer interface{ String() string }
type pt struct{ x, y int }

func (p pt) String() string { return fmt.Sprint(p.x) }

type ints []int

func plain(p *node, q *node, r np, x any, e error, s stringer, sl []int, a np, b *node, c pt, d ints, n int, m *myErr) {
	p = a
	q = a
	r = b
	x = n
	e = m
	s = c
	sl = d
	_, _, _, _, _, _, _ = p, q, r, x, e, s, sl
}

func main() { fmt.Println() }
