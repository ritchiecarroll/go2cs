// Comments between the parentheses around a pointer variable, and parentheses that stay: around a variable that
// holds no pointer, around a field, around a dereference.
package main

import "fmt"

type box struct {
	n    int
	next *box
}

func take(p *box) int { return p.n }

func pick(p *box) *box {
	return ( /* the result */ p)
}

func main() {
	p := &box{n: 1, next: &box{n: 2}}
	x := ( /* before */ p)
	y := (p /* after */)
	z := ( // a line comment
	p)
	x.n++
	y.n++
	z.n++
	fmt.Println("1:", p.n, x == p, y == p, z == p)
	if ( /* a condition */ p) != nil {
		fmt.Println("2:", take( /* an argument */ (p) /* done */), pick(p) == p)
	}
	// parentheses that stay
	i := 3
	j := (i)
	j++
	f := (p.next)
	f.n++
	d := (*p)
	d.n = 100
	(*p).n++
	q := (&d)
	q.n++
	var e any = (p)
	fmt.Println("3:", i, j, p.next.n, d.n, p.n, e == any(p), (p.n), (i)+(j), (*(p)).n, ((*p)).n)
	l := []*box{(p), (p.next), (q)}
	fmt.Println("4:", len(l), l[0] == p, l[1] == p.next, l[2] == &d)
}
