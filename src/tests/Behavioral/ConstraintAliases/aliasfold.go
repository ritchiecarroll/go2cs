package main

import (
	"fmt"
	"strconv"
)

// An alias reached INSIDE a constraint is read through to the type it names, wherever it sits: an alias of an
// instantiated method-set interface (`type IntGetter = Getter[int]`) or of a generic one (`GA[int]`, `GA[T]`), an
// alias embedded in a constraint beside a method or another alias, a union term and an inline constraint. A
// function-local alias of a constraint keeps its one-line comment on a line of its own.

type Getter[T any] interface{ Get() T }

type GA[T any] = Getter[T]

type IntGetter = Getter[int]

type NumOf[T any] interface {
	~int | ~float64
	Scale(T) T
}

type NA[T any] = NumOf[T]

type SliceOf[E any] interface{ ~[]E }

type SA[E any] = SliceOf[E]

type IntSlices = SliceOf[int]

type Shower interface{ Show() string }

type ShowAlias = Shower

type NumShow interface {
	NumAlias
	Show() string
}

type NumShow2 interface {
	NumAlias
	ShowAlias
}

type NumOrStr interface{ NumAlias | ~string }

type NumShowAlias = NumShow

type CmpShow interface {
	CmpAlias
	Show() string
}

type Row []int

type box struct{ v int }

func (b box) Get() int { return b.v }

type Deg int

func (d Deg) Show() string { return strconv.Itoa(int(d)) + "deg" }

func (d Deg) Scale(by int) int { return int(d) * by }

type Name string

func get[G GA[int]](g G) int { return g.Get() + 1 }

func get2[G IntGetter](g G) int { return g.Get() + 2 }

func getT[T any, G GA[T]](g G) T { return g.Get() }

func scale[N NA[int]](n N) int { return (n + 1).Scale(3) }

func first[S SA[E], E any](s S) E { return s[0] }

func total[S IntSlices](s S) int {
	t := 0
	for _, v := range s {
		t += v
	}
	return t
}

func bump[T NumShow](v T) string { return (v + 1).Show() }

func bump2[T NumShow2](v T) string { return (v + 2).Show() }

func bumpA[T NumShowAlias](v T) string { return (v + 3).Show() }

func plus[T NumOrStr](a, b T) T { return a + b }

func inl[T interface{ NumAlias }](a, b T) T { return a * b }

func inlM[T interface {
	NumAlias
	Show() string
}](v T) string {
	return (v + 4).Show()
}

func inlU[T NumAlias | ~string](a, b T) T { return a + b }

func eqShow[T CmpShow](a, b T) string {
	if a == b {
		return "eq " + a.Show()
	}
	return "ne " + b.Show()
}

func localAliases() int {
	type N = Number
	type L = comparable
	return 2
}

func aliasFold() {
	var g GA[int] = box{20}
	var h IntGetter = g
	fmt.Println("alias fold", get(box{6}), get2(box{6}), get2(h), getT[int](box{7}), scale(Deg(4)), first(Row{4, 5}), total(Row{1, 2, 3}))
	fmt.Println("alias fold", bump(Deg(1)), bump2(Deg(1)), bumpA(Deg(1)), plus(1, 2), plus("a", "b"), plus(Name("x"), Name("y")), plus(1.5, 1))
	fmt.Println("alias fold", inl(3, 4), inl(1.5, 2), inlM(Deg(1)), inlU(2, 3), inlU("p", "q"), eqShow(Deg(2), Deg(2)), eqShow(Deg(2), Deg(3)), localAliases())
}
