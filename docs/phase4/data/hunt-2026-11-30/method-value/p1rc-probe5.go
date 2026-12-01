package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

type other struct{ kind int }

type named node

type pair struct{ a, b node }

func apply(f func() int) bool { return f() > 0 }

func forms(ok bool, x any, pp **node, o other, ch chan node, m map[string]node, f func() node, a [2]node, pr *pair, s []node) bool {
	r := ok && apply(x.(node).Val)
	r = r && apply((*pp).Val)
	r = r && apply((**pp).Val)
	r = r && apply(node(o).Val)
	r = r && apply((<-ch).Val)
	r = r && apply(m["k"].Val)
	r = r && apply(f().Val)
	r = r && apply(a[1].Val)
	r = r && apply(pr.b.Val)
	r = r && apply((pr.a).Val)
	r = r && apply(node{kind: 3}.Val)
	r = r && apply(s[len(s)-1].Val)
	r = r && apply((&a[0]).Val)
	return r
}

func main() {
	n := &node{1}
	ch := make(chan node, 1)
	ch <- node{1}
	fmt.Println(forms(true, node{1}, &n, other{1}, ch, map[string]node{"k": {1}}, func() node { return node{1} }, [2]node{{1}, {1}}, &pair{node{1}, node{1}}, []node{{1}}))
}
