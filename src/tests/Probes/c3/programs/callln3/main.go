package main

import (
	"runtime"

	"callln3/gk"
)

func Int(d string) int { _, _, l, _ := runtime.Caller(1); return l }

func Str(d string) gk.S { _, _, l, _ := runtime.Caller(1); return gk.S{D: d, L: l} }

func lines(n string, a ...any) {
	print(n)
	for _, x := range a {
		switch x := x.(type) {
		case int:
			print(" ", x)
		case gk.S:
			print(" ", x.L)
		}
	}
	println()
}

func main() {
	gk.Two("other pkg, int params",
		gk.Int("a"),
		gk.Int("b"))
	gk.Two("same pkg, int params",
		Int("a"),
		Int("b"))
	gk.Ints("other pkg, ...int",
		gk.Int("a"),
		gk.Int("b"))
	gk.Ints("same pkg, ...int",
		Int("a"),
		Int("b"))
	lines("other pkg, int, ...any",
		gk.Int("a"),
		gk.Int("b"))
	lines("same pkg, int, ...any",
		Int("a"),
		Int("b"))
	lines("other pkg, struct, ...any",
		gk.Str("a"),
		gk.Str("b"))
	lines("same pkg, struct, ...any",
		Str("a"),
		Str("b"))
	lines("one, other pkg, int",
		gk.Int("a"))
	lines("one, same pkg, int",
		Int("a"))
	lines("one, same pkg, struct",
		Str("a"))
}
