package gk

import "runtime"

type S struct {
	D any
	L int
}

func Int(d string) int { _, _, l, _ := runtime.Caller(1); return l }

func Str(d string) S { _, _, l, _ := runtime.Caller(1); return S{d, l} }

func Anys(n string, a ...any) { println(n, len(a)) }

func Ints(n string, a ...int) {
	print(n)
	for _, x := range a {
		print(" ", x)
	}
	println()
}

func Two(n string, a, b int) { println(n, a, b) }
