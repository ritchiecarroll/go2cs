package main

import (
	"fmt"
	"sync"
)

type T struct{ n int }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func topDefer() {
	for _, t := range []T{{1}, {2}} {
		defer func() { fmt.Println("top-level deferred", t.n) }()
		t.n += 10
	}
}

func worker(ts []T) []func() int {
	var fs []func() int
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, t := range ts {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	wg.Wait()
	return fs
}

func main() {
	topDefer()

	var fs []func() int
	func() {
		for _, t := range []T{{1}, {2}} {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	run("range in a literal", fs)

	fs = nil
	func() {
		for i := 0; i < 30; i++ {
			fs = append(fs, func() int { return i })
			i += 10
		}
	}()
	run("three-clause in a literal", fs)

	run("range in a go literal", worker([]T{{1}, {2}}))

	fs = nil
	func() {
		for _, t := range []T{{1}, {2}} {
			add := func() { t.n += 10 }
			add()
			fs = append(fs, func() int { return t.n })
		}
	}()
	run("closure writes, in a literal", fs)

	fs = nil
	func() {
		for i := range 2 {
			fs = append(fs, func() int { return i })
			i += 10
		}
	}()
	run("range int in a literal", fs)
}
