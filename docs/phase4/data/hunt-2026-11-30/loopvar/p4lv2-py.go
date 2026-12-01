package main

import "fmt"

type T struct{ n int }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	var fs []func() int
	func() {
		for _, t := range []T{{1}, {2}} {
			fs = append(fs, func() int { return t.n })
		}
	}()
	run("old range in a literal", fs)

	fs = nil
	func() {
		for p := (&T{1}); p.n < 3; p = (&T{p.n + 1}) {
			fs = append(fs, func() int { return p.n })
		}
	}()
	run("old three-clause in a literal", fs)

	fs = nil
	func() {
		for _, t := range []T{{1}, {2}} {
			defer func() { fmt.Println("old deferred in a literal", t.n) }()
		}
	}()
}
