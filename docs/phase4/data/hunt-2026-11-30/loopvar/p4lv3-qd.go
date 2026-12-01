package main

import "fmt"

type T struct{ n int }

func (t *T) Inc()    { t.n++ }
func (t T) Get() int { return t.n }

func next(t T) T { return T{t.n + 1} }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	var fs []func() int

	for t := (T{0}); t.n < 30; t = next(t) {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	run("h post assigns the variable", fs)

	fs = nil
	for a := [2]int{0, 0}; a[0] < 30; a[0]++ {
		fs = append(fs, func() int { return a[0] })
		a[0] += 10
	}
	run("i array element", fs)

	fs = nil
	for t := (T{0}); t.n < 30; t.n++ {
		fs = append(fs, func() int { return t.n })
		t.Inc()
	}
	run("k Inc in the body only", fs)

	fs = nil
	for t := (T{0}); t.n < 30; t = next(t) {
		fs = append(fs, func() int { return t.n })
		t.Inc()
	}
	run("l post assigns, Inc in the body", fs)

	fs = nil
	for t := (T{0}); t.n < 30; t = next(t) {
		fs = append(fs, t.Get)
		t.n += 10
	}
	run("m method value, field write", fs)

	n := 0
	for t := (T{0}); t.n < 30; t = next(t) {
		defer func() { fmt.Print(" ", t.n) }()
		t.n += 10
		n++
	}
	fmt.Print("o deferred:", n)
}
