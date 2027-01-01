// Package whose: a struct that embeds an interface of one package has its m, and a's from another embed. Which package the forward for the
// interface's m belongs to is read from the interface that is embedded, not from one that the struct implements as well (J560).
package whose

import (
	"fmt"

	"ForeignPromotionAtRunTime/whose/a"
	"ForeignPromotionAtRunTime/whose/b"
)

type AI interface{ a.K }
type BI = b.I
type U struct {
	a.T
	b.I
}
type Two struct {
	a.K
	b.I
}
type TwoP struct {
	*a.V
	b.I
}
type Same struct {
	a.I
	Low
}
type Low struct{ b.I }
type Def U
type DefTwo Two
type Gen[X any] struct {
	a.T
	b.I
	V X
}
type Third struct {
	AI
	b.I
}

func ask(n string, v any) {
	defer func() {
		if recover() != nil {
			fmt.Println(n, "panic")
		}
	}()
	fmt.Println(n, a.Lit(v), a.Hid(v), a.Exp(v), a.Sw(v), "|", b.Lit(v), b.Exp(v))
}

func Run() {
	i, k := b.T{}, a.T{}
	ask("U", U{I: i})
	ask("&U", &U{I: i})
	ask("Two", Two{k, i})
	ask("&Two", &Two{k, i})
	ask("TwoP", TwoP{&a.V{}, i})
	ask("Same", Same{k, Low{i}})
	ask("Low", Low{i})
	ask("Def", Def{I: i})
	ask("DefTwo", DefTwo{k, i})
	ask("Gen", Gen[int]{I: i})
	ask("&Gen", &Gen[string]{I: i})
	ask("Third", Third{k, i})
	fmt.Println(a.Lit(U{}), a.Hid(&U{}), a.Exp(U{}), a.Sw(U{}))
	fmt.Println(U{I: i}, Two{k, i})
	variadic()
}
