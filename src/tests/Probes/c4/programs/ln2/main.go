package main

import (
	"fmt"
	"runtime"
)

func at(s string) {
	out := s
	for i := 1; i < 5; i++ {
		_, _, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		out += fmt.Sprint(" ", line)
	}
	fmt.Println(out)
}

type HF func(int)

func use(m func(HF) HF, f HF) { m(f)(3) }

func pick(f func() (int, func())) { n, g := f(); g(); _ = n }

func main() {
	use(func(next HF) HF {
		return func(k int) {
			at("before")
			if k > 2 {
				at("in if")
			}
			next(k)
			at("after")
		}
	}, func(k int) { at("last") })
	use(func(next HF) HF {
		return HF(func(k int) {
			defer func() {
				recover()
				at("deferred")
			}()
			for i := range 2 {
				next(i)
			}
			var m map[int]int
			m[k] = 1
		})
	}, func(k int) {
		at("last 2")
	})
	use(func(next HF) HF {
		return func(k int) { next(k); at("one line") }
	}, func(k int) {})
	f := func() func() int {
		return func() int {
			x := 1
			at("value")
			return x
		}
	}
	fmt.Println(f()())
	pick(func() (int, func()) {
		return 2, func() {
			fmt.Println()
			at("pair")
		}
	})
	g := func(a int) map[string]func() {
		return map[string]func(){
			"a": func() {
				at("map a")
			},
			"b": func() {
				_ = a
				at("map b")
			},
		}
	}
	g(1)["a"]()
	g(1)["b"]()
}
