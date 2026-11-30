// GenericIfaceAssert guards a type assertion, and a type switch, to an INSTANTIATED generic interface
// (x.(Source[int])) when no conversion anywhere names the pair: Go answers by method set alone, so a value
// whose methods match satisfies Source[int] and not Source[float64]. Covers a type that declares the
// methods, one that promotes them from two embeds, one never converted to anything, a pointer receiver,
// a type from another package, a generic interface declared in another package, and the false controls.
package main

import (
	"fmt"

	src "go/genericifacesrc"
)

type Source[T any] interface {
	Next() T
	Name() string
}

type Namer interface{ Name() string }

type direct struct{}

func (direct) Next() int    { return 1 }
func (direct) Name() string { return "direct" }

type nameOwn struct{}

func (nameOwn) Name() string { return "own name" }

type nextOwn struct{}

func (nextOwn) Next() int { return 9 }

type plainG struct {
	nameOwn
	nextOwn
}

type hidden struct{}

func (hidden) Next() int    { return 3 }
func (hidden) Name() string { return "hidden" }

type ptrSrc struct{ n int }

func (p *ptrSrc) Next() int    { p.n++; return p.n }
func (p *ptrSrc) Name() string { return "ptr" }

type wrongNext struct{}

func (wrongNext) Next() string { return "no" }
func (wrongNext) Name() string { return "wrong" }

type key struct{}

func (key) Key() string { return "k" }

//go:noinline
func box(i int) any {
	switch i {
	case 0:
		return direct{}
	case 1:
		return plainG{}
	case 2:
		return hidden{}
	case 3:
		return &ptrSrc{n: 40}
	case 4:
		return src.NewTicker(5)
	case 5:
		return ptrSrc{}
	default:
		return wrongNext{}
	}
}

func kind(v any) string {
	switch s := v.(type) {
	case Source[float64]:
		return "Source[float64]"
	case Source[int]:
		return fmt.Sprint("Source[int] ", s.Next(), " ", s.Name())
	case Namer:
		return "Namer " + s.Name()
	default:
		return "none"
	}
}

func main() {
	_, ok1 := any(direct{}).(Source[int])
	_, ok2 := any(plainG{}).(Source[int])
	fmt.Println("literals", ok1, ok2)

	for i := 0; i < 7; i++ {
		v := box(i)
		s, okS := v.(Source[int])
		_, okF := v.(Source[float64])
		_, okN := v.(Namer)
		got := "-"
		if okS {
			got = fmt.Sprint(s.Next(), " ", s.Name())
		}
		fmt.Println(i, "Source[int]", okS, got, "Source[float64]", okF, "Namer", okN, "|", kind(v))
	}

	k, okK := any(key{}).(src.Keyed[string])
	_, okKi := any(key{}).(src.Keyed[int])
	fmt.Println("Keyed[string]", okK, "Keyed[int]", okKi)
	if okK {
		fmt.Println("key", k.Key())
	}
}
