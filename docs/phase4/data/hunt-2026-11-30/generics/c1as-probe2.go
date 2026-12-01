package main

import "fmt"

type Mode string
type Other string

type Exact interface{ string }

func toMode[T ~string](t T) Mode   { return Mode(t) }
func app[T ~string](b []byte, t T) []byte { return append(b, t...) }
func cp[T ~string](b []byte, t T) int     { return copy(b, t) }
func exact[T Exact](t T) bool      { return t == "on" }
func pair[T ~string, U ~string](t T, u U) bool { return string(t) == string(u) }
func viaAny[T ~string](t T) any    { return t }
func ptr[T ~string](p *T) { *p = "set" }
func sw[T ~string](t T) int {
	switch {
	case t == "a":
		return 1
	case t > "m":
		return 2
	}
	return 0
}
func def[T ~string](t T) (r T) {
	if t == "" {
		r = "empty"
		return
	}
	return t
}
func variadic[T ~string](ts ...T) T {
	var out T
	for _, t := range ts {
		out += t + ","
	}
	return out
}

func main() {
	m := Mode("on")
	fmt.Println(toMode(Other("x")), string(app(nil, m)), cp(make([]byte, 1), m), exact("on"), pair(m, Other("on")), viaAny(m))
	ptr(&m)
	fmt.Println(m, sw(Mode("a")), sw("z"), def(Mode("")), variadic(m, "lit"), variadic[Mode]("a", "b"))
}
