package main

import "fmt"

func tp[any comparable, string interface{}](a any, b string) (any, string) { return a, b }
func tp2[int any](v int) int                                               { return v }
func tp3[len, cap any](a len, b cap) (len, cap)                            { return a, b }

type number interface{ ~int | ~float64 }

func sum[float64 number](vs ...float64) (total float64) {
	for _, v := range vs {
		total += v
	}
	return
}

type holder[string any] struct {
	v    string
	name []byte
}

func (h holder[string]) get() string { return h.v }

func (h *holder[string]) set(v string) { h.v = v }

type pair[error, nil any] struct {
	error error
	b     nil
}

func newPair[error, nil any](e error, n nil) pair[error, nil] {
	return pair[error, nil]{error: e, b: n}
}

func (p pair[bool, _]) first() bool { return p.error }

// The predeclared name is itself again outside the declaration that takes it.
func outside(v int) string { return fmt.Sprint(len("abc"), v, any(v)) }

func inner[string any](v string) int {
	keep := func(x string) []string { return []string{x, v} }
	var m map[int]string
	m = map[int]string{1: v}
	return len(keep(v)) + len(m)
}

func convert[rune ~int32 | ~int64, byte ~int32 | ~int64](r rune) byte { return byte(r) }

func typeParams() {
	fmt.Println(tp(1, "x"))
	fmt.Println(tp2("s"))
	fmt.Println(tp3(1.5, true))
	fmt.Println(sum(1, 2, 3), sum(1.5, 2))
	h := holder[int]{v: 3, name: []byte("n")}
	h.set(4)
	fmt.Println(h.get(), len(h.name))
	p := newPair("e", 7)
	fmt.Println(p.first(), p.error, p.b)
	fmt.Println(outside(5), inner("q"), convert[int32, int64](9))
	ownNames()
}
