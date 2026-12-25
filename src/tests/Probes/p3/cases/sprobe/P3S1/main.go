// Review probe: loop variables that a func literal of the condition or the post captures.
package main

import "fmt"

type T struct{ n int }

func ok(f func() int, lim int) bool { return f() < lim }
func do(f func())                   { f() }
func pair() (T, int)                { return T{0}, 3 }
func both(a, b int) bool            { return a < b }
func two() (int, int)               { return 1, 2 }

var fs []func() int

func keep(f func() int, lim int) bool { fs = append(fs, f); return f() < lim }
func keepv(f func() int)              { fs = append(fs, f) }

func calls(name string) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
	fs = nil
}

func main() {
	for i := 0; keep(func() int { return i }, 2); i++ {
	}
	calls("01 int, the condition's literal is kept")

	for i := 0; ok(func() int { return i }, 3); i++ {
		keepv(func() int { return i * 10 })
	}
	calls("02 int, a literal of the body is kept")

	for i := 0; i < 3; keepv(func() int { return i }) {
		i++
	}
	calls("03 int, the post's literal is kept")

	for i := 0; keep(func() int { return i }, 3); i++ {
		if i == 1 {
			i += 5
		}
	}
	calls("04 int, the body writes after the condition kept it")

	for i := 0; keep(func() int { return i }, 3); i++ {
		p := &i
		*p += 0
	}
	calls("05 int whose address is taken")

	for i, j := 0, 10; keep(func() int { return i + j }, 13); i, j = i+2, j-1 {
		q := &j
		_ = q
	}
	calls("06 two variables, one boxed")

	for t := (T{0}); both(two()) && ok(func() int { return t.n }, 3); t.n++ {
		keepv(func() int { return t.n })
	}
	calls("07 a spread beside the literal")

	for t := (T{0}); ok(func() int { return t.n }, 3); {
		keepv(func() int { return t.n })
		t.n++
	}
	calls("08 no post")

	for t := (T{0}); ; do(func() { t.n++ }) {
		if t.n > 2 {
			break
		}
		keepv(func() int { return t.n })
	}
	calls("09 no condition")

	for t, lim := pair(); ok(func() int { return func() int { return t.n }() }, lim); t.n++ {
		keepv(func() int { return t.n + lim })
	}
	calls("10 a spread init, a literal in a literal")

	for t := (T{0}); ok(func() int { return t.n }, 3); t.n++ {
		t := t
		t.n += 100
		keepv(func() int { return t.n })
	}
	calls("11 the body shadows the variable")

outer:
	for t := (T{0}); keep(func() int { return t.n }, 4); t.n++ {
		for u := (T{0}); ok(func() int { return u.n }, 3); u.n++ {
			switch {
			case u.n == 1 && t.n == 1:
				continue outer
			case u.n == 2 && t.n == 3:
				break outer
			}
			keepv(func() int { return t.n*10 + u.n })
		}
	}
	calls("12 continue and break to a label")

	done := make(chan int, 8)
	for t := (T{0}); ok(func() int { return t.n }, 3); t.n++ {
		go func() { done <- t.n }()
		fmt.Print(<-done, " ")
	}
	fmt.Println("13 a goroutine in the body")

	total := 0
	for t := (T{0}); ok(func() int { return t.n }, 3); do(func() { t.n++ }) {
		defer func() { total += t.n }()
		if t.n == 1 {
			continue
		}
		total++
	}
	fmt.Println("14 defer and continue", total)

	n := 0
	for i := 0; ok(func() int { n++; return i }, 3); i++ {
		for j := 0; ok(func() int { n++; return i + j }, 3); j++ {
			keepv(func() int { return i*10 + j })
		}
	}
	calls("15 nested ints")
	fmt.Println("15 condition calls", n)

	var i int
	for i = 0; keep(func() int { return i }, 2); i++ {
	}
	calls("16 a variable declared before the loop")

	for a := [2]int{0, 1}; keep(func() int { return a[0] }, 2); a[0]++ {
	}
	calls("17 an array, the condition's literal is kept")

	for s := "a"; keep(func() int { return len(s) }, 3); s += "b" {
		keepv(func() int { return len(s) * 10 })
	}
	calls("18 a string")
}
