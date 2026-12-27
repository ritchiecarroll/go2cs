// WitnessAnyLiteral: a string literal passed to an any parameter of a method that a generic calls on its type parameter
// through a shape witness. The callee must see Go's string, as it does from every other call.
package main

import "fmt"

type logger interface {
	Logf(f string, a ...any) string
	Take(x any) string
}

type std struct{ n int }

func (s *std) Logf(f string, a ...any) string { s.n++; return fmt.Sprintf(f, a...) }
func (s *std) Take(x any) string              { return fmt.Sprintf("%T %v", x, x) }

func grow[T logger](xs []T, x T) []T {
	fmt.Println(x.Logf("%s %v %T", "lit", 3, "t"))
	fmt.Println(x.Take("lit"), x.Take(4), x.Take(2.5), x.Take('r'), x.Take(nil))
	return append(xs, x)
}

func plain[T logger](x T) { fmt.Println(x.Logf("%s %v", "lit", 1), x.Take("lit")) }

func main() {
	fmt.Println(len(grow(nil, &std{})))
	plain(&std{})
}

type box[T logger] struct{ xs []T }

func (b *box[U]) all() (s string) {
	for _, x := range b.xs {
		s += x.Logf("%v,", "member") + func() string { return x.Take("closure") }()
	}
	return
}

func deferred[T logger](xs []T, x T) []T {
	defer x.Logf("%v", "deferred")
	defer func() { fmt.Println(x.Take("d")) }()
	f := x.Take
	fmt.Println(f("value"))
	return append(xs, x)
}

func init() {
	s := &std{}
	fmt.Println((&box[*std]{[]*std{s}}).all(), len(deferred(nil, s)), s.n)
}
