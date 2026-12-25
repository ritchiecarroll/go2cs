package main

import (
	"errors"
	"fmt"
	"os"
	"unsafe"
)

type name string
type num int32
type node struct {
	v    int
	next *node
}
type shape interface{ Area() int }
type sq struct{ s int }

func (q sq) Area() int   { return q.s * q.s }
func (q *sq) grow() int  { q.s++; return q.s }

type rect struct{ w, h int }

func (r *rect) Area() int { return r.w * r.h }

func ptrs(head *node) {
	peek := func() int {
		if head == nil {
			return -1
		}
		return head.v
	}
	head, a := head.next, peek()
	fmt.Println("ptr param", head.v, a)
	head, b := nil, peek()
	fmt.Println("ptr nil", head == nil, b)
	cur := &node{v: 1, next: &node{v: 2}}
	at := func() int { return cur.v }
	cur, c := cur.next, at()
	fmt.Println("ptr local", cur.v, c)
	pp := &cur
	cur, d := &node{v: 9}, (*pp).v+at()
	fmt.Println("ptr addressed", cur.v, d, (*pp).v)
	var n node
	use := func() *node { return &n }
	n, e := node{v: 4}, use()
	fmt.Println("struct boxed", n.v, e.v)
}

func ifaces() {
	var s shape = sq{2}
	area := func() int { return s.Area() }
	s, a := &rect{2, 5}, area()
	fmt.Println("iface", s.Area(), a, fmt.Sprintf("%T", s))
	s, b := sq{3}, area()
	fmt.Println("iface value", s.Area(), b, fmt.Sprintf("%T", s))
	var x any = 1
	show := func() string { return fmt.Sprintf("%T %v", x, x) }
	x, c := "str", show()
	fmt.Println("any", x, c)
	x, d := 'r', show()
	fmt.Printf("%T %v %s\n", x, x, d)
	x, e := 2.5, show()
	fmt.Printf("%T %v %s\n", x, x, e)
	var err error
	st := func() string { return fmt.Sprint(err) }
	err, f := errors.New("one"), st()
	fmt.Println(err, f)
	err, g := os.ErrNotExist, st()
	fmt.Println(err, g)
}

func values() {
	arr := [3]int{1, 2, 3}
	sum := func() int { return arr[0] + arr[1] + arr[2] }
	arr, a := [3]int{4, 5, 6}, sum()
	fmt.Println("array", arr, a)
	brr := arr
	arr, b := brr, sum()
	arr[0] = 99
	fmt.Println("array copy", arr, brr, b)
	m := map[string]int{"a": 1}
	size := func() int { return len(m) }
	m, c := map[string]int{}, size()
	fmt.Println("map", m, c)
	sl := []int{1}
	push := func() []int { sl = append(sl, 5); return sl }
	sl, d := push(), push()
	fmt.Println("slice", sl, d)
	var nm name = "n"
	gn := func() name { nm += "x"; return nm }
	nm, e := gn(), gn()
	fmt.Printf("%v %v %T\n", nm, e, e)
	nm, lit := "lit", name("conv")+gn()
	fmt.Printf("%v %v %T\n", nm, lit, lit)
	var k num = 3
	gk := func() num { k *= 2; return k }
	k, h := gk(), gk()
	fmt.Printf("%v %v %T\n", k, h, h)
	k, i := 7, gk()
	k, u8, r := k+1, uint8(gk()), 'r'
	fmt.Printf("%v %v %v %v %T %T\n", k, i, u8, r, u8, r)
	q := sq{1}
	q, j := sq{10}, q.grow()
	fmt.Println("method on it", q, j)
	fl := 1.0
	gf := func() float64 { fl /= 2; return fl }
	fl, half, cst, big := gf(), gf(), 3, 1<<40
	fmt.Printf("%v %v %v %T %v %T\n", fl, half, cst, cst, big, big)
}

func strs(b []byte) {
	n := len(b)
	get := func() int { return n }
	n, s, t := 5, string(b), fmt.Sprint(get())
	fmt.Println(n, s+"!", t, s == "raw", len(s))
	n, s2 := get()+1, string(b[1:])
	if s2 == "aw" {
		fmt.Println("view", n, s2)
	}
	n, p := 8, unsafe.Pointer(&b[get()-6])
	fmt.Println(n, *(*byte)(p))
	n, bs, ok := 1, []byte("lit"), get() > 1
	fmt.Println(n, bs, ok)
	n, z := 2, func(k int) string { return fmt.Sprint(k, n) }
	fmt.Println(n, z(4))
}

func addressed() {
	x := 1
	get := func() int { return x }
	x, y := 2, get()
	py := &y
	*py += 10
	fmt.Println(x, y)
	x, z := 3, get()+y
	func() { z++ }()
	fmt.Println(x, z)
	if x, w := 4, get(); w > 0 {
		x, w := w, x
		fmt.Println(x, w)
	}
	for x, i := get(), 0; i < 2; x, i = x+1, i+1 {
		x, j := x*2, get()
		fmt.Print(x, j, " ")
	}
	fmt.Println()
	switch x, q := get(), x+1; {
	case x > 0:
		x, q := q, get()
		fmt.Println(x, q)
	default:
		_ = q
	}
}

func gen[T any, S ~[]T](s S, zero T) (T, int) {
	v := zero
	see := func() T { return v }
	v, old := s[0], see()
	v, n := s[1], len(s)
	_ = old
	s[0], s[1] = v, zero
	return s[0], n
}

func labels(xs []int) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("at %d: %v", n, r)
		}
	}()
	for i := 0; ; i++ {
		n, xs[i] = i, 0 // comment
	}
}

func stores() {
	xs := []int{1, 2, 3}
	fmt.Println(labels(xs))
	fmt.Println(xs)
	type pt struct{ a, b *int }
	v, w := 1, 2
	p := &pt{}
	p.a, xs[1] = &v, w
	fmt.Println(*p.a, xs)
	is := []any{nil, nil}
	sh := []shape{nil, nil}
	is[0], is[1] = 7, "s"
	sh[0], sh[1] = sq{2}, nil
	fmt.Println(is, sh[0].Area(), sh[1] == nil)
	u := []uint8{1, 2}
	c := uint8(250)
	u[0], u[1] = c+10, c-255
	fmt.Println(u)
	ps := []pt{{}, {}}
	ps[0], ps[1] = pt{a: &v}, pt{}
	st := []string{"", ""}
	st[0], st[1] = "a", "b"
	nm := name("z")
	ns := []name{"", ""}
	ns[0], ns[1] = nm, "lit"
	fmt.Println(*ps[0].a, st, ns)
	aa := [][2]int{{}, {}}
	one := [2]int{1, 1}
	aa[0], aa[1] = one, one
	one[0] = 5
	aa[0][1] = 7
	fmt.Println(aa, one)
	head := &node{}
	tail := head
	tail.next, tail = &node{v: 3}, tail.next
	fmt.Println(head.next.v, tail == nil)
	if xs[0], xs[1] = 5, 6; xs[0] == 5 {
		fmt.Println(xs)
	}
	for xs[0], xs[1] = 0, 9; xs[0] < 2; xs[0], xs[1] = xs[0]+1, 0 {
		fmt.Print(xs, " ")
	}
	fmt.Println()
}

func main() {
	ptrs(&node{1, &node{2, nil}})
	ifaces()
	values()
	strs([]byte("raw"))
	addressed()
	fmt.Println(gen([]int{4, 5}, 0))
	fmt.Println(gen([]string{"a", "b"}, "z"))
	stores()
}
