package main

import (
	"cmp"
	"fmt"
	"strings"
	"time"
)

type label string

func (l label) String() string { return "label(" + string(l) + ")" }

// V1: an imported interface constraint on a method whose name a package func takes (suffix form).
type box[T fmt.Stringer] struct{ v T }

func (b box[T]) Show() string { return "box:" + b.v.String() }

func Show(s string) string { return "fn:" + s }

// V2: a pointer receiver, same constraint.
func (b *box[T]) Reset(v T) { b.v = v }

func Reset() string { return "reset" }

// V3: an imported type-set constraint (cmp.Ordered).
type pair[T cmp.Ordered] struct{ a, b T }

func (p pair[T]) Max() T { return max(p.a, p.b) }

func Max(a, b int) int { return max(a, b) }

// V4: a union naming an imported type.
type span[T interface{ ~int32 | time.Duration }] struct{ v T }

func (s span[T]) Twice() T { return s.v * 2 }

func Twice(n int) int { return n * 2 }

// V5: an inline interface embedding an imported interface.
type keyed[T interface {
	fmt.Stringer
	comparable
}] struct{ v T }

func (k keyed[T]) Same(o T) bool { return k.v == o }

func Same() bool { return true }

// V6: an inline constraint whose method signature names an imported type.
type joiner[T interface{ Join(sb *strings.Builder) }] struct{ v T }

func (j joiner[T]) Build() string {
	var sb strings.Builder
	j.v.Join(&sb)
	return sb.String()
}

func Build() string { return "build" }

type part string

func (p part) Join(sb *strings.Builder) { sb.WriteString("<" + string(p) + ">") }

func main() {
	b := box[label]{v: "a"}
	fmt.Println(b.Show(), Show("x"))
	b.Reset("b")
	fmt.Println(b.Show(), Reset())

	fmt.Println(pair[int]{3, 7}.Max(), pair[string]{"q", "p"}.Max(), Max(1, 2))

	fmt.Println(span[time.Duration]{time.Second}.Twice(), span[int32]{21}.Twice(), Twice(4))

	k := keyed[label]{v: "k"}
	fmt.Println(k.Same("k"), k.Same("j"), Same())

	fmt.Println(joiner[part]{"p"}.Build(), Build())
}
