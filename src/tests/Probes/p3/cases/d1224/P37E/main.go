// A defer or go statement inside a function literal: the receiver reads a captured variable, and an argument is a call
// over a call whose results spread, which reads it too.
package main

import (
	"fmt"
	"strings"
)

var out []string

var done = make(chan bool)

func note(parts ...any) { out = append(out, fmt.Sprint(parts...)) }

func flush(tag string) {
	fmt.Println(tag, strings.Join(out, " | "))
	out = nil
}

type meter struct{ size int }

func (m meter) one(a int)       { note("meter", m.size, " one ", a) }
func (m meter) two(a, b int)    { note("meter", m.size, " two ", a, ",", b) }
func (m meter) str(s string)    { note("meter", m.size, " str ", s) }
func (m *meter) growBy(a int)   { m.size += a; note("grown ", m.size) }
func (m meter) goOne(a int)     { m.one(a); done <- true }
func (m *meter) goGrow(a int)   { m.growBy(a); done <- true }

func mk(n int) meter {
	note("mk(", n, ")")
	return meter{n}
}

func sizes(n int) (int, int) {
	note("sizes(", n, ")")
	return n, n * 10
}

func named(n int) (int, string, bool) {
	note("named(", n, ")")
	return n, fmt.Sprint("n", n), n > 1
}

func join(n int, s string, ok bool) string { return fmt.Sprint(n, s, ok) }

func total(parts ...int) int {
	t := 0
	for _, p := range parts {
		t += p
	}
	return t
}

func free(a int) { note("free ", a) }

func goFree(a int) { free(a); done <- true }

// 1: a slice parameter, read by the receiver and by the inner call; the variable changes after the statement.
func one(s []int) {
	func() {
		defer meter{len(s)}.one(total(sizes(len(s))))
		s = append(s, 9, 9)
		note("body ", len(s))
	}()
}

// 2: an int and a string, two copies; three results of three types.
func two(n int, tag string) {
	func() {
		defer meter{n + len(tag)}.str(join(named(n + len(tag))))
		n, tag = 100, "longer"
		note("body ", n, tag)
	}()
}

// 3: a pointer receiver held by a captured variable; the variable is pointed elsewhere after the statement.
func three(k int) {
	m := &meter{1}
	other := &meter{50}
	func() {
		defer m.growBy(total(sizes(k)))
		m, k = other, 7
		note("body ", m.size, k)
	}()
	note("after ", m.size, other.size)
}

// 4: in a loop, each statement with its own copies.
func four(s []int) {
	func() {
		for i := range s {
			defer meter{s[i]}.one(total(sizes(s[i] + i)))
		}
		s[0], s[1] = 70, 80
	}()
}

// 5: a literal inside a literal; the copy read by the inner call alone, by the receiver alone, by a plain function.
func five(s []int) {
	func() {
		func() {
			defer free(total(sizes(len(s))))
			defer meter{2}.one(total(sizes(len(s) + 1)))
			defer meter{len(s)}.one(total(sizes(5)))
			s = nil
		}()
		note("outer ", len(s))
	}()
}

// 6: the go statement.
func six(s []int, n int) {
	func() {
		go meter{len(s)}.goOne(total(sizes(len(s) + n)))
		s, n = nil, 0
		<-done
	}()
	m := &meter{n}
	func() {
		go m.goGrow(total(sizes(n)))
		m, n = &meter{99}, 98
		<-done
	}()
	func() {
		go goFree(total(sizes(len(s) + n)))
		n = 3
		<-done
	}()
	note("after ", m.size, n)
}

// 7: the receiver is a call too, and two arguments each hold a call over a spread call: Go's order of the calls.
func seven(s []int, n int) {
	func() {
		defer mk(len(s)).one(total(sizes(len(s))))
		defer mk(n).two(total(sizes(len(s))), total(sizes(n)))
		s, n = nil, -1
		note("body")
	}()
}

// 8: a call in the statement changes the variable that a later call of the statement reads.
func eight(s []int) {
	func() {
		bump := func() (int, int) {
			s = append(s, 0)
			note("bump ", len(s))
			return len(s), 1
		}
		defer meter{0}.two(total(bump()), total(sizes(len(s))))
		note("body ", len(s))
	}()
	func() {
		bump := func() int {
			s = append(s, 0)
			note("bump ", len(s))
			return len(s)
		}
		defer mk(bump()).one(total(sizes(len(s))))
		note("body ", len(s))
	}()
	func() {
		grow := func(p *[]int) (int, int) {
			*p = append(*p, 0)
			return len(*p), 0
		}
		go meter{1}.goOne(total(grow(&s)) + total(sizes(len(s))))
		<-done
		note("body ", len(s))
	}()
}

// 9: controls. No literal around the statement; a literal whose statement reads no captured variable; two variables
// whose names share a start.
func nine(s []int) {
	defer meter{len(s)}.one(total(sizes(len(s))))
	func() {
		defer meter{1}.one(total(sizes(2)))
	}()
	ss := append(s, 1)
	func() {
		defer meter{len(ss)}.one(total(sizes(len(s))))
		defer meter{len(s)}.one(total(sizes(len(ss))))
		s, ss = ss, s
	}()
	s = nil
}

func main() {
	one([]int{4, 5, 6})
	flush("1")
	two(2, "ab")
	flush("2")
	three(3)
	flush("3")
	four([]int{1, 2, 3})
	flush("4")
	five([]int{1, 2})
	flush("5")
	six([]int{1, 2}, 4)
	flush("6")
	seven([]int{1, 2, 3}, 5)
	flush("7")
	eight([]int{1})
	flush("8")
	nine([]int{6, 7})
	flush("9")
}
