// Review probe 2: harder shapes of a named result that something reads after the function has returned.
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var held []func() string

func hold(f func() string) { held = append(held, f) }

func show(name string, got ...any) {
	line := name + ": " + fmt.Sprint(got...) + " |"
	for _, f := range held {
		line += " " + f()
	}
	held = nil
	fmt.Println(line)
}

type pt struct{ x, y int }

func (p pt) String() string { return fmt.Sprint("pt(", p.x, ",", p.y, ")") }

type lvl int

func (l lvl) String() string { return fmt.Sprint("lvl", int(l)) }

const hi lvl = 3

type box[T any] struct{ v T }

func (b *box[T]) take() (r T) {
	hold(func() string { return fmt.Sprint(r) })
	return b.v
}

func two() (int, error) { return 4, errors.New("four") }
func seq(yield func(int) bool) {
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

var keptI, keptJ *int

func keep(p *int) int  { keptI = p; return 41 }
func reg(p *int) error { keptI = p; return errors.New("r") }
func rd(p *int) int    { return *p + 100 }

var count int

func cnt() int { count++; return count }

func b01() string {
	g := func() (n int) { return keep(&n) + 1 }
	v := g()
	return fmt.Sprint(v, *keptI)
}

func b02f() (n int) { return keep(&n) + 2 }

func b03() string {
	g := func() (n int, err error) { return 1, reg(&n) }
	n, err := g()
	return fmt.Sprint(n, err, *keptI)
}

type w struct {
	a [2]int
	s string
}

func b04f() (r w) {
	hold(func() string { return fmt.Sprint(r) })
	q := w{[2]int{1, 2}, "q"}
	return q
}

func b05f() (r [2]int) {
	hold(func() string { return fmt.Sprint(r) })
	q := [2]int{1, 2}
	return q
}

func b06a() (f func(string) string) {
	hold(func() string { return fmt.Sprint(f != nil) })
	return strings.ToUpper
}

func b06b() (f func(string) string, err error) {
	hold(func() string { return fmt.Sprint(f != nil, err) })
	return strings.ToUpper, nil
}

func b06c() (err error, f func(string) string) {
	hold(func() string { return fmt.Sprint(f != nil, err) })
	return nil, strings.ToUpper
}

func b07a() (v any) {
	hold(func() string { return fmt.Sprintf("%T %v", v, v) })
	return 5
}

func b07b() (v any, e error) {
	hold(func() string { return fmt.Sprintf("%T %v %v", v, v, e) })
	return 2.5, errors.New("x")
}

func b07c() (s fmt.Stringer) {
	hold(func() string { return fmt.Sprint(s) })
	return &pt{1, 2}
}

func b07d() (s fmt.Stringer, n int) {
	hold(func() string { return fmt.Sprint(s, n) })
	return pt{3, 4}, len("abc")
}

func b07e() (v any, u any) {
	hold(func() string { return fmt.Sprint(v, u) })
	return "s", nil
}

func b08() (out int, ref string, lock bool, params []int, event lvl) {
	hold(func() string { return fmt.Sprint(out, ref, lock, params, event) })
	return 1, "r", true, []int{1}, hi
}

func b10() (n int, _ error) {
	hold(func() string { return fmt.Sprint(n) })
	return two()
}

func b11() (g [2][2]int) {
	hold(func() string { return fmt.Sprint(g) })
	return [2][2]int{{1, 2}, {3, 4}}
}

func b11b() (a [2]pt, b [2]string) {
	hold(func() string { return fmt.Sprint(a, b) })
	return [2]pt{{1, 2}, {3, 4}}, [2]string{"a", "b"}
}

func b12() (n int) {
	read := func() string { return fmt.Sprint(n) }
	hold(func() string { return fmt.Sprint(n) })
	g := func() int { return 3 }
	x := g()
	mid := read()
	hold(func() string { return mid })
	return x + 1
}

type vec [3]int

func (v vec) sum() int { return v[0] + v[1] + v[2] }

var keptV *vec

func b13a() (r vec) {
	hold(func() string { return fmt.Sprint(r, r.sum()) })
	l := vec{1, 2, 3}
	return l
}

func b13b() (r vec) {
	keptV = &r
	return vec{4, 5, 6}
}

type holder struct {
	arr [2]int
	v   vec
}

func (h holder) get() (r [2]int, v vec) {
	hold(func() string { return fmt.Sprint(r, v) })
	return h.arr, h.v
}

func b14() (arr [3]int, s []int) {
	hold(func() string { return fmt.Sprint(arr, s) })
	return [3]int{1, 2, 3}, arr[:]
}

func b15[T any](v T) (n int, t T, a [2]int, st struct{ k int }, m map[string]int, f func(int) (string, error), d time.Duration, x any) {
	hold(func() string { return fmt.Sprint(n) })
	return cnt(), v, [2]int{7, 8}, struct{ k int }{3}, nil, nil, time.Second, 1.5
}

type counter struct{ n int }

func (c *counter) get() int { return c.n }

var keptF func() int

func b16() (c counter) {
	keptF = c.get
	return counter{5}
}

func b17() (p pt, a [2]int) {
	keptI = &p.y
	keptJ = &a[1]
	return pt{1, 2}, [2]int{3, 4}
}

func b18() string {
	b := &box[int]{5}
	c := &box[pt]{pt{1, 2}}
	d := &box[string]{"s"}
	return fmt.Sprint(b.take(), c.take(), d.take())
}

func b19() (f func() int) {
	return func() int {
		if f == nil {
			return -1
		}
		return 1
	}
}

func b20(v any, ch chan int) (n int, s string) {
	hold(func() string { return fmt.Sprint(n, s) })
	switch x := v.(type) {
	case int:
		return x, "int"
	case string:
		select {
		case y := <-ch:
			return y, x
		default:
			return -1, x + "!"
		}
	}
	return 0, "none"
}

func b21(done chan struct{}, res chan int) (n int) {
	wk := func() { <-done; res <- n }
	go wk()
	return 21
}

func b22() (n int) {
	rdn := func() int { return n }
	hold(func() string { return fmt.Sprint(rdn()) })
	return 22
}

func b22b() (n int) {
	rdn := func() int { return n }
	_ = rdn()
	return 23
}

func b23() (s string) {
	hold(func() string { return s })
	s = "a"
	return s + "b"
}

func b24() (m, n int) {
	hold(func() string { return fmt.Sprint(m, n) })
	n = 1
	return n + 1, n + 2
}

func b24b() (n, m int) {
	hold(func() string { return fmt.Sprint(n, m) })
	n = 1
	return n + 1, 5
}

func b24c() (n, m int) {
	hold(func() string { return fmt.Sprint(n, m) })
	return 5, rd(&n)
}

func b25(s []int) (n, m int) {
	hold(func() string { return fmt.Sprint(n, m) })
	return 5, s[3]
}

func b25call() (r string) {
	defer func() {
		recover()
		r = "recovered"
	}()
	b25(nil)
	return "no"
}

func b26() (p *[2]int, q *pt) {
	hold(func() string { return fmt.Sprint(*p, *q) })
	a := [2]int{1, 2}
	return &a, &pt{5, 6}
}

var b27 = func() (n int, err error) {
	hold(func() string { return fmt.Sprint(n, err) })
	return two()
}

func b29(e error) (v any, s fmt.Stringer) {
	hold(func() string { return fmt.Sprint(v, s) })
	return e, lvl(3)
}

func b30() (l lvl, ok bool) {
	hold(func() string { return fmt.Sprint(l, ok) })
	return hi, true
}

func b32() (n int) {
	hold(func() string { return fmt.Sprint(n) })
	for i := range 5 {
		if i == 2 {
			return i * 10
		}
	}
	return -1
}

func b34(stop int) (n int, err error) {
	hold(func() string { return fmt.Sprint(n, err) })
	for i := range seq {
		if i == stop {
			return two()
		}
		if i == 2 {
			return i + 40, errors.New("x")
		}
	}
	return -1, nil
}

type celsius float64

func b36() (c celsius, f float32) {
	hold(func() string { return fmt.Sprint(c, f) })
	x := 2
	return celsius(x) * 1.5, float32(x) / 4
}

func b37(a, b uint8) (r uint8, u int16) {
	hold(func() string { return fmt.Sprint(r, u) })
	return a + b, int16(a) - 300
}

func main() {
	show("01", b01())
	show("02", b02f(), *keptI)
	show("03", b03())
	x4 := b04f()
	x4.a[0] = 99
	show("04", x4)
	x5 := b05f()
	x5[0] = 99
	show("05", x5)
	show("06", b06a()("a"))
	f6, e6 := b06b()
	show("06b", f6("b"), e6)
	e6, f6 = b06c()
	show("06c", f6("c"), e6)
	show("07a", b07a())
	show("07b", fmt.Sprint(b07b()))
	show("07c", b07c())
	show("07d", fmt.Sprint(b07d()))
	show("07e", fmt.Sprint(b07e()))
	show("08", fmt.Sprint(b08()))
	show("10", fmt.Sprint(b10()))
	show("11", b11())
	show("11b", fmt.Sprint(b11b()))
	show("12", b12())
	show("13a", b13a())
	show("13b", b13b(), *keptV)
	h := holder{[2]int{1, 2}, vec{3, 4, 5}}
	show("13c", fmt.Sprint(h.get()))
	a14, s14 := b14()
	show("14", a14, s14)
	n15, t15, a15, st15, m15, f15, d15, x15 := b15("t")
	show("15", n15, t15, a15, st15, m15 == nil, f15 == nil, d15, x15)
	c16 := b16()
	show("16", c16, keptF())
	p17, a17 := b17()
	show("17", p17, a17, *keptI, *keptJ)
	show("18", b18())
	show("19", b19()())
	ch := make(chan int, 1)
	show("20a", fmt.Sprint(b20(7, ch)))
	show("20b", fmt.Sprint(b20("s", ch)))
	ch <- 9
	show("20c", fmt.Sprint(b20("t", ch)))
	show("20d", fmt.Sprint(b20(1.5, ch)))
	done, res := make(chan struct{}), make(chan int)
	v21 := b21(done, res)
	close(done)
	show("21", v21, <-res)
	show("22", b22())
	show("22b", b22b())
	show("23", b23())
	show("24", fmt.Sprint(b24()))
	show("24b", fmt.Sprint(b24b()))
	show("24c", fmt.Sprint(b24c()))
	show("25", b25call())
	p26, q26 := b26()
	show("26", *p26, *q26)
	show("27", fmt.Sprint(b27()))
	show("29", fmt.Sprint(b29(errors.New("e"))))
	show("30", fmt.Sprint(b30()))
	show("32", b32())
	show("34a", fmt.Sprint(b34(1)))
	show("34b", fmt.Sprint(b34(9)))
	show("36", fmt.Sprint(b36()))
	show("37", fmt.Sprint(b37(200, 100)))
}
