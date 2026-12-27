// A slice, map, func or pointer that a generic function builds of its pointer type argument is Go's own type: an
// assertion, a type switch, reflect and %T find it, inside the function and outside it.
package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"PointerArgumentContainers/lib"
)

type namer interface{ Name() string }
type p struct{ N string }

func (x *p) Name() string    { return x.N }
func (x *p) String() string  { return x.N }
func (x *p) Equal(y *p) bool { return x.N == y.N }
func (x *p) Less(y *p) bool  { return x.N < y.N }

type equaler[T any] interface{ Equal(T) bool }
type lister[T any] []T
type pairs[K comparable, T any] map[K]T
type anyBox struct{ A any }

func list[T namer](x T) any {
	fmt.Println(x.Name())
	return []T{x}
}

func eq[T equaler[T]](x T) any                       { _ = x.Equal(x); return []T{x} }
func eqPtr[T equaler[T]](x T) any                    { _ = x.Equal(x); return &x }
func eqInline[T interface{ Equal(T) bool }](x T) any { _ = x.Equal(x); return []T{x} }
func less[T interface{ Less(T) bool }](a, b T) any {
	if b.Less(a) {
		a, b = b, a
	}
	return [2]T{a, b}
}
func inline[T interface{ Name() string }](x T) any { _ = x.Name(); return []T{x} }
func stringer[T fmt.Stringer](x T) any             { _ = x.String(); return []T{x} }
func sliceElem[S ~[]E, E namer](s S) any           { _ = s[0].Name(); return []E(s[:1]) }
func generic[T namer](x T) any                     { _ = x.Name(); return lister[T]{x} }
func genMap[T namer](x T) any                      { return pairs[string, T]{x.Name(): x} }
func newT[T namer](x T) any                        { _ = x.Name(); return new(T) }
func typeOf[T namer](x T) any                      { _ = x.Name(); return reflect.TypeOf((*T)(nil)).Elem() }
func variadic[T namer](xs ...T) any                { _ = xs[0].Name(); return xs }
func field[T namer](x T) any                       { _ = x.Name(); return anyBox{[]T{x}}.A }
func assign[T namer](x T) any                      { var a any; _ = x.Name(); xs := []T{x}; a = xs; return a }
func index[T namer](x T) any {
	m := map[string]any{}
	xs := []T{x}
	m[x.Name()] = xs
	return m[x.Name()]
}
func appended[T namer](x T) any { xs := []T{x}; as := append([]any{}, xs); _ = x.Name(); return as[0] }
func sent[T namer](x T) any     { xs := []T{x}; c := make(chan any, 1); c <- xs; _ = x.Name(); return <-c }
func panicked[T namer](x T) (r any) {
	defer func() { r = recover() }()
	xs := []T{x}
	_ = x.Name()
	panic(xs)
}
func closure[T namer](x T) any         { f := func() any { return []T{x} }; _ = x.Name(); return f() }
func wrap[E any](x E) any              { return []E{x} }
func wrapPtr[E any](x E) any           { return &x }
func hands[T namer](x T) any           { _ = x.Name(); return wrap(x) }
func handsPtr[T namer](x T) any        { _ = x.Name(); return wrapPtr(x) }
func handsDeep[T namer](x T) any       { return handsPtr(x) }
func chans[T namer](x T) any           { _ = x.Name(); return (<-chan T)(nil) }
func compare[T namer](x T, a any) bool { _ = x.Name(); return a == any([1]T{x}) }
func typeSwitch[T namer](x T, a any) string {
	switch a.(type) {
	case func(T):
		return "func"
	case map[string][]T:
		return "map"
	case *T:
		return "ptr" + x.Name()
	}
	return "none"
}
func reads[R io.Reader](r R) any { b := make([]byte, 1); r.Read(b); return []R{r} }
func reflected[T namer](x T) any { _ = x.Name(); return reflect.ValueOf(&x).Elem().Type() }
func mine[T namer](a any) (string, bool) {
	t, ok := a.(T)
	if !ok {
		return "", false
	}
	return t.Name(), true
}
func varOf[T namer](a any) (n int, ok bool) {
	var xs []T
	xs, ok = a.([]T)
	for _, x := range xs {
		n += len(x.Name())
	}
	return
}

type failure interface {
	error
	Code() int
}
type apiError struct{ c int }

func (a *apiError) Error() string { return fmt.Sprint("api ", a.c) }
func (a *apiError) Code() int     { return a.c }

func find[E failure](like E, err error) string {
	e := like
	if errors.As(err, &e) {
		return e.Error()
	}
	return like.Error()
}

type holds struct{}

func (holds) Out() *p { return nil }

func is[W any](name string, a any) { _, ok := a.(W); fmt.Printf("%s %v %T\n", name, ok, a) }

func main() {
	x := &p{"xx"}
	ps, ok := list(x).([]*p)
	fmt.Println(len(ps), ok)
	is[[]*p]("eq", eq(x))
	is[**p]("eqPtr", eqPtr(x))
	is[[]*p]("eqInline", eqInline(x))
	is[[2]*p]("less", less(x, x))
	is[[]*p]("inline", inline(x))
	is[[]*p]("stringer", stringer(x))
	is[[]*p]("sliceElem", sliceElem(lister[*p]{x}))
	is[lister[*p]]("generic", generic(x))
	is[pairs[string, *p]]("genMap", genMap(x))
	is[**p]("new", newT(x))
	fmt.Println("typeOf", typeOf(x), typeOf(x) == reflect.TypeOf(x))
	is[[]*p]("variadic", variadic(x, x))
	is[[]*p]("field", field(x))
	is[[]*p]("assign", assign(x))
	is[[]*p]("index", index(x))
	is[[]*p]("appended", appended(x))
	is[[]*p]("sent", sent(x))
	is[[]*p]("panicked", panicked(x))
	is[[]*p]("closure", closure(x))
	is[[]*p]("hands", hands(x))
	is[**p]("handsPtr", handsPtr(x))
	is[**p]("handsDeep", handsDeep(x))
	is[<-chan *p]("chans", chans(x))
	fmt.Println("compare", compare(x, [1]*p{x}), compare(x, [1]*p{{"y"}}))
	fmt.Println(typeSwitch(x, func(*p) {}), typeSwitch(x, map[string][]*p{}), typeSwitch(x, &x), typeSwitch(x, 1))
	is[[]*strings.Reader]("reads", reads(strings.NewReader("ab")))
	fmt.Println("reflected", reflected(x), reflected(x) == reflect.TypeOf(x))
	fmt.Println(mine[*p](x))
	fmt.Println(varOf[*p]([]*p{x, x}))
	is[[]*p]("Uniq", lib.Uniq(x, x, &p{"y"}))
	is[**p]("Hold", lib.Hold(x).([2]any)[1])
	is[func(*p) string]("Func", lib.Func(x))
	fmt.Println(find(&apiError{1}, fmt.Errorf("wrapped: %w", &apiError{7})), find(&apiError{1}, errors.New("other")))
	fmt.Println(lib.Is[*p](holds{}), lib.Which[*p](holds{}), lib.Is[*p](x), lib.Which[*p](x))

	siblings()
}
