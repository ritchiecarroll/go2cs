package main

import (
	"fmt"
	"strings"
)

type Mode string

type A interface{ ~string }
type B interface{ A }
type C interface {
	~string
	comparable
}

func toBytes[T ~string](t T) []byte   { return []byte(t) }
func toRunes[T ~string](t T) []rune   { return []rune(t) }
func fromBytes[T ~string](b []byte) T { return T(b) }
func fromRune[T ~string](r rune) T    { return T(r) }
func cross[T, U ~string](u U) T       { return T(u) }
func smaller[T ~string](a, b T) T     { return min(a, b, "m") }
func plusEq[T ~string](t T) T {
	t += "x"
	t += t
	return t
}
func empty[T ~string](t T) bool { return t == "" || len(t) == 0 }
func lits[T ~string]() []T      { return []T{"a", "b"} }
func keyed[T ~string]() map[T]int {
	return map[T]int{"on": 1}
}
func zero[T ~string]() T {
	var z T
	return z
}
func decl[T ~string]() T {
	var s T = "a"
	x := T("b")
	return s + x
}
func nestedB[T B](t T) bool    { return t == "on" }
func withCmp[T C](t T) bool    { return t == "on" }
func contains[T ~string](t T, sub string) bool {
	return strings.Contains(string(t), sub)
}
func pass[T ~string](t T) T { return ident[T]("lit") + ident(t) }
func ident[T ~string](t T) T { return t }
func anyOf[T ~string](t T) string {
	switch v := any(t).(type) {
	case string:
		return "string " + v
	case fmt.Stringer:
		return "stringer"
	}
	return fmt.Sprint(t)
}
func loop[T ~string](t T) (n int) {
	for i := 0; i < len(t); i++ {
		if t[i] == 'l' {
			n++
		}
	}
	return
}
func tail[T ~string](t T) T { return t[1:] + t[:1] }
func closure[T ~string](t T) func() T {
	return func() T { return t + "?" }
}

type Box[T ~string] struct{ v T }

func (b Box[T]) Get() T      { return b.v + "!" }
func (b Box[T]) Is(s T) bool { return b.v == s || b.v == "box" }

func main() {
	m := Mode("hello")
	fmt.Println(toBytes(m), toRunes(Mode("hé")), fromBytes[Mode]([]byte("ab")), fromRune[Mode]('x'), cross[Mode]("s"), cross[string](m))
	fmt.Println(smaller(m, Mode("zz")), smaller("z", "y"), plusEq(m), empty(Mode("")), empty("a"), lits[Mode](), keyed[Mode]())
	fmt.Printf("%q %q %v %v %v\n", zero[Mode](), decl[Mode](), nestedB(Mode("on")), withCmp(Mode("on")), contains(m, "ell"))
	fmt.Println(pass(m), anyOf(m), anyOf("s"), loop(m), tail(m), closure(m)(), Box[Mode]{m}.Get(), Box[string]{"box"}.Is("x"))
}
