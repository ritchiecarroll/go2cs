package main

import (
	"fmt"
	"strings"

	"P3VA/chunks"
	ch2 "P3VA/chunks"
)

type Writer struct{ total int }

func (w *Writer) AddSeries(ref int, chunks ...chunks.Meta) error {
	for _, c := range chunks {
		w.total += c.N
	}
	if len(chunks) > 0 {
		w.total += chunks[0].N * ref
	}
	return nil
}

func count(ms ...chunks.Meta) int { return len(ms) }

func forward(chunks ...chunks.Meta) int { return count(chunks...) }

func grow(chunks ...chunks.Meta) []chunks.Meta {
	chunks = append(chunks, chunks[0])
	return chunks
}

func first(chunks ...chunks.Meta) *chunks.Meta { return &chunks[0] }

func closure(chunks ...chunks.Meta) func() int {
	return func() int {
		chunks = chunks[1:]
		return len(chunks)
	}
}

func gen[T any](t T, chunks ...chunks.Meta) (T, int) { return t, len(chunks) }

type Box[T any] struct{ v T }

func (b Box[T]) add(chunks ...chunks.Meta) int { return len(chunks) + 1 }

type adder interface {
	add(chunks ...chunks.Meta) int
}

func builders(strings ...*strings.Builder) int {
	n := 0
	for _, b := range strings {
		n += b.Len()
	}
	return n
}

func stringers(fmt ...fmt.Stringer) int { return len(fmt) }

func aliased(ch2 ...ch2.Meta) int {
	n := 0
	for i := range ch2 {
		n += ch2[i].N
	}
	return n
}

func deferred(chunks ...chunks.Meta) (n int) {
	defer func() { n += len(chunks) }()
	chunks = chunks[:1]
	return 10
}

func boxed(chunks ...chunks.Meta) int {
	p := &chunks
	*p = append(*p, (*p)[0])
	return len(chunks)
}

func shadow(chunks ...chunks.Meta) int {
	n := 0
	for _, chunks := range chunks {
		n += chunks.N
	}
	return n
}

func two(fmt int, chunks ...chunks.Meta) int { return fmt + len(chunks) }

func unused(sort ...int) int { return len(sort) }

func unusedOs(os ...int) int {
	t := 0
	for _, x := range os {
		t += x
	}
	return t
}

func bodyOnly(n int, xs ...int) int {
	ms := chunks.Of(xs...)
	return n + len(ms)
}

func inGo(chunks ...chunks.Meta) int {
	done := make(chan int)
	go func() { done <- len(chunks) }()
	return <-done
}

type name string

func (n name) String() string { return string(n) }

func main() {
	w := &Writer{}
	ms := chunks.Of(1, 2, 3)
	e1 := w.AddSeries(2, ms...)
	t1 := w.total
	e2 := w.AddSeries(1)
	t2 := w.total
	e3 := (*Writer).AddSeries(w, 1, chunks.Meta{N: 5})
	fmt.Println(1, e1, t1, e2, t2, e3, w.total)
	fmt.Println(2, forward(ms...), forward(), forward(chunks.Meta{}), grow(ms[:1]...), *first(ms...))
	c := closure(ms...)
	fmt.Println(3, c(), c(), len(ms))
	fmt.Println(gen(4, ms...))
	var a adder = Box[string]{"b"}
	fmt.Println(5, a.add(ms...), Box[int]{}.add(), a.add(chunks.Meta{}))
	var b1, b2 strings.Builder
	b1.WriteString("ab")
	b2.WriteString("cde")
	fmt.Println(6, builders(&b1, &b2), stringers(name("x"), name("y")), aliased(ms...), aliased())
	fmt.Println(7, deferred(ms...), boxed(ms...), shadow(ms...), two(1, ms...), len(ms))
	fmt.Println(8, unused(1, 2), unusedOs(3, 4), bodyOnly(1, 2, 3), inGo(ms...), sorted([]int{2, 1}), args())
	lit := func(chunks ...chunks.Meta) int { return len(chunks) }
	fmt.Println(9, lit(ms...), lit())
}
