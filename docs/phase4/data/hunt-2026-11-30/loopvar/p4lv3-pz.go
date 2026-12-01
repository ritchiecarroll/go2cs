package main

import "fmt"

type T struct{ n int }

func (t *T) Inc()    { t.n++ }
func (t T) Get() int { return t.n }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func ok(f func() int, lim int) bool { return f() < lim }

type S struct{ fs []func() int }

func (s *S) fill() {
	func() {
		for _, t := range []T{{1}, {2}} {
			s.fs = append(s.fs, func() int { return t.n })
			t.n += 10
		}
	}()
}

func gen[E any](xs []E, bump func(*E)) []func() E {
	var fs []func() E
	func() {
		for _, x := range xs {
			fs = append(fs, func() E { return x })
			bump(&x)
		}
	}()
	return fs
}

func main() {
	var fs []func() int

	// A: a literal in the condition reads the variable.
	func() {
		for t := (T{0}); ok(func() int { return t.n }, 30); t.n++ {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	run("A cond literal", fs)

	// B: two levels.
	fs = nil
	func() {
		func() {
			for _, t := range []T{{1}, {2}} {
				fs = append(fs, func() int { return t.n })
				t.n += 10
			}
		}()
	}()
	run("B two levels", fs)

	// C: a literal's parameter, written before and after the capture.
	fs = nil
	func(x, y T) {
		x.n++
		fs = append(fs, func() int { return x.n })
		fs = append(fs, func() int { return y.n })
		y.n += 100
	}(T{1}, T{2})
	run("C parameters", fs)

	// D: a named result.
	fs = nil
	r := func() (r T) {
		fs = append(fs, func() int { return r.n })
		r.n = 7
		return
	}()
	run("D named result", fs)
	fmt.Println("D result", r.n)

	// E: continue with a copy-back.
	fs = nil
	func() {
		for i := 0; i < 5; i++ {
			fs = append(fs, func() int { return i })
			if i%2 == 0 {
				i++
				continue
			}
			i += 10
		}
	}()
	run("E continue", fs)

	// F: a pointer-receiver call writes after the capture.
	fs = nil
	func() {
		for _, t := range []T{{1}, {2}} {
			fs = append(fs, t.Get)
			fs = append(fs, func() int { return t.n })
			t.Inc()
		}
	}()
	run("F receiver call", fs)

	// G: nested loops, the inner body writes the outer variable.
	fs = nil
	func() {
		for _, t := range []T{{1}, {2}} {
			for j := 0; j < 2; j++ {
				fs = append(fs, func() int { return t.n*100 + j })
				t.n += 10
				j += 0
			}
		}
	}()
	run("G nested loops", fs)

	// H: a local of the literal written in a loop that also captures it.
	fs = nil
	func() {
		x := T{1}
		for k := 0; k < 2; k++ {
			fs = append(fs, func() int { return x.n })
			x.n += 10
		}
	}()
	run("H shared local", fs)

	// I: method and generic.
	s := &S{}
	s.fill()
	run("I method", s.fs)
	gs := gen([]T{{1}, {2}}, func(p *T) { p.n += 10 })
	fmt.Println("I generic", gs[0]().n, gs[1]().n)

	// J: a literal's local written before the capture only (snapshot), and the literal called twice.
	fs = nil
	mk := func(v int) {
		x := T{v}
		x.n *= 2
		fs = append(fs, func() int { return x.n })
	}
	mk(1)
	mk(2)
	run("J written before", fs)

	// K: range over func of a literal's loop, write after the capture.
	fs = nil
	func() {
		seq := func(yield func(T) bool) {
			for _, v := range []T{{1}, {2}} {
				if !yield(v) {
					return
				}
			}
		}
		for t := range seq {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	run("K range over func", fs)
}
