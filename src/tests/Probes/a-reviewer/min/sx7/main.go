// Syntax that gofmt keeps and people rarely write, part 3: composite literals with elided types and keys,
// rare operators, odd declarations, variadics, type parameter lists, method values and expressions.
package main

import (
	"fmt"
	"sort"
	"strings"
)

type P struct{ x, y int }
type Line struct{ a, b P }
type Tree struct {
	v    int
	l, r *Tree
}
type Color int

const (
	Red Color = iota
	Green
	Blue
)

type (
	Celsius float64
	Pair    [2]int
	Op      func(int, int) int
	Named   interface{ Name() string }
	Both    interface {
		Named
		fmt.Stringer
		Name() string
	}
)

type N struct{ s string }

func (n N) Name() string   { return n.s }
func (n N) String() string { return "N(" + n.s + ")" }
func (n *N) Set(s string)  { n.s = s }

type Num interface{ ~int | ~int64 | ~float64 }

func Sum[T Num](xs ...T) (t T) {
	for _, x := range xs {
		t += x
	}
	return
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Deref[P interface{ *T }, T any](p P) T { return *p }

func Keys[M ~map[K]V, K comparable, V any](m M) int { return len(m) }

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T)  { s.items = append(s.items, v) }
func (s *Stack[_]) Len() int  { return len(s.items) }
func (s Stack[E]) Top() (e E) { return s.items[len(s.items)-1] }

func variadic(pre string, xs ...int) string { return fmt.Sprint(pre, len(xs), xs == nil, xs) }

func multi() (int, string, error) { return 1, "m", nil }

func take(a int, b string, c error) string { return fmt.Sprint(a, b, c) }

var (
	g1, g2     = 1, "two"
	g3, g4, g5 = multi()
	g6         int
	g7, g8     float64 = 1, 2.5
)

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	try("elided types in composite literals", func() string {
		ps := []P{{1, 2}, {x: 3}, {}}
		pp := []*P{{1, 2}, {y: 5}, nil}
		ls := []Line{{P{1, 2}, P{3, 4}}, {a: P{5, 6}}}
		mm := map[P]string{{1, 2}: "a", {3, 4}: "b"}
		mv := map[string]P{"k": {7, 8}}
		mp := map[string]*P{"k": {9, 10}}
		nested := [][]P{{{1, 1}}, {{2, 2}, {3, 3}}, {}}
		arr := [...][2]int{{1, 2}, {3, 4}}
		ma := map[[2]int][]string{{1, 2}: {"x", "y"}}
		tr := &Tree{1, &Tree{v: 2}, &Tree{3, nil, &Tree{v: 4}}}
		anon := []struct {
			n string
			p *P
		}{{"a", &P{1, 2}}, {n: "b"}}
		return fmt.Sprint(ps, *pp[0], *pp[1], pp[2] == nil, ls, mm, mv, *mp["k"], nested, arr, ma, tr.r.r.v, tr.l.v, anon[0].n, *anon[0].p, anon[1].p == nil, len(arr))
	})
	try("keys in array and slice literals", func() string {
		a := [...]int{5: 1, 2, 1: 7}
		b := []string{2: "c", 0: "a"}
		c := [...]string{Blue: "blue", Red: "red", Green: "green"}
		d := [4]int{1, 2}
		e := []int{9: 0}
		f := [...]rune{'a': 1, 'c': 3}
		g := [2][3]int{1: {2: 9}}
		h := []P{2: {1, 2}, {3, 4}}
		const idx = 3
		i := [...]bool{idx * 2: true}
		return fmt.Sprint(a, len(a), b, len(b), c, len(c), d, len(e), len(f), f['c'], g, h, len(h), len(i), i[6])
	})
	try("rare operators", func() string {
		x, y := 0b1111_0000, 0b1010_1010
		a := x &^ y
		b := x
		b &^= 0b0011_0000
		c := -7 % 3
		d := -7 / 2
		e := 7 % -3
		f := 1 << 3 >> 1
		g := ^x
		h := ^uint8(1)
		var i uint8 = 200
		i += 100
		j := int8(127)
		j++
		k := x ^ y
		k ^= 0xff
		l := 1<<62 | 1
		m := uint32(1) << 31 >> 31
		var sh uint = 70
		o := 1 << sh >> sh
		p := int64(-1) >> 63
		q := uint64(1<<64 - 1)
		r := +x - -y + ^0
		s := !(x > y) != (x < y)
		t := 5.0 / 2
		u := 5 / 2
		v := 5 / 2.0
		w := "a"+"b" < "ab"+"c"
		z := 'a' < 'b' == true
		return fmt.Sprint(a, b, c, d, e, f, g, h, i, j, k, l, m, o, p, q, r, s, t, u, v, w, z)
	})
	try("slices with three indexes and strings by index", func() string {
		a := []int{0, 1, 2, 3, 4, 5}
		b := a[1:3:4]
		c := a[:2:2]
		d := append(c, 99)
		e := a[2:][1:][:1]
		arr := [5]int{1, 2, 3, 4, 5}
		f := arr[1:2:3]
		pa := &arr
		g := pa[3:]
		s := "héllo"
		h := s[1:3]
		i := s[len(s)-1]
		j := a[len(a):]
		k := a[:0]
		var nilSlice []int
		l := nilSlice[:0:0]
		m := (*[2]int)(a[4:])
		n := [3]int(a[1:4])
		return fmt.Sprint(b, len(b), cap(b), c, cap(c), d, a[2], e, cap(e), f, cap(f), g, len(h), []byte(h), i, len(j), cap(j), len(k), cap(k), l == nil, *m, n, s[2:], len("héllo"[:2]))
	})
	try("odd declarations", func() string {
		var a, b int = 1, 2
		var c, d = 3, "d"
		var (
			e    int
			f, g = multi2()
			h    = e + 1
		)
		var i, j, k = multi()
		type local struct{ v int }
		type (
			la = local
			lb local
		)
		const (
			x, y = 1, "y"
			z    = x + 2
		)
		l, m := local{1}, la{2}
		o := lb(l)
		var p interface{ Name() string } = N{"n"}
		var q func(int) (int, error)
		var r [0]int
		var s struct{}
		var t *struct{ a, b int }
		var u map[string][]map[int]*P
		var v chan<- int
		var w <-chan int
		return fmt.Sprint(a, b, c, d, e, f, g, h, i, j, k, l, m, o, p.Name(), q == nil, r, len(r), s, t == nil, u == nil, v == nil, w == nil, x, y, z, g1, g2, g3, g4, g5, g6, g7, g8)
	})
	try("variadics and multiple results", func() string {
		xs := []int{1, 2}
		var none []int
		return strings.Join([]string{variadic("a"), variadic("b", 1), variadic("c", xs...), variadic("d", none...), variadic("e", []int{}...), take(multi()), fmt.Sprint(multi()), fmt.Sprintln("x", 1), fmt.Sprint(append([]byte("a"), "bc"...)), fmt.Sprint(append(xs[:1:1], xs...)), fmt.Sprint(Sum[int](), Sum(1.5, 2), Sum(xs...))}, ";")
	})
	try("type parameter lists", func() string {
		p := P{1, 2}
		var st Stack[string]
		st.Push("a")
		st.Push("b")
		si := Stack[Pair]{}
		si.Push(Pair{1, 2})
		strs := Map([]int{1, 2}, func(i int) string { return fmt.Sprint(i * 2) })
		lens := Map[string, int](strs, func(s string) int { return len(s) })
		km := map[Color]string{Red: "r"}
		f := Sum[Celsius]
		return fmt.Sprint(Deref(&p), Deref[*int](new(int)), st.Len(), st.Top(), si.Top(), strs, lens, Keys(km), f(1.5, 2.5), Sum[int64](1, 2), fmt.Sprintf("%T %T", st, si))
	})
	try("method values and expressions", func() string {
		v := N{"a"}
		p := &v
		f1 := v.Name
		f2 := p.Name
		f3 := p.Set
		f4 := N.Name
		f5 := (*N).Name
		f6 := (*N).Set
		f7 := Named.Name
		f8 := fmt.Stringer.String
		v.s = "b"
		f3("c")
		r1, r2 := f1(), f2()
		f6(p, "d")
		var b Both = v
		fs := []func() string{v.String, p.String, b.Name, b.String}
		var out []string
		for _, f := range fs {
			out = append(out, f())
		}
		ops := map[string]Op{"add": func(a, b int) int { return a + b }, "sub": func(a, b int) int { return a - b }}
		names := make([]string, 0)
		for k := range ops {
			names = append(names, k)
		}
		sort.Strings(names)
		return fmt.Sprint(r1, r2, f4(v), f5(p), f7(v), f8(p), out, names, ops["sub"](5, 2), Op.apply(ops["add"], 1, 2), Celsius.F(100), Pair{3, 4}.Swap(), Color(1), Color.String(Blue))
	})
	try("function literals and closures in odd places", func() string {
		a := func() int { return 1 }()
		b := func(x int) func(int) int { return func(y int) int { return x + y } }(2)(3)
		c := []func() int{func() int { return 4 }, func() int { return 5 }}[1]()
		d := map[string]func() string{"k": func() string { return "v" }}["k"]()
		e := struct{ f func() int }{func() int { return 6 }}.f()
		var f func(int) int
		f = func(n int) int {
			if n < 2 {
				return 1
			}
			return n * f(n-1)
		}
		g := func(fs ...func() int) (t int) {
			for _, fn := range fs {
				t += fn()
			}
			return
		}(func() int { return 1 }, func() int { return 2 })
		ch := make(chan func() string, 1)
		ch <- func() string { return "sent" }
		h := (<-ch)()
		var i interface{} = func() int { return 7 }
		j := i.(func() int)()
		return fmt.Sprint(a, b, c, d, e, f(5), g, h, j)
	})
	try("struct conversions and comparisons", func() string {
		type A struct {
			X int `json:"x"`
			Y string
		}
		type B struct {
			X int
			Y string `xml:"y"`
		}
		a := A{1, "y"}
		b := B(a)
		c := struct {
			X int
			Y string
		}(b)
		d := A(c)
		var e interface{} = a
		var f interface{} = b
		g := [2]P{{1, 2}, {3, 4}} == [...]P{{1, 2}, {3, 4}}
		h := struct{ a, b int }{1, 2} == struct{ a, b int }{1, 2}
		i := Line{P{1, 2}, P{3, 4}} != Line{a: P{1, 2}}
		var j, k interface{} = P{1, 2}, P{1, 2}
		var l, m interface{} = &P{}, &P{}
		return fmt.Sprint(b, c, d == a, e == f, e == interface{}(d), g, h, i, j == k, l == m, c == struct {
			X int
			Y string
		}{1, "y"})
	})
}

func multi2() (float64, bool) { return 2.5, true }

func (o Op) apply(a, b int) int { return o(a, b) }

func (c Celsius) F() Celsius { return c*9/5 + 32 }

func (p Pair) Swap() Pair { return Pair{p[1], p[0]} }

func (c Color) String() string { return [...]string{"R", "G", "B"}[c] }
