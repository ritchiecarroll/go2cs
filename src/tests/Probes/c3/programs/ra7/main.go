package main

import "fmt"

type eface any
type handler func(int) string
type names []string
type vec [3]int
type num = int
type base struct{ ID int }
type baseAlias = base

func f1() any { return struct{ V eface }{1} }
func f2() any { return struct{ V []eface }{[]eface{1}} }
func f3() any { return struct{ V handler }{func(i int) string { return "h" }} }
func f4() any { return struct{ V names }{names{"a"}} }
func f5() any { return struct{ V vec }{vec{1, 2, 3}} }
func f6() any { return struct{ V num }{1} }
func f7() any { return struct{ baseAlias }{base{1}} }
func f8() any {
	return struct {
		base
		_ int
		Z string
	}{base: base{1}, Z: "z"}
}
func f9() any {
	return struct {
		int
		string
	}{1, "s"}
}
func f10() any {
	return struct {
		int    int
		string string
	}{1, "s"}
}
func f11() any {
	return struct {
		V complex64
		W float32
	}{1, 2}
}
func f12() any { return struct{ V func() }{} }
func f13() any { return struct{ a, b, c, d, e, f, g, h, i int }{1, 2, 3, 4, 5, 6, 7, 8, 9} }
func f14() any {
	return struct {
		V [0]int
		W int
	}{W: 1}
}
func f15() any {
	return struct {
		V struct{}
		W int
	}{W: 1}
}
func f16() any { return struct{ V [2]vec }{[2]vec{{1}, {2}}} }
func f17() any { return struct{ V map[string]map[string][2]int }{} }
func f18() any { return struct{ V error }{} }

func main() {
	a, ok := f1().(struct{ V eface })
	fmt.Println(1, a.V, ok)
	_, ok = f1().(struct{ V any })
	fmt.Println(1, ok)
	b, ok := f2().(struct{ V []eface })
	fmt.Println(2, len(b.V), ok)
	_, ok = f2().(struct{ V []any })
	fmt.Println(2, ok)
	c, ok := f3().(struct{ V handler })
	fmt.Println(3, c.V != nil, ok)
	_, ok = f3().(struct{ V func(int) string })
	fmt.Println(3, ok)
	d, ok := f4().(struct{ V names })
	fmt.Println(4, d.V, ok)
	_, ok = f4().(struct{ V []string })
	fmt.Println(4, ok)
	e, ok := f5().(struct{ V vec })
	fmt.Println(5, e.V, ok)
	_, ok = f5().(struct{ V [3]int })
	fmt.Println(5, ok)
	f, ok := f6().(struct{ V int })
	fmt.Println(6, f.V, ok)
	_, ok = f7().(struct{ base })
	fmt.Println(7, ok)
	g, ok := f7().(struct{ baseAlias })
	fmt.Println(7, g.ID, ok)
	h, ok := f8().(struct {
		base
		_ int
		Z string
	})
	fmt.Println(8, h.ID, h.Z, ok)
	i, ok := f9().(struct {
		int
		string
	})
	fmt.Println(9, i.int, i.string, ok)
	_, ok = f10().(struct {
		int
		string
	})
	fmt.Println(10, ok)
	j, ok := f11().(struct {
		V complex64
		W float32
	})
	fmt.Println(11, j, ok)
	_, ok = f11().(struct {
		V complex128
		W float32
	})
	fmt.Println(11, ok)
	k, ok := f12().(struct{ V func() })
	fmt.Println(12, k.V == nil, ok)
	l, ok := f13().(struct{ a, b, c, d, e, f, g, h, i int })
	fmt.Println(13, l, ok)
	m, ok := f14().(struct {
		V [0]int
		W int
	})
	fmt.Println(14, m, ok)
	n, ok := f15().(struct {
		V struct{}
		W int
	})
	fmt.Println(15, n, ok)
	o, ok := f16().(struct{ V [2]vec })
	o.V[0][0] = 9
	fmt.Println(16, o, ok, f16())
	_, ok = f17().(struct{ V map[string]map[string][2]int })
	fmt.Println(17, ok)
	_, ok = f17().(struct{ V map[string]map[string][3]int })
	fmt.Println(17, ok)
	q, ok := f18().(struct{ V error })
	fmt.Println(18, q.V == nil, ok)
}
