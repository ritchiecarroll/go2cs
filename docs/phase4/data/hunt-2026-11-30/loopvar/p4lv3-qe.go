package main

import "fmt"

type T struct{ n int }

func (t *T) Inc() { t.n++ }

func main() {
	var fs []func() int
	for t := (T{0}); t.n < 3; {
		fs = append(fs, func() int { return t.n })
		t.Inc()
	}
	fmt.Println(len(fs), fs[0](), fs[1](), fs[2]())

	func() {
		for t := (T{0}); t.n < 3; {
			defer func() { fmt.Print(t.n, " ") }()
			t.Inc()
		}
	}()
	fmt.Println()
}
