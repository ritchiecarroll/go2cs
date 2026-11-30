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

// 6. concatenation and conversion inside the body.
func concat[T ~string](a, b T) T { return a + b }

// 7. range: Go ranges a ~string by runes, so a non-ASCII value counts runes, not bytes.
func runes[T ~string](t T) int {
	n := 0
	for range t {
		n++
	}
	return n
}

// 8. index and sub-slice: a byte, and the type parameter's own type.
func middle[T ~string](t T) (byte, T) { return t[1], t[1:3] }

// 9. a string value converted to T, and a constant returned as T.
func fromVar[T ~string](s string) T { return T(s) }

func konst[T ~string]() T { return "k" }

// 10. ordering against a constant, and string(t).
func before[T ~string](t T) bool { return t < "m" }

func toStr[T ~string](t T) string { return string(t) }

// 11. != with a constant and with a value, + and < against a literal.
func neqConst[T ~string](t T) bool { return t != c }

func neq[T ~string](a, b T) bool { return a != b }

func bang[T ~string](t T) T { return t + "!" }

// 12. range keeping the runes: their sum and the byte index of the last one.
func runeSum[T ~string](t T) (int, int) {
	sum, last := 0, -1
	for i, r := range t {
		sum += int(r)
		last = i
	}
	return sum, last
}

// 13. switch on t, with a constant case and a literal case.
func kind[T ~string](t T) string {
	switch t {
	case c:
		return "const"
	case "off":
		return "literal"
	default:
		return "other"
	}
}

// 14. T as a map key, written through a value and a literal.
func count[T ~string](ts ...T) (int, int) {
	m := map[T]int{}
	for _, t := range ts {
		m[t]++
	}
	return m["on"], len(m)
}

// 15. a typed constant converted to T, and an untyped constant expression.
const tc Mode = "on"

const ts string = "o" + "n"

func typedConst[T ~string](t T) (bool, bool) { return t == T(tc), t == T(ts) }

// 17. switches whose labels are all literals, for a string set and for a numeric one.
func word[T ~string](t T) int {
	switch t {
	case "on":
		return 1
	case "off":
		return 0
	}
	return -1
}

func num[T ~int | ~float64](v T) string {
	switch v {
	case 5:
		return "five"
	case 7:
		return "seven"
	}
	return "other"
}

// 18. a string set reached through a second named interface, and beside comparable.
type Str2 interface{ Str }

type StrCmp interface {
	~string
	comparable
}

func viaNamed[T Str2](t T) bool { return t == "on" }

func withCmp[T StrCmp](t T) bool { return t != "on" }

// 19. a tagless switch comparing T with constants, for a string set and for a numeric one.
func class[T ~string](t T) string {
	switch {
	case t == "a":
		return "a"
	case t > "m":
		return "late"
	}
	return "early"
}

func nclass[T ~int | ~float64](v T) string {
	switch {
	case v == 5:
		return "five"
	case v > 6:
		return "big"
	}
	return "small"
}

// 20. conversions out of T: to []byte, to []rune, to a defined string type, and copy from T.
func outBytes[T ~string](t T) int { return len([]byte(t)) }

func outRunes[T ~string](t T) int { return len([]rune(t)) }

func outMode[T ~string](t T) string { return Mode(t).String() }

func outCopy[T ~string](t T) (int, byte) {
	b := make([]byte, 3)
	n := copy(b, t)
	return n, b[0]
}

// 21. min and max with three arguments, a string set and a numeric one, one argument a constant.
func lo3[T ~string](a, b T) T { return min(a, b, "m") }

func hi3[T ~string](a, b T) T { return max(a, "m", b) }

func nlo3[T ~int | ~float64](a, b T) T { return min(a, b, 3) }

func nhi3[T ~int | ~float64](a, b T) T { return max(a, 3, b) }

// 22. a tagless switch with the constant on the left, and a label list mixing a T comparison with another.
func order[T ~string](t T, n int) string {
	switch {
	case "c" == t:
		return "c"
	case t == "d", n == 1:
		return "d-or-one"
	}
	return "none"
}

// 16. the Known issues workaround for a constraint with a method beside ~string: pass the method as a value.
func show[T ~string](t T, str func(T) string) string { return str(t) + "/" + string(t) }

func main() {
	m := Mode("on")
	fmt.Println(eqConst(m), eqConst[Mode]("off"), eqConst("on"))
	fmt.Println(length(m), length("abc"))
	fmt.Println(first(m), first([]byte("z")))
	fmt.Println(eqNamed(m, Mode("on")), eqNamed("a", "b"))
	fmt.Println(less(m, Mode("zz")), less("b", "a"), less(1, 2))
	fmt.Println(concat(m, Mode("!")), concat("a", "b"))
	fmt.Println(runes(Mode("héllo")), runes("日本"))
	b, mid := middle(Mode("hello"))
	fmt.Println(b, mid, fromVar[Mode]("x"), konst[Mode](), konst[string]())
	fmt.Println(before(Mode("a")), before(Mode("z")), toStr(m))
	fmt.Println(neqConst(m), neqConst("off"), neq(m, Mode("on")), neq("a", "b"))
	fmt.Println(bang(m), bang("hi"), before("a"), toStr("s"), fromVar[string]("y"))
	fmt.Println(runeSum(Mode("héllo")))
	fmt.Println(runeSum("日本"))
	fmt.Println(kind(m), kind(Mode("off")), kind("x"), kind("on"))
	fmt.Println(count(m, Mode("on"), Mode("x")))
	fmt.Println(count("on", "y"))
	fmt.Println(typedConst(m))
	fmt.Println(typedConst("off"))
	fmt.Println(eqConst(tc), length(tc), toStr(tc))
	fmt.Println(show(m, Mode.String))
	fmt.Println(word(m), word(Mode("off")), word("x"), num(5), num(7.0), num(2))
	fmt.Println(viaNamed(m), viaNamed("on"), viaNamed(Mode("x")), withCmp(m), withCmp("x"))
	fmt.Println(class(Mode("a")), class("z"), class(m), nclass(5), nclass(7.5), nclass(1))
	fmt.Println(outBytes(Mode("héllo")), outRunes(Mode("héllo")), outBytes("ab"), outRunes("日本"))
	fmt.Println(outMode(m), outMode("x"))
	fmt.Println(outCopy(Mode("hello")))
	fmt.Println(outCopy("z"))
	fmt.Println(lo3(Mode("x"), Mode("z")), lo3("a", "q"), hi3(Mode("a"), Mode("b")), hi3("x", "c"))
	fmt.Println(nlo3(5, 9), nlo3(1.5, 7.0), nhi3(1, 2), nhi3(2.5, 9.0))
	fmt.Println(order(Mode("c"), 0), order("d", 0), order("x", 1), order(Mode("x"), 0))
}
