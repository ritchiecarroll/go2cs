// Review probe: a named result that something reads after the function has returned.
package main

import (
	"errors"
	"fmt"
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

type level int

type box[T any] struct{ v T }

func (b *box[T]) take() (r T) {
	hold(func() string { return fmt.Sprint(r) })
	return b.v
}

func two() (int, error)      { return 4, errors.New("four") }
func mkPair() (*pt, error)   { return &pt{8, 9}, nil }
func arrs() ([2]int, [2]int) { return [2]int{1, 2}, [2]int{3, 4} }
func seq(yield func(int) bool) {
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

func a01() (n int) {
	hold(func() string { return fmt.Sprint(n) })
	return 7
}

func a02(x int) (n int, err error) {
	hold(func() string { return fmt.Sprint(n, err) })
	if x > 0 {
		n := x * 2
		err := errors.New("inner")
		return n, err
	}
	return -1, nil
}

func a03() (a, b int) {
	a, b = 1, 2
	hold(func() string { return fmt.Sprint(a, b) })
	return b, a
}

func a04() (n int, err error) {
	hold(func() string { return fmt.Sprint(n, err) })
	return two()
}

func a05() (n int, err error) {
	hold(func() string { return fmt.Sprint(n) })
	return two()
}

func a06() (arr [3]int) {
	hold(func() string { return fmt.Sprint(arr) })
	local := [3]int{1, 2, 3}
	return local
}

func a07() (p pt) {
	hold(func() string { return fmt.Sprint(p) })
	q := pt{1, 2}
	return q
}

func a08() (s fmt.Stringer, err error) {
	hold(func() string { return fmt.Sprint(s, err) })
	return pt{3, 4}, fmt.Errorf("e%d", 8)
}

func a09[T any](v T) (r T) {
	hold(func() string { return fmt.Sprint(r) })
	return v
}

func a10() string {
	f := func() (n int, s string) {
		hold(func() string { return fmt.Sprint(n, s) })
		return 5, "five"
	}
	n, s := f()
	return fmt.Sprint(n, s)
}

func a11() (n int) {
	hold(func() string { return fmt.Sprint("outer ", n) })
	g := func() (n int) {
		hold(func() string { return fmt.Sprint("inner ", n) })
		return 3
	}
	return g() + 10
}

func a12() (n int) {
	hold(func() string { return fmt.Sprint(n) })
	for i := range seq {
		if i == 1 {
			return i + 40
		}
	}
	return -1
}

var kept *int
var keptS []int
var keptP *pt

func a13() (n int) {
	kept = &n
	return 13
}

func a14() (arr [3]int) {
	keptS = arr[:]
	return [3]int{4, 5, 6}
}

func a15() (p pt) {
	keptP = &p
	return pt{15, 16}
}

var wait = make(chan bool)
var done = make(chan string)

func a16() (n int) {
	go func() {
		<-wait
		done <- fmt.Sprint(n)
	}()
	return 16
}

func a17() (c fmt.Stringer, cleanup func(), ok bool) {
	hold(func() string { return fmt.Sprint(c == nil) })
	c = pt{1, 1}
	return nil, func() {}, false
}

func a18() (n, m int) {
	n = 1
	hold(func() string { return fmt.Sprint(n, m) })
	return 10, n + 1
}

func a19(x int) (n int, err error) {
	hold(func() string { return fmt.Sprint(n) })
	switch x {
	case 1:
		return two()
	case 2:
		return two()
	}
	return 0, nil
}

func a20() (s fmt.Stringer, err error) {
	hold(func() string { return fmt.Sprint(s, err) })
	return mkPair()
}

func a21() (n int, _ error) {
	hold(func() string { return fmt.Sprint(n) })
	return 21, nil
}

func a22(d int) (n int) {
	hold(func() string { return fmt.Sprint(d, "=", n) })
	if d == 0 {
		return 100
	}
	return a22(d-1) + 1
}

func a23() (n int) {
	defer func() {}()
	hold(func() string { return fmt.Sprint(n) })
	return 23
}

func a24() (n int) {
	help := func() int { return n + 1 }
	n = help()
	return n + 24
}

func a25() (m map[string]int, s []int, f func() int, c chan int) {
	hold(func() string { return fmt.Sprint(len(m), s, f == nil, c == nil) })
	return map[string]int{"a": 1}, []int{1, 2}, func() int { return 1 }, make(chan int)
}

func a26() (l level, f float64, b byte, r rune, u uint8, t string) {
	hold(func() string { return fmt.Sprint(l, f, b, r, u, t) })
	return 3, 1, 'x', 'y', 1 << 3, "s" + "t"
}

func a27(ok bool) (p *pt, err error) {
	hold(func() string { return fmt.Sprint(p == nil, err) })
	if !ok {
		return nil, errors.New("no")
	}
	return &pt{1, 2}, nil
}

func a28() (a, b [2]int) {
	hold(func() string { return fmt.Sprint(a, b) })
	return arrs()
}

func a29() (a, b [2]int) {
	a, b = [2]int{1, 2}, [2]int{3, 4}
	hold(func() string { return fmt.Sprint(a, b) })
	return b, a
}

func a30() (n int, err error) {
	hold(func() string { return fmt.Sprint(n, err) })
	if n, err := two(); err != nil {
		return n + 1, err
	}
	return 0, nil
}

type owner struct{ cleanups []func() string }

func (o *owner) open(name string) (res *pt, err error) {
	o.cleanups = append(o.cleanups, func() string { return fmt.Sprint(name, " ", res, " ", err) })
	if name == "" {
		return nil, errors.New("empty")
	}
	return &pt{len(name), 0}, nil
}

func a31[K comparable, V any](m map[K]V, k K) (v V, ok bool) {
	hold(func() string { return fmt.Sprint(v, ok) })
	v, ok = m[k]
	return v, ok
}

func a32[T any](vs ...T) (first T, rest []T) {
	hold(func() string { return fmt.Sprint(first, rest) })
	if len(vs) == 0 {
		var zero T
		return zero, nil
	}
	return vs[0], vs[1:]
}

func main() {
	show("01", a01())
	show("02", fmt.Sprint(a02(3)), fmt.Sprint(a02(0)))
	show("03", fmt.Sprint(a03()))
	show("04", fmt.Sprint(a04()))
	show("05", fmt.Sprint(a05()))
	r6 := a06()
	r6[0] = 9
	show("06", r6)
	r7 := a07()
	r7.x = 9
	show("07", r7)
	show("08", fmt.Sprint(a08()))
	show("09", a09(1), a09("s"), a09([2]int{1, 2}), a09(pt{5, 6}), a09[fmt.Stringer](pt{7, 8}), a09(&pt{1, 2}).x)
	show("10", a10())
	show("11", a11())
	show("12", a12())
	r13 := a13()
	show("13", r13, *kept)
	r14 := a14()
	r14[0] = 0
	show("14", r14, keptS)
	r15 := a15()
	r15.x = 0
	show("15", r15, *keptP)
	r16 := a16()
	wait <- true
	show("16", r16, <-done)
	c17, _, ok17 := a17()
	show("17", c17 == nil, ok17)
	show("18", fmt.Sprint(a18()))
	show("19", fmt.Sprint(a19(1)), fmt.Sprint(a19(2)), fmt.Sprint(a19(3)))
	show("20", fmt.Sprint(a20()))
	show("21", fmt.Sprint(a21()))
	show("22", a22(2))
	show("23", a23())
	show("24", a24())
	m25, s25, f25, c25 := a25()
	show("25", len(m25), s25, f25(), cap(c25))
	show("26", fmt.Sprint(a26()))
	show("27", fmt.Sprint(a27(true)), fmt.Sprint(a27(false)))
	show("28", fmt.Sprint(a28()))
	show("29", fmt.Sprint(a29()))
	show("30", fmt.Sprint(a30()))
	o := &owner{}
	o.open("abc")
	o.open("")
	for _, f := range o.cleanups {
		hold(f)
	}
	show("31")
	show("32", fmt.Sprint(a31(map[string]int{"k": 2}, "k")), fmt.Sprint(a31(map[int]pt{}, 1)))
	show("33", fmt.Sprint(a32(1, 2, 3)), fmt.Sprint(a32[string]()))
	b := &box[[2]int]{[2]int{6, 7}}
	bs := &box[string]{"str"}
	show("34", b.take(), bs.take())
}
