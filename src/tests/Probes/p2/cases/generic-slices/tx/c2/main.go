package main

import "fmt"

type box[E any] struct{ v []E }
type my []int

func lits[S ~[]E, E any](s S) [][]E        { return [][]E{[]E(s)} }
func mapl[S ~[]E, E any](s S) map[int][]E  { return map[int][]E{1: []E(s)} }
func litv[S ~[]E, E any](s S) box[E]       { return box[E]{v: []E(s)} }
func litp[S ~[]E, E any](s S) *box[E]      { return &box[E]{[]E(s)} }
func anon[S ~[]E, E any](s S) int          { return len(struct{ v []E }{[]E(s)}.v) }
func arr[S ~[]E, E any](s S) [2][]E        { return [2][]E{[]E(s)} }
func asg[S ~[]E, E any](s S) ([]E, box[E]) { var b box[E]; b.v = s; var v []E = s; return v, b }

func main() {
	x := my{1, 2, 3}
	b, p := litv(x), litp(x)
	l, m, a := lits(x), mapl(x), arr(x)
	v, f := asg(x)
	x[0] = 9
	fmt.Println(b, *p, l, m, a, anon(x), v, f)
	fmt.Println(litv[my](nil).v == nil, lits[my](nil)[0] == nil)
}
