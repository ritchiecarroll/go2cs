package main

import (
	"fmt"
	"strconv"

	"ConstraintAliases/cmplib"
)

type CmpAlias = comparable

type AnyAlias = any

type Cmp interface{ comparable }

type CmpIfaceAlias = Cmp

type Cmp2 Cmp

type Number interface{ ~int | ~float64 }

type NumAlias = Number

type Stringish = fmt.Stringer

type Celsius int

func (c Celsius) String() string { return strconv.Itoa(int(c)) + "C" }

type NumString interface {
	~int
	String() string
}

type NumStringAlias = NumString

type label struct{ s string }

func (l *label) String() string { return "<" + l.s + ">" }

func eqAlias[T CmpAlias](a, b T) bool { return a == b }

func show[T AnyAlias](v T) string { return fmt.Sprint(v) }

func eqWrap[T interface{ comparable }](a, b T) bool { return a == b }

func eqWrapAlias[T interface{ CmpAlias }](a, b T) bool { return a == b }

func eqNamed[T Cmp](a, b T) bool { return a == b }

func eqNamedAlias[T CmpIfaceAlias](a, b T) bool { return a == b }

func eqDefined[T Cmp2](a, b T) bool { return a == b }

func sum[T NumAlias](a, b T) T { return a + b }

func sumInline[T cmplib.Num](a, b T) T { return a + b }

func str[T Stringish](v T) string { return v.String() }

func describe[T NumStringAlias](v T) string { return (v + 1).String() }

func describeInline[T cmplib.NumStr](v T) string { return (v * 2).String() }

type set[K CmpAlias] map[K]bool

func (s set[K]) add(k K) { s[k] = true }

func main() {
	s := set[string]{}
	s.add("a")
	s.add("a")
	p := &label{"x"}
	fmt.Println(eqAlias(1, 1), eqAlias("a", "b"), show(7), show("seven"))
	fmt.Println(eqWrap(1, 2), eqWrapAlias(p, p), eqNamed(3, 3), eqNamedAlias("x", "x"), eqDefined(2.5, 2.5))
	fmt.Println(sum(1, 2), sum(1.5, 2), sumInline(3, 4), len(s))
	fmt.Println(str(Celsius(21)), str(p), describe(Celsius(9)), describeInline(Celsius(4)))
	fmt.Println(cmplib.Has([]string{"a", "b"}, "b"), cmplib.Has([]*label{p}, &label{"x"}))
	aliasFold()
	aliasPointer()
}
