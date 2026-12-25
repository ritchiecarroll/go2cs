package main

import "fmt"

type pt struct {
	x, y int
	next *pt
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	// a later target's index calls a function that reads the earlier store
	x := []int{1, 2, 3}
	g := func() int { return x[0] }
	x[0], x[g()] = 2, 50
	fmt.Println("call in index", x)

	m := map[string]int{"a": 1}
	key := func() string { return fmt.Sprint("n", m["a"]) }
	m["a"], m[key()] = 5, 6
	fmt.Println("call in map key", m)

	a := &pt{x: 1}
	b := &pt{x: 2}
	pick := func() *pt {
		if a.x == 1 {
			return a
		}
		return b
	}
	a.x, pick().y = 9, 77
	fmt.Println("call returns the pointer", *a, *b)

	// a later target's call panics before any store
	y := []int{1, 2, 3}
	bad := func() int { panic("operand") }
	try("call panics", func() { y[0], y[bad()] = 100, 200 })
	fmt.Println(y)

	// a division in a later index panics before any store
	z := 0
	d := []int{1, 2, 3}
	try("division", func() { d[0], d[1/z] = 100, 200 })
	fmt.Println(d)

	// a nested load panics before any store
	rows := [][]int{{1}, {2}}
	e := []int{1, 2, 3}
	try("nested slice load", func() { e[0], rows[len(e)][0] = 100, 200 })
	fmt.Println(e)

	var np *pt
	h := []int{1, 2, 3}
	try("nil pointer load", func() { h[0], np.next.x = 100, 200 })
	fmt.Println(h)

	var pp **int
	k := []int{1, 2, 3}
	try("double deref", func() { k[0], **pp = 100, 200 })
	fmt.Println(k)

	// a receive in a later index
	c := make(chan int, 1)
	r := []int{1, 2, 3}
	c <- 2
	r[0], r[<-c] = 7, 8
	fmt.Println("receive", r)

	// a call in a later target changes a value on the right
	v := 1
	set := func() int { v = 40; return 1 }
	w := []int{0, 0, 0}
	w[0], w[set()] = v, v
	fmt.Println("call changes the right side", w, v)

	// type assertion in a later index
	var any1 any = "s"
	u := []int{1, 2, 3}
	try("assertion", func() { u[0], u[any1.(int)] = 100, 200 })
	fmt.Println(u)

	// the operand of an earlier target is fixed before the stores
	i := 0
	q := []int{1, 2, 3}
	ip := &i
	*ip, q[i] = 2, 99
	fmt.Println("index through a pointer", q, i)
	s2 := []int{1, 2, 3}
	sp := &s2
	other := []int{4, 5, 6}
	*sp, s2[0] = other, 70
	fmt.Println("slice through a pointer", s2, other)
	n1, n2 := &pt{x: 1}, &pt{x: 2}
	n1.next = n2
	n1.next, n1.next.x = nil, 88
	fmt.Println("field then through it", n1.next == nil, n2.x)
	type box struct{ s []int }
	bx := &box{s: []int{1, 2}}
	old := bx.s
	bx.s, bx.s[0] = other, 33
	fmt.Println("slice field", bx.s, old)
}
