// GenericImplCarrierShapes guards two conversions of a generic type's value or pointer to an interface that
// did not build:
//
//   - an ANONYMOUS interface satisfied by one instantiation (`var p interface{ Push(int) } = &Stack[int]{}`): the
//     interface is lifted to a named C# interface, and the pair needs the closed carrier a named interface gets;
//   - a generic struct embedding an interface over its OWN type parameter (`Wrapper[T]{ Getter[T] }`), whose value
//     satisfies it: the struct needs the promoted methods as its own value methods, so go2cs-gen can widen the
//     closed record `Wrapper<nint> : Getter<nint>` to the open `Wrapper<T> : Getter<T>`.
//
// The named-interface and pointer-only forms are the near misses: both built before.
package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Len() int { return len(s.items) }

type Getter[T any] interface{ Get() T }

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

// Wrapper's value satisfies Getter[T] through the embed alone.
type Wrapper[T any] struct{ Getter[T] }

// Pair embeds an interface over its second type parameter.
type Pair[K comparable, V any] struct {
	Getter[V]
	key K
}

// Ptr satisfies Getter[T] only through its pointer: Get is declared on *Ptr[T] and shadows the embed's.
type Ptr[T any] struct {
	Getter[T]
	n int
}

func (p *Ptr[T]) Get() T { p.n++; return p.Getter.Get() }

type pusher interface{ Push(int) }

func main() {
	// Anonymous interface, pointer form.
	var p interface{ Push(int) } = &Stack[int]{}
	p.Push(3)
	p.Push(4)
	fmt.Println("anon ptr:", p.(*Stack[int]).Len())

	// Anonymous interface, value form.
	var g interface{ Get() string } = box[string]{"seven"}
	fmt.Println("anon value:", g.Get())

	// Near miss: the named interface.
	var n pusher = &Stack[int]{}
	n.Push(1)
	fmt.Println("named ptr:", n.(*Stack[int]).Len())

	// Own-type-parameter embed, value form.
	var w Getter[int] = Wrapper[int]{box[int]{7}}
	fmt.Println("embed value:", w.Get())

	w2 := Wrapper[string]{box[string]{"direct"}}
	fmt.Println("embed direct:", w2.Get())

	var q Getter[float64] = Pair[string, float64]{box[float64]{2.5}, "k"}
	fmt.Println("embed pair:", q.Get())

	var wp Getter[int] = &Wrapper[int]{box[int]{8}}
	fmt.Println("embed value via pointer:", wp.Get())

	_, isWrapper := w.(Wrapper[int])
	fmt.Println("assert:", isWrapper)

	// Near miss: pointer-only satisfaction.
	pp := &Ptr[int]{Getter: box[int]{9}}
	var pg Getter[int] = pp
	fmt.Println("embed ptr:", pg.Get(), pp.n)
}
