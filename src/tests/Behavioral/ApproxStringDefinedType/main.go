package main

import (
	"cmp"
	"fmt"
)

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

const c = "on"

// 1. ~string with ==, the reported shape.
func eqConst[T ~string](t T) bool { return t == c }

// 2. ~string without ==.
func length[T ~string](t T) int { return len(t) }

// 3. ~string | ~[]byte.
func first[T ~string | ~[]byte](t T) byte { return t[0] }

// 4. a named constraint interface.
type Str interface{ ~string }

func eqNamed[T Str](a, b T) bool { return a == b }

// 5. cmp.Ordered.
func less[T cmp.Ordered](a, b T) bool { return a < b }

// 6. a method on T.
type Stringer interface {
	~string
	String() string
}

func show[T Stringer](t T) string { return t.String() + "/" + string(t) }

// 7. concatenation and conversion inside the body.
func concat[T ~string](a, b T) T { return a + b }

func main() {
	m := Mode("on")
	fmt.Println(eqConst(m), eqConst[Mode]("off"), eqConst("on"))
	fmt.Println(length(m), length("abc"))
	fmt.Println(first(m), first([]byte("z")))
	fmt.Println(eqNamed(m, Mode("on")), eqNamed("a", "b"))
	fmt.Println(less(m, Mode("zz")), less("b", "a"), less(1, 2))
	fmt.Println(show(m))
	fmt.Println(concat(m, Mode("!")), concat("a", "b"))
}
