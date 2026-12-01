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

func main() {
	var fs []func() int

	for t := (T{0}); t.Get() < 30; t.Inc() {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	run("a Get and Inc", fs)

	fs = nil
	for t := (T{0}); t.n < 30; t.Inc() {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	run("b Inc in the post", fs)

	fs = nil
	for t := (T{0}); t.Get() < 30; t.n++ {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	run("c Get in the condition", fs)

	n := 0
	for t := (T{0}); t.Get() < 30; t.Inc() {
		t.n += 10
		n++
	}
	fmt.Println("d no closure", n)

	fs = nil
	for t := (T{0}); t.n < 3; t.Inc() {
		fs = append(fs, func() int { return t.n })
	}
	run("e no body write", fs)

	fs = nil
	for t := (T{0}); t.n < 30; t.Inc() {
		fs = append(fs, func() int { return t.n })
		t.Inc()
		t.Inc()
	}
	run("f Inc in the body", fs)
}
