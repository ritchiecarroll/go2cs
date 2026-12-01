package main

import (
	"fmt"
	"iter"
)

type T struct{ n int }

func (t *T) inc() { t.n++ }

func run(name string, fs []func() int) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func seq() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range []int{1, 2} {
			if !yield(v) {
				return
			}
		}
	}
}

func main() {
	var fs []func() int

	fs = nil
	for i := 0; i < 30; i++ {
		fs = append(fs, func() int { return i })
		i += 10
	}
	run("three-clause body write", fs)

	fs = nil
	for i := 0; i < 6; i++ {
		fs = append(fs, func() int { return i })
		if i%2 == 0 {
			i += 1
			continue
		}
		i += 2
	}
	run("three-clause continue", fs)

	fs = nil
	for i, j := 0, 10; i < 2; i, j = i+1, j-1 {
		fs = append(fs, func() int { return i + j })
		j += 100
	}
	run("two clause vars", fs)

	fs = nil
	for _, t := range []T{{1}, {2}} {
		t.n *= 2
		fs = append(fs, func() int { return t.n })
	}
	run("write before capture", fs)

	fs = nil
	var out []int
	for _, t := range []T{{1}, {2}} {
		add := func() { t.n += 10 }
		add()
		out = append(out, t.n)
	}
	fmt.Println("closure writes:", out)

	fs = nil
	for _, t := range []T{{1}, {2}} {
		for j := 0; j < 2; j++ {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}
	run("inner loop writes outer var", fs)

	fs = nil
	for i, v := range []int{5, 6} {
		fs = append(fs, func() int { return i + v })
		i += 100
	}
	run("index var", fs)

	fs = nil
	for i := range 3 {
		fs = append(fs, func() int { return i })
		i += 10
	}
	run("range int", fs)

	fs = nil
	for _, r := range "ab" {
		fs = append(fs, func() int { return int(r) })
		r++
	}
	run("range string", fs)

	fs = nil
	for v := range seq() {
		fs = append(fs, func() int { return v })
		v += 10
	}
	run("range func", fs)

	fs = nil
	for k, v := range map[string]int{"a": 1} {
		fs = append(fs, func() int { return len(k) + v })
		k += "zz"
		v += 10
	}
	run("map", fs)

	func() {
		for _, t := range []T{{1}, {2}} {
			defer func() { fmt.Println("deferred", t.n) }()
			t.n += 10
		}
	}()

	fs = nil
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
		t.inc()
	}
	run("pointer method after capture", fs)

	fs = nil
	var ps []*T
	for _, t := range []T{{1}, {2}} {
		ps = append(ps, &t)
		fs = append(fs, func() int { return t.n })
	}
	*ps[0] = T{9}
	run("address stored and captured", fs)

	fs = nil
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return func() int { return t.n }() })
		if t.n == 1 {
			t.n = 7
		}
	}
	run("nested literal, write in if", fs)

	fs = nil
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	for v := range ch {
		fs = append(fs, func() int { return v })
		v *= 5
	}
	run("range chan", fs)
}
