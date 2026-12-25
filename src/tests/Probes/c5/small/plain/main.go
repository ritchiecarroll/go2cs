package main

import "fmt"

type node struct {
	val         int
	left, right *node
	arr         [3]int
	m           map[string]int
	any         any
	err         error
	s           string
	f           func() int
}
type E struct{ s string }

func (e E) Error() string { return e.s }

type inner struct{ a, b int }
type outer struct {
	inner
	p *inner
}
type color int8

func three() (int, string, error) { return 1, "two", E{"three"} }

func swapP(p, q *int)         { *p, *q = *q, *p }
func setP(p, q *int)          { *p, *q = 5, 6 }
func setV(p, q *[3]int)       { p[0], q[1] = 5, 6 }
func setS(p, q *node, v node) { *p, *q = v, v; p.arr[0] = 42 }

func (n *node) rotate() {
	n.left, n.right, n.val = n.right, n.left, n.val+1
}
func (n *node) link(o *node) { n.left, o.right = o, n }

func Gen[T any](s []T, i, j int, a, b T)            { s[i], s[j] = a, b }
func GenM[K comparable, V any](m map[K]V, a, b K, v V) { m[a], m[b] = v, v }
func GenSwap[S ~[]T, T any](s S)                    { s[0], s[len(s)-1] = s[len(s)-1], s[0] }

func main() {
	a := []int{1, 2, 3, 4}
	i, j := 0, 3
	a[i], a[j] = a[j], a[i]
	a[1], a[2] = a[2], a[1]
	a[i], a[j], a[1] = 10, 20, 30
	fmt.Println(a)
	an := make([]any, 5)
	an[0], an[1], an[2], an[3], an[4] = 1, "two", nil, 'x', 2.5
	fmt.Printf("%v %T %T %T %T\n", an, an[0], an[1], an[3], an[4])
	e := make([]error, 3)
	v := E{"v"}
	e[0], e[1], e[2] = v, nil, v
	fmt.Println(e)
	arr := [3]int{1, 2, 3}
	aa := make([][3]int, 2)
	aa[0], aa[1] = arr, arr
	aa[0][0] = 99
	fmt.Println(aa, arr)
	ns := make([]node, 2)
	nv := node{val: 3, arr: arr}
	ns[0], ns[1] = nv, nv
	ns[0].arr[1] = 77
	fmt.Println(ns[0].arr, ns[1].arr, nv.arr)
	m := map[string]any{}
	m["a"], m["b"], m["c"] = 1, "x", nil
	fmt.Println(m)
	mi := map[any]int{}
	mi[1], mi["s"], mi[2.5] = 1, 2, 3
	fmt.Println(mi)
	bs := make([]byte, 3)
	var x8 byte = 200
	bs[0], bs[1], bs[2] = x8+100, 'b', ^x8
	fmt.Println(bs)
	i8 := make([]int8, 2)
	var s8 int8 = 127
	i8[0], i8[1] = s8+1, -s8
	fmt.Println(i8)
	cs := make([]color, 2)
	cs[0], cs[1] = 4, 5
	fmt.Println(cs)
	fl := make([]float32, 3)
	fl[0], fl[1], fl[2] = 1, 0.1, 1e10
	fmt.Println(fl)
	ss := make([]string, 3)
	w := "w"
	ss[0], ss[1], ss[2] = "", w+"tail", "lit"
	fmt.Println(ss)
	fs := make([]func() int, 2)
	k := 3
	fk := func() int { return k }
	fs[0], fs[1] = fk, nil
	fmt.Println(fs[0](), fs[1] == nil)
	n1, n2 := &node{val: 1}, &node{val: 2}
	n1.left, n2.right = n2, n1
	n1.any, n2.err = "boxed", v
	n1.s, n2.s = "s1", w
	n1.f, n2.m = fk, nil
	fmt.Println(n1.left.val, n2.right.val, n1.any, n2.err, n1.s, n2.s, n1.f(), n2.m == nil)
	n1.rotate()
	n1.link(n2)
	fmt.Println(n1.left == n2, n1.right == n2, n1.val)
	p, q := 1, 2
	swapP(&p, &q)
	fmt.Println(p, q)
	setP(&p, &q)
	fmt.Println(p, q)
	setP(&p, &p)
	fmt.Println(p)
	b1, b2 := [3]int{}, [3]int{}
	setV(&b1, &b2)
	setV(&b1, &b1)
	fmt.Println(b1, b2)
	setS(n1, n2, node{val: 8})
	fmt.Println(n1.val, n2.val, n1.arr, n2.arr)
	o1, o2 := &outer{p: &inner{}}, &outer{p: &inner{}}
	o1.a, o2.b, o1.p.a, o2.p.b = 1, 2, 3, 4
	fmt.Println(*o1.p, *o2.p, o1.inner, o2.inner)
	g := []string{"a", "b", "c"}
	Gen(g, 0, 2, "x", "y")
	GenSwap(g)
	gm := map[string][]int{}
	GenM(gm, "a", "b", []int{1})
	fmt.Println(g, gm)
	Gen([]node{{}, {}}, 0, 1, nv, nv)
	var err error
	var one int
	var two string
	one, two, err = three()
	a[0], ss[0], e[0] = three()
	fmt.Println(one, two, err, a, ss, e)
	r, ok := m["a"]
	a[1], ok = mi["s"]
	fmt.Println(r, ok, a)
	_, a[0] = 1, 2
	a[0], _, a[1] = 3, 4, 5
	fmt.Println(a)
	for i, a[0] = 0, 100; i < 3; i, a[1] = i+1, i*2 {
		a[2], a[3] = i, a[2]
	}
	fmt.Println(i, a)
	if a[0], a[1] = 7, 8; a[0] == 7 {
		fmt.Println("if", a)
	}
	switch a[0], a[1] = 9, 10; a[0] {
	case 9:
		a[2], a[3] = 11, 12
		fmt.Println("case", a)
	}
	var fns []func()
	for t := 0; t < 3; t++ {
		fns = append(fns, func() { a[t], a[3] = t*10, t; b1[0], b2[t] = t, t })
	}
	for _, f := range fns {
		f()
	}
	fmt.Println(a, b1, b2)
loop:
	for {
		a[0], a[3] = -1, -2
		break loop
	}
	fmt.Println(a)
	x := 1
	{
		x, y := 2, x
		x, a[0] = y, x
		fmt.Println(x, y, a)
	}
	pa := &arr
	pa[0], a[1] = 71, 72
	(*pa)[1], (a)[2] = 73, 74
	fmt.Println(arr, a, x)
	grid := [][]int{{1, 2}, {3, 4}}
	grid[0][1], grid[1][0] = grid[1][0], grid[0][1]
	grid[0][0], grid[1][1] = 8, 9
	fmt.Println(grid)
	done := make(chan bool)
	go func() { defer close(done); a[0], a[1] = 81, 82 }()
	<-done
	defer func() { fmt.Println("end", a, recover()) }()
	a[0], a[9] = 91, 92
}
