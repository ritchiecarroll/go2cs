// UnneededConstraintFuncResult: a generic function whose type parameter has a method constraint, whose body calls no
// method of it, and whose func parameter returns it. C# gets no constraint clause there, so a pointer is the type argument
// itself: %T, reflection, a type switch and errors.As see *main.APIError, not the constraint's interface.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"go2cs/UnneededConstraintFuncResult/lib"
)

type failure interface{ Error() string }

type keyed[K any] interface{ Key() K }

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api " + a.Msg }

type code int

func (c code) Error() string { return "code" }

// sum has the method set of sized, and neither embeds the other.
type sum interface{ Size() int }

type sized interface{ Size() int }

type digest struct{ n int }

func (d *digest) Size() int { return d.n }

func newDigest() *digest { return &digest{3} }

func typeOf[E failure](f func() E) string {
	var z E
	return fmt.Sprintf("%T %T %T %s", z, &z, []E{f()}, reflect.TypeFor[E]())
}

func has[E failure](f func() E, x any) (n int) {
	if _, ok := x.(E); ok {
		n |= 1
	}
	switch x.(type) {
	case E:
		n |= 2
	}
	var z E
	if errors.As(fmt.Errorf("w: %w", x.(error)), &z) {
		n |= 4
	}
	return
}

func same[E failure](f func() E, x any) bool { return any(f()) == x }

func calls[E failure](f func() E) string { return f().Error() }

func hold[E failure](f func() E) (out []any) {
	xs := []E{f(), f()}
	for _, x := range xs {
		out = append(out, x)
	}
	return append(out, xs, struct{ V E }{f()})
}

func sizeOf[H sum](f func() H) string {
	var z H
	return fmt.Sprintf("%T %s", z, reflect.TypeFor[H]())
}

func pair[E failure, D keyed[E]](f func() E, g func() D) string {
	d := g()
	return fmt.Sprintf("%T %v", d.Key(), reflect.TypeFor[E]())
}

type door struct{ e *APIError }

func (d *door) Key() *APIError { return d.e }

type cdoor struct{ e code }

func (d *cdoor) Key() code { return d.e }

type other struct{}

func (*other) Error() string { return "other" }

func nested[E failure](f func() E) string { return typeOf(f) + "|" + lib.Zero(f) }

func main() {
	a := &APIError{"x"}
	mk := func() *APIError { return a }
	two := func() (*APIError, error) { return a, errors.New("two") }
	fmt.Println(typeOf(mk), typeOf(func() code { return 3 }), typeOf(func() error { return a }))
	fmt.Println(has(mk, a), has(mk, &other{}), has(mk, code(1)))
	fmt.Println(same(mk, a), calls(mk))
	for _, x := range hold(mk) {
		fmt.Printf("%T ", x)
	}
	fmt.Println()
	fmt.Println(sizeOf(newDigest), sizeOf(func() sized { return newDigest() }))
	fmt.Println(pair(mk, func() *door { return &door{a} }), pair(func() code { return 1 }, func() *cdoor { return &cdoor{4} }))
	fmt.Println(lib.Zero(mk), lib.Two(two))
	for _, x := range lib.Arg(4, func(int) (*APIError, error) { return a, nil }) {
		fmt.Printf("%T ", x)
	}
	fmt.Println()
	fmt.Println(nested(mk))
	fv := typeOf[*APIError]
	fmt.Println(fv(mk))
}
