// Parentheses around a variable that is no pointer: the seat leaves these alone.
package main

import "fmt"

type node struct {
	n   int
	arr [2]int
}

func (v node) Val() int   { return v.n }
func (p *node) Bump() int { p.n++; return p.n }

type iface interface{ Val() int }

func named() (r node, err error) {
	(r).n = 4
	x := (r)
	x.n++
	y := &(r)
	y.n += 10
	return (r), (err)
}

func values(s node, a [3]int, sl []int, m map[string]int, f func() int, i iface, str string, c chan int) string {
	x := (s)
	x.n++
	y := &(s)
	y.n += 10
	(s).arr[1] = 7
	z := (a)
	z[0] = 9
	w := &(a)
	w[1] = 8
	q := (sl)
	q[0] = 5
	(m)["k"] = 3
	k := (m)
	k["j"] = 4
	(c) <- (s).n
	var e any = (s)
	var j iface = (s)
	t := (s).Val
	u := (&s).Bump
	u()
	return fmt.Sprint(s, x, a, z, sl, len(m), (f)(), (i).Val(), (str)[1:], <-(c), e.(node).n, j.Val(), t(), (s).Bump(), (*(&s)).n,
		len((sl)), cap((sl)), (sl)[0:1], (a)[1:], (str)+(str), (s) == (x), (a) == (z), (i) != nil)
}

func main() {
	r, err := named()
	fmt.Println(1, r, err)
	s := node{n: 1}
	sl := []int{1, 2}
	m := map[string]int{}
	c := make(chan int, 1)
	fmt.Println(2, values((s), [3]int{1, 2, 3}, (sl), (m), func() int { return 6 }, (s), "abc", (c)), s, sl, m)
	g := (s)
	g.n = 50
	h := &(g)
	h.n++
	var arr [2]node
	for i := range arr {
		v := (arr)[(i)]
		v.n = 9
		(arr)[(i)].n += (i) + 1
	}
	fmt.Println(3, s, g, arr, (h).n)
}
