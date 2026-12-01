package main

import "fmt"

type T struct{ n int }

func (t *T) Inc()    { t.n++ }
func (t T) Get() int { return t.n }

func ok(f func() int, lim int) bool { return f() < lim }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	var fs []func() int

	// 1: an inner clause reads the outer boxed variable.
	func() {
		for t := (T{0}); t.n < 30; t.n++ {
			for j := t.n; j < t.n+1; j++ {
				fs = append(fs, func() int { return t.n*100 + j })
			}
			t.n += 10
		}
	}()
	run("1 inner clause", fs)

	// 2: an int with a literal in the condition.
	fs = nil
	func() {
		for i := 0; ok(func() int { return i }, 30); i++ {
			fs = append(fs, func() int { return i })
			i += 10
		}
	}()
	run("2 cond literal int", fs)

	// 3: a labeled continue out of an inner loop.
	fs = nil
	func() {
	outer:
		for t := (T{0}); t.n < 40; t.n++ {
			fs = append(fs, func() int { return t.n })
			for j := 0; j < 2; j++ {
				if t.n%2 == 0 {
					t.n += 10
					continue outer
				}
			}
			t.n += 20
		}
	}()
	run("3 labeled continue", fs)

	// 4: method calls in the clauses.
	fs = nil
	func() {
		for t := (T{0}); t.Get() < 30; t.Inc() {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	run("4 method clauses", fs)

	// 5: a literal in a loop of the function, its own loop inside.
	fs = nil
	for k := 0; k < 2; k++ {
		func() {
			for _, t := range []T{{1}, {2}} {
				fs = append(fs, func() int { return t.n + k*100 })
				t.n += 10
			}
		}()
		k += 0
	}
	run("5 literal in a loop", fs)

	// 6: a literal's local, written before the capture inside a loop of the literal.
	fs = nil
	func() {
		for k := 0; k < 2; k++ {
			x := T{k}
			x.n += 5
			fs = append(fs, func() int { return x.n })
		}
	}()
	run("6 local in a loop", fs)

	// 7: break with a boxed clause variable; the value after the loop is not read.
	fs = nil
	func() {
		for t := (T{0}); ; t.n++ {
			fs = append(fs, func() int { return t.n })
			t.n += 10
			if t.n > 20 {
				break
			}
		}
	}()
	run("7 break", fs)
}
