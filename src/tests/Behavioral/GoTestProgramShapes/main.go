// Small shapes that Go's own test programs use: methods named _, append with no values, a switch without a tag whose label
// is an interface, a type switch on a struct over a type parameter, and go and defer arguments of defined types.
package main

import "fmt"

type quiet struct{ n int }

func (quiet) _()         {}
func (*quiet) _()        {}
func (q quiet) _(n int)  { panic("never called") }
func (q quiet) Len() int { return q.n }

func blank() {
	q := quiet{3}
	_ = q
	_, n := q.Len(), 4
	_ = n
	fmt.Println(q.Len(), n)
}

type words []string

type generic[T any] []T

func same[T any](g generic[T]) generic[T] { return append(g) }

func appends() {
	w := words{"a", "b"}
	x := append(w)
	x[0] = "shared"
	var none words
	fmt.Printf("%v %T %v %v\n", w, append(w), append(none) == nil, len(append(words{})))
	fmt.Println(same(generic[int]{1, 2}), append(append(w), "c"))
}

type truth bool

func labels(i any, j fmt.Stringer) string {
	n := 1

	switch {
	case i:
		return "i"
	case n > 1, any(n == 2):
		return "n"
	case j == nil && n == 1:
		return "nil"
	}

	return "none"
}

func initialized() string {
	switch i := any(true); {
	case i:
		return "true"
	default:
		return "default"
	}
}

func fields[T any](x any) string {
	switch v := x.(type) {
	case T:
		return fmt.Sprint("T ", v)
	case struct{ a, b T }:
		return fmt.Sprint("two ", v.a, v.b)
	}

	_, ok := x.(struct{ f [2]T })
	return fmt.Sprint("other ", ok)
}

// A pointer type declared in a generic function.
func localPointer[T any](v T) int {
	type ptr *int
	n := 3
	var p ptr = &n
	*p++
	return n
}

func main() {
	fmt.Println(localPointer("a"))
	blank()
	appends()
	fmt.Println(labels(true, nil), labels(false, nil), labels(1, nil), labels(truth(true), nil), initialized())
	fmt.Println(fields[int](1), fields[int](struct{ a, b int }{1, 2}), fields[int](struct{ a, b string }{"x", "y"}),
		fields[string](struct{ a, b string }{"x", "y"}), fields[bool](struct{ f [2]bool }{}))
	calls()
}
