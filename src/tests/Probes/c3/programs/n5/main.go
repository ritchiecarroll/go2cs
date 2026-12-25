package main

import "fmt"

type T struct{ a [2]int }

func main() {
	s := make([]int, 3, 10)
	a := append(s, 1)
	b := append(s, 2)
	fmt.Println("01", a[3], b[3], len(s), cap(a[1:]), cap(s[1:2:5]))
	c := s[2:2]
	c = append(c, 9, 8)
	fmt.Println("02", s, a, c, len(c), cap(c))
	d := s[:5]
	fmt.Println("03", d)
	copy(d[1:], d)
	fmt.Println("04", d)
	copy(d, d[2:])
	fmt.Println("05", d)
	arr := [5]int{1, 2, 3, 4, 5}
	p := &arr
	e := p[1:3:4]
	e = append(e, 40)
	e = append(e, 50)
	e[0] = 20
	fmt.Println("06", arr, e, len(e))
	f := p[:]
	f[4] = 55
	*p = [5]int{9, 9, 9, 9, 9}
	fmt.Println("07", f, arr)
	g := [2]int(f)
	h := (*[2]int)(f[1:])
	h[0] = 1
	g[0] = 2
	fmt.Println("08", f, g, *h)
	func() {
		defer func() { fmt.Println("09", recover()) }()
		_ = [6]int(f)
	}()
	func() {
		defer func() { fmt.Println("10", recover()) }()
		i := 6
		_ = f[2:i]
	}()
	func() {
		defer func() { fmt.Println("11", recover()) }()
		i := 4
		_ = f[i:2]
	}()
	func() {
		defer func() { fmt.Println("12", recover()) }()
		i := 3
		_ = f[:i:2]
	}()
	func() {
		defer func() { fmt.Println("13", recover()) }()
		i := -1
		_ = f[i]
	}()
	func() {
		defer func() { fmt.Println("14", recover()) }()
		i := 9
		_ = "abc"[i:]
	}()
	func() {
		defer func() { fmt.Println("15", recover()) }()
		n := -1
		_ = make([]int, n)
	}()
	var nilS []int
	fmt.Println("16", nilS == nil, nilS[:0] == nil, append(nilS) == nil, len(nilS[0:0:0]), append([]int{}, nilS...) == nil)
	fmt.Println("17", (*[0]int)(nilS) == nil, (*[0]int)([]int{}) == nil, [0]int(nilS))
	z := [0]int{}
	zs := z[:]
	zs = append(zs, 1)
	fmt.Println("18", zs, len(z), z == [0]int{})
	ts := make([]T, 1, 4)
	t2 := append(ts, T{[2]int{1, 1}})
	t3 := append(ts, T{[2]int{2, 2}})
	t3[1].a[0] = 3
	fmt.Println("19", t2, t3)
	t4 := ts[:4]
	t4[2].a[1] = 5
	t5 := append(t2, t4[2])
	t5[2].a[0] = 6
	fmt.Println("20", t4, t5)
	ss := [][]int{{1, 2, 3}, {4, 5, 6}}
	r := ss[0][:1]
	r = append(r, 99)
	ss2 := append([][]int(nil), ss...)
	ss2[1][0] = 44
	ss2[0] = nil
	fmt.Println("21", ss, ss2, r)
	x := []int{1, 2, 3, 4, 5}
	x = append(x[:1], x[2:]...)
	fmt.Println("22", x, x[:5])
	x = append(x, x...)
	fmt.Println("23", x, len(x))
	y := x[:2]
	y = append(y, x[4:]...)
	fmt.Println("24", x, y)
	i := 0
	q := []int{0, 0, 0}
	i, q[i] = 1, 7
	q[i], i = 8, 2
	fmt.Println("25", q, i)
	var caps []int
	var gr []byte
	for range 3000 {
		gr = append(gr, 1)
		if len(caps) == 0 || caps[len(caps)-1] != cap(gr) {
			caps = append(caps, cap(gr))
		}
	}
	fmt.Println("26", caps)
	caps = nil
	var gs []string
	for range 600 {
		gs = append(gs, "")
		if len(caps) == 0 || caps[len(caps)-1] != cap(gs) {
			caps = append(caps, cap(gs))
		}
	}
	fmt.Println("27", caps)
	caps = nil
	var gt []struct {
		a int64
		b int8
		c [3]int16
	}
	for range 300 {
		gt = append(gt, struct {
			a int64
			b int8
			c [3]int16
		}{})
		if len(caps) == 0 || caps[len(caps)-1] != cap(gt) {
			caps = append(caps, cap(gt))
		}
	}
	fmt.Println("28", caps)
	fmt.Println("29", cap(append([]int{1, 2, 3}, 4, 5, 6, 7)), cap(append([]byte("abc"), "defghijklm"...)), cap(append([]int32(nil), 1, 2, 3)), cap(append([]T{{}}, T{}, T{})), cap([]byte("hello world, this is more than 32 bytes")), cap([]rune("abc")))
	m := make(map[string][]int)
	m["a"] = append(m["a"], 1)
	v := m["a"]
	v = append(v, 2)
	m["a"] = append(m["a"], 3, 4)
	v[0] = 100
	fmt.Println("30", m, v)
	func(a ...int) { a[0] = -1 }(x...)
	fmt.Println("31", x[0])
	w := [...][]int{{1}, {2, 3}}
	w2 := w
	w2[1][0] = 20
	w2[0] = append(w2[0], 5)
	fmt.Println("32", w, w2)
	for i, el := range arr {
		arr[4] = 1000
		if i == 4 {
			fmt.Println("33", el)
		}
	}
	for i := range p {
		p[i] = i
	}
	fmt.Println("34", arr, f)
	var np *[4]int
	for i := range np {
		fmt.Print(i)
	}
	fmt.Println(" 35", len(np), cap(np))
	func() {
		defer func() { fmt.Println("36", recover()) }()
		for _, v := range np {
			fmt.Print(v)
		}
	}()
}
