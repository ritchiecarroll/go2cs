// Review probe 3: temporaries, nested literals, defer beside a literal, results that the return itself hands out.
package main

import (
	"errors"
	"fmt"
	"iter"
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

func two() (int, error)    { return 4, errors.New("four") }
func mkPair() (*pt, error) { return &pt{8, 9}, nil }

func c01() (s fmt.Stringer, err error) {
	hold(func() string { return fmt.Sprint(s) })
	return mkPair()
}

func c02() (n int, err error) {
	hold(func() string { return fmt.Sprint(n) })
	g := func() (m int, e error) {
		hold(func() string { return fmt.Sprint(m) })
		return two()
	}
	m, _ := g()
	if m > 100 {
		return two()
	}
	k, e := two()
	return k + m, e
}

func c03() (n int) {
	hold(func() string { return fmt.Sprint(n) })
	g := func() (out string) {
		defer func() { out += "!" }()
		return "g"
	}
	return len(g()) + 30
}

func c04() (out string) {
	defer func() { out += "!" }()
	g := func() (n int) {
		hold(func() string { return fmt.Sprint(n) })
		return 7
	}
	return fmt.Sprint(g())
}

func c05() (n int, p *int) {
	return 5, &n
}

func c06() (n int, get func() int) {
	return 6, func() int { return n }
}

func c06b() (get func() int, n int) {
	return func() int { return n }, 66
}

func wrap(f func() int) int { return f() + 70 }

func c07() (n int) {
	return wrap(func() int { return n })
}

var cb func() int

func c08() (n int) {
	cb = func() int { return n }
	return 8
}

func c09() (n int) {
	hold(func() string { n = 90; return "set" })
	return 9
}

func c10() (n int) {
	func() {
		hold(func() string { return fmt.Sprint(n) })
	}()
	return 10
}

func c11() (seq iter.Seq[int], n int) {
	hold(func() string { return fmt.Sprint(seq != nil, n) })
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}, 3
}

func c12() (x int, a [2]int) {
	hold(func() string { return fmt.Sprint(x, a) })
	a = [2]int{4, 5}
	return a[0], [2]int{6, 7}
}

func c13(e error) (err error) {
	hold(func() string { return fmt.Sprint(err) })
	if e != nil {
		return fmt.Errorf("wrap: %w", e)
	}
	return nil
}

type myErr struct{ m string }

func (e *myErr) Error() string { return e.m }

func c14(bad bool) (err error) {
	hold(func() string { return fmt.Sprint(err == nil) })
	var p *myErr
	if bad {
		p = &myErr{"bad"}
	}
	return p
}

func c15() (b []byte, s string, r rune) {
	hold(func() string { return fmt.Sprint(b, s, r) })
	src := []byte("hi")
	return src[:1], string(src), rune(src[1])
}

type stack[T any] struct{ items []T }

func (s *stack[T]) pop() (v T, ok bool) {
	hold(func() string { return fmt.Sprint(v, ok) })
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func c17() (n int) {
	hold(func() string { return fmt.Sprint(n) })
	for i := 0; ; i++ {
		switch {
		case i == 3:
			return i * 5
		case i > 10:
			return -1
		}
	}
}

func c18() (m map[string]int, k string) {
	hold(func() string { return fmt.Sprint(len(m), k) })
	return map[string]int{"a": 1}, "a"
}

func main() {
	show("01", fmt.Sprint(c01()))
	show("02", fmt.Sprint(c02()))
	show("03", c03())
	show("04", c04())
	n5, p5 := c05()
	show("05", n5, *p5)
	n6, g6 := c06()
	show("06", n6, g6())
	g6, n6 = c06b()
	show("06b", n6, g6())
	show("07", c07())
	show("08", c08(), cb())
	show("09", c09())
	show("10", c10())
	seq, n11 := c11()
	sum := 0
	for i := range seq {
		sum += i + 1
	}
	show("11", n11, sum)
	show("12", fmt.Sprint(c12()))
	show("13", c13(errors.New("e")), c13(nil))
	show("14", c14(true), c14(false) == nil)
	show("15", fmt.Sprint(c15()))
	st := &stack[string]{[]string{"a", "b"}}
	show("16", fmt.Sprint(st.pop()), fmt.Sprint(st.pop()), fmt.Sprint(st.pop()))
	show("17", c17())
	show("18", fmt.Sprint(c18()))
}
