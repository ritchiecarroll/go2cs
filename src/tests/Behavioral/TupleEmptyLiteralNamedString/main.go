package main

import (
	"fmt"
	"strings"

	"TupleEmptyLiteralNamedString/names"
)

// nameSuffix is protoregistry's: Pop assigns the untyped "" through its pointer receiver inside a tuple.
type nameSuffix string

func (s *nameSuffix) Pop() (name names.Name) {
	if i := strings.IndexByte(string(*s), '.'); i >= 0 {
		name, *s = names.Name((*s)[:i]), (*s)[i+1:]
	} else {
		name, *s = names.Name((*s)), ""
	}
	return name
}

// scopeOf is protodesc's findDescriptor opening: a FOREIGN defined string target.
func scopeOf(scope names.FullName, ref string) (names.FullName, string) {
	if strings.HasPrefix(ref, ".") {
		scope, ref = "", ref[1:]
	}
	return scope, ref
}

type A = string

type N A

type N2 N

func chain() (N, N2, int) {
	var n N = "n"
	var n2 N2 = "n2"
	var k int
	n, k = "", 1
	n2, k = "", k+1
	return n, n2, k
}

func forInit() (nameSuffix, int) {
	n := 0
	s := nameSuffix("set")
	for s, n = "", 0; n < 3; n++ {
	}
	return s, n
}

// Controls: a target typed exactly string, a non-empty literal, and a type parameter constrained ~string.
func plain() (string, int) {
	s, k := "x", 0
	s, k = "", 1
	return s, k
}

func nonEmpty() nameSuffix {
	var a nameSuffix
	var k int
	a, k = "x.y", 2
	_ = k
	return a
}

func generic[T ~string](seed T) (T, int) {
	t, k := seed, 0
	t, k = "", 1
	return t, k
}

func show[S ~string](s S) string { return "[" + string(s) + "]" }

func main() {
	s := nameSuffix("Field.Kind")
	fmt.Println("pop:", s.Pop(), s.Pop(), s.Pop(), show(s))

	scope, ref := scopeOf("google.protobuf", ".pkg.Message")
	fmt.Println("scope:", show(scope), ref)
	scope, ref = scopeOf(names.FullName("google.protobuf.Any").Parent(), "Field")
	fmt.Println("scope:", show(scope), ref)

	n, n2, k := chain()
	fmt.Println("chain:", show(n), show(n2), k)

	fs, fn := forInit()
	fmt.Println("for-init:", show(fs), fn)

	p, pk := plain()
	g, gk := generic[nameSuffix]("seed")
	fmt.Println("controls:", show(p), pk, show(nonEmpty()), show(g), gk)
}
