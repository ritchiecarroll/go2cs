// A defer or go statement inside a function literal whose receiver and whose spread call both read captured variables.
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

func (m meter) add(a, b int)          { note("meter", m.size, " adds ", a, ",", b) }
func (m *meter) grow(a, b int)        { m.size += a + b; note("grown ", m.size) }
func (m meter) all(parts ...int)      { note("meter", m.size, " all ", parts) }
func (m meter) goAdd(a, b int)        { m.add(a, b); done <- true }
func (m meter) three(a int, s string, ok bool) { note("three ", m.size, a, s, ok) }

func sizes(n int) (int, int) {
	note("sizes(", n, ")")
	return n, n * 10
}

func named(n int) (int, string, bool) {
	note("named(", n, ")")
	return n, fmt.Sprint("n", n), n > 1
}

func total(parts ...int) int {
	t := 0
	for _, p := range parts {
		t += p
	}
	return t
}

func free(a, b int) { note("free ", a, ",", b) }

// 1: a slice parameter, read by the receiver and by the spread call; the variable changes after the statement.
func one(s []int) {
	func() {
		defer meter{len(s)}.add(sizes(len(s)))
		s = append(s, 9, 9)
		note("body ", len(s))
	}()
}

// 2: an int and a string, two copies; the method takes three results.
func two(n int, tag string) {
	func() {
		defer meter{n + len(tag)}.three(named(n + len(tag)))
		n, tag = 100, "longer"
		note("body ", n, tag)
	}()
}

// 3: a pointer receiver held by a captured variable; the variable is pointed elsewhere after the statement.
func three(k int) {
	m := &meter{1}
	other := &meter{50}
	func() {
		defer m.grow(sizes(k))
		m, k = other, 7
		note("body ", m.size, k)
	}()
	note("after ", m.size, other.size)
}

// 4: in a loop, each statement with its own copies; a variadic method.
func four(s []int) {
	func() {
		for i := range s {
			defer meter{s[i]}.all(sizes(s[i] + i))
		}
		s[0], s[1] = 70, 80
	}()
}

// 5: a literal inside a literal, and the copy read by the spread call alone.
func five(s []int) {
	func() {
		func() {
			defer free(sizes(len(s)))
			defer meter{2}.add(sizes(cap(s) - cap(s) + len(s)))
			s = nil
		}()
		note("outer ", len(s))
	}()
}

// 6: the go statement, the same three shapes.
func six(s []int, n int) {
	func() {
		go meter{len(s)}.goAdd(sizes(len(s) + n))
		s, n = nil, 0
		<-done
	}()
	m := meter{n}
	func() {
		go m.goAdd(sizes(n))
		m, n = meter{99}, 98
		<-done
	}()
}

// 7: controls. No literal around the statement; a literal whose statement reads no captured variable; a receiver that
// reads one beside a call that reads none; a call that is not spread.
func seven(s []int) {
	defer meter{len(s)}.add(sizes(len(s)))
	func() {
		defer meter{1}.add(sizes(2))
		defer meter{len(s)}.add(sizes(3))
		defer meter{len(s)}.add(len(s), total(s...))
		s = nil
	}()
}

func main() {
	one([]int{4, 5, 6})
	flush("1")
	two(2, "ab")
	flush("2")
	three(3)
	flush("3")
	four([]int{1, 2})
	flush("4")
	five([]int{1, 2, 3})
	flush("5")
	six([]int{7, 8}, 1)
	flush("6")
	seven([]int{1})
	flush("7")
}
