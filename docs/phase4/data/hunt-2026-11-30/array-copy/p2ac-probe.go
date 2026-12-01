package main

import "fmt"

type S struct {
	Arr [2]int
	N   int
}

type H struct {
	any any
	arr [2]int
	s   S
}

var g [2]int = [2]int{1, 2}

func retAny(h *H) any    { return h.arr }
func retArr(h *H) [2]int { return h.arr }
func retS(h *H) S        { return h.s }

func ifaceSites() {
	a := [2]int{1, 2}
	var i any
	i = a
	a[0] = 9
	h := &H{}
	h.any = a
	a[1] = 8
	m := map[string]any{}
	m["k"] = a
	a[0] = 7
	xs := []any{}
	xs = append(xs, a)
	a[0] = 6
	ch := make(chan any, 1)
	ch <- a
	a[0] = 5
	fmt.Println(i, h.any, m["k"], xs[0], <-ch)
	h.arr = [2]int{1, 2}
	r := retAny(h)
	h.arr[0] = 4
	fmt.Println(r)
}

func valueSites() {
	a := [2]int{1, 2}
	m := map[string][2]int{}
	m["k"] = a
	a[0] = 9
	v := m["k"]
	v[1] = 8
	xs := [][2]int{}
	xs = append(xs, a)
	a[0] = 7
	ys := make([][2]int, 1)
	copy(ys, xs)
	ys[0][1] = 6
	zs := append([][2]int{}, xs...)
	zs[0][0] = 5
	ch := make(chan [2]int, 1)
	ch <- a
	a[1] = 4
	w := <-ch
	fmt.Println(m["k"], v, xs, ys, zs, w, a)
	for k, mv := range m {
		mv[0] = 3
		fmt.Println(k, mv, m[k])
	}
	for _, e := range xs {
		e[0] = 2
	}
	fmt.Println(xs)
	b := [3]int{1, 2, 3}
	for i, e := range b {
		b[2] = 10
		fmt.Print(i, e, " ")
	}
	fmt.Println()
	h := &H{arr: [2]int{1, 2}, s: S{Arr: [2]int{3, 4}}}
	ra, rs := retArr(h), retS(h)
	h.arr[0] = 9
	h.s.Arr[0] = 9
	fmt.Println(ra, rs)
	p := &a
	c := *p
	c[0] = 0
	fmt.Println(a, c)
	x, y := [2]int{1, 1}, [2]int{2, 2}
	x, y = y, x
	x[0] = 5
	fmt.Println(x, y)
	nested := [2][2]int{{1, 2}, {3, 4}}
	row := nested[0]
	row[0] = 9
	fmt.Println(nested, row)
	ss := []S{{Arr: [2]int{1, 2}}}
	s0 := ss[0]
	s0.Arr[0] = 9
	ss = append(ss, ss[0])
	ss[1].Arr[1] = 8
	fmt.Println(ss, s0)
	f := func() [2]int { return g }
	gv := f()
	gv[0] = 9
	fmt.Println(g, gv)
}

func main() {
	ifaceSites()
	valueSites()
}
