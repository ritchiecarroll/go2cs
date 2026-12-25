package main

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

type flag bool
type count int
type done struct{ name string }

func (d done) Error() string  { return "done " + d.name }
func (d done) String() string { return d.name }

type other struct{}

func (other) Error() string { return "other" }

const tc string = "tc"
const k8 int8 = 3

func seven7() int { return 7 }

type flagFns []func() flag
type vfns []func(...int) int
type mkS []func() func() string
type mkI []func() func() int
type i8s []func() int8
type bys []func() byte
type bools []func() bool
type uints []func() uint
type i64s []func() int64
type named []func() (n int, err error)
type pairs []func() (int, error)
type errs []func() error
type strs []func() string
type durs []func() time.Duration
type f64s []func() float64
type f32s []func() float32
type rchans []func() <-chan int
type anys []func() any
type ptrs []func() *done
type counts []func() count
type runes []func() rune
type ints []func() []int
type voids []func()
type voidI []func(int)
type voidV []func(...string)
type oks []func() (int, bool)
type byPtr []func(*done) string
type swaps []func(a, b int) (int, int)
type hof []func(func(int) int) int
type anyOk []func(any) bool
type blanks []func(int, string) int
type gens[T any] []func() T

func mk[T any](v T) gens[T] {
	var g gens[T]
	g = append(g, func() T { return v })
	g = append(g, func() T { var z T; return z })
	return g
}

func main() {
	a, b, n := 2, 3, uint(4)
	c := a < b
	d := done{"d"}
	s := "s"
	var a8, b8 int8 = 100, 20
	var bb byte = 250
	f := 1.5
	x := 9
	r := 'q'
	xs := []int{1, 2, 3}
	ch := make(chan int, 1)
	m := map[string]int{"a": 1}
	var err error = other{}

	p1 := append(flagFns{}, func() flag { return a < b })
	fmt.Printf("1 %T %v\n", p1, p1[0]())

	p2 := append(vfns{}, func(xs ...int) int { return len(xs) })
	fmt.Printf("2 %T %v\n", p2, p2[0](1, 2, 3))

	p3 := append(mkS{}, func() func() string { return d.String })
	p3b := append(mkI{}, func() func() int { return seven7 })
	fmt.Printf("3 %T %v %T %v\n", p3, p3[0]()(), p3b, p3b[0]()())

	p4 := append(i8s{}, func() int8 { return a8 + b8 }, func() int8 { return k8 }, func() int8 { return k8 + 1 })
	p4b := append(bys{}, func() byte { return bb + 10 })
	fmt.Printf("4 %T %v %v %v %T %v\n", p4, p4[0](), p4[1](), p4[2](), p4b, p4b[0]())

	p5 := append(bools{}, func() bool { return a < b }, func() bool { return c && !c })
	fmt.Printf("5 %T %v %v\n", p5, p5[0](), p5[1]())

	p6 := append(uints{}, func() uint { return 1 << n })
	p6b := append(i64s{}, func() int64 { return 1 << n })
	fmt.Printf("6 %T %v %T %v\n", p6, p6[0](), p6b, p6b[0]())

	p7 := append(named{}, func() (n int, err error) { n = 3; return }, func() (n int, err error) { n = 4; return n, err })
	n7, e7 := p7[0]()
	n7b, _ := p7[1]()
	fmt.Printf("7 %T %v %v %v\n", p7, n7, e7, n7b)

	p8 := append(pairs{}, func() (int, error) { return strconv.Atoi("7") }, func() (int, error) { return x, err })
	n8, e8 := p8[0]()
	n8b, e8b := p8[1]()
	fmt.Printf("8 %T %v %v %v %v\n", p8, n8, e8, n8b, e8b)

	p9 := append(errs{}, func() error {
		if c {
			return d
		}
		return other{}
	}, func() error {
		if !c {
			return nil
		}
		return d
	}, func() error {
		if !c {
			return d
		}
		return err
	}, func() error {
		if !c {
			return fmt.Errorf("never")
		}
		return nil
	}, func() error { return err })
	fmt.Printf("9 %T %v %v %v %v %v\n", p9, p9[0](), p9[1](), p9[2](), p9[3](), p9[4]())

	p10 := append(strs{}, func() string { return s + "x" }, func() string { return "a" + s }, func() string { return tc }, func() string { return tc + "x" }, func() string { return s[:1] })
	fmt.Printf("10 %T %v %v %v %v %v\n", p10, p10[0](), p10[1](), p10[2](), p10[3](), p10[4]())

	p11 := append(durs{}, func() time.Duration { return 5 * time.Second }, func() time.Duration { return time.Duration(x) * time.Millisecond })
	p11b := append(f64s{}, func() float64 { return math.Sqrt(4) }, func() float64 { return f * 2 })
	p11c := append(f32s{}, func() float32 { return float32(x) / 2 })
	fmt.Printf("11 %T %v %v %T %v %v %T %v\n", p11, p11[0](), p11[1](), p11b, p11b[0](), p11b[1](), p11c, p11c[0]())

	ch <- 5
	p13 := append(rchans{}, func() <-chan int { return ch })
	fmt.Printf("13 %T %v\n", p13, <-p13[0]())

	p14 := append(anys{}, func() any { return x }, func() any { return d })
	fmt.Printf("14 %T %v %v\n", p14, p14[0](), p14[1]())

	p15 := append(ptrs{}, func() *done { return &d }, func() *done { return new(done) })
	fmt.Printf("15 %T %v %q\n", p15, p15[0]().name, p15[1]().name)

	p16 := append(mkI{}, func() func() int { return func() int { return x } }, func() func() int { return func() int { return 1 } })
	fmt.Printf("16 %T %v %v\n", p16, p16[0]()(), p16[1]()())

	g := mk("g")
	fmt.Printf("17 %T %q %q\n", g, g[0](), g[1]())

	p18 := append(byPtr{}, func(p *done) string { return p.name })
	p18b := append(swaps{}, func(a, b int) (int, int) { return b, a })
	p18c := append(hof{}, func(f func(int) int) int { return f(1) })
	p18d := append(anyOk{}, func(v any) bool { _, ok := v.(done); return ok })
	p18e := append(blanks{}, func(_ int, _ string) int { return x })
	s1, s2 := p18b[0](1, 2)
	fmt.Printf("18 %T %v %T %v %v %T %v %T %v %T %v\n", p18, p18[0](&d), p18b, s1, s2, p18c, p18c[0](func(i int) int { return i + 41 }), p18d, p18d[0](d), p18e, p18e[0](0, ""))

	p20 := append(counts{}, func() count { return count(x) }, func() count { return count(x) + 1 })
	p21 := append(runes{}, func() rune { return r + 1 }, func() rune { return rune(s[0]) })
	p22 := append(ints{}, func() []int { return xs[1:] }, func() []int { return append(xs, 4) })
	fmt.Printf("20 %T %v %v %T %v %v %T %v %v\n", p20, p20[0](), p20[1](), p21, p21[0](), p21[1](), p22, p22[0](), p22[1]())

	p23 := append(voids{}, func() { x++ })
	p23b := append(voidI{}, func(int) { x++ }, func(i int) { x += i })
	p23c := append(voidV{}, func(ss ...string) { x += len(ss) })
	p23[0]()
	p23b[0](0)
	p23b[1](10)
	p23c[0]("a", "b")
	fmt.Printf("23 %T %T %T %v\n", p23, p23b, p23c, x)

	p24 := append(oks{}, func() (int, bool) { v, ok := m["a"]; return v, ok }, func() (int, bool) { return x, a < b })
	v24, ok24 := p24[0]()
	v24b, ok24b := p24[1]()
	fmt.Printf("24 %T %v %v %v %v\n", p24, v24, ok24, v24b, ok24b)
}
