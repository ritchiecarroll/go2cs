// FuncResultShapes: a generic function takes a func that returns its type parameter, the constraint has a method and the
// type argument is a pointer. The func may have any parameters and any other results.
package main

import (
	"errors"
	"fmt"

	"go2cs/FuncResultShapes/lib"
)

type Backend interface{ Name() string }

type Local struct{ N string }

func (l *Local) Name() string { return "local " + l.N }

type Other struct{ N int }

func (o *Other) Name() string { return fmt.Sprint("other ", o.N) }

type Val struct{ N int }

func (v Val) Name() string { return fmt.Sprint("val ", v.N) }

type factory struct{ prefix string }

func (f factory) Make(n string) *Local { return &Local{f.prefix + n} }

func Create(n string) *Local { return &Local{n} }

func Next(l *Local) *Local { return &Local{l.N + "+"} }

func show(b Backend) { fmt.Printf("%T %s\n", b, b.Name()) }

// The func's parameters.

func one[B Backend](f func(n string) B) Backend { return f("one") }

func three[B Backend](f func(n string, k int, m map[string]int) B) Backend { return f("three", 2, nil) }

func nine[B Backend](f func(a, b, c, d, e, g, h, i, j int) B) Backend {
	return f(1, 2, 3, 4, 5, 6, 7, 8, 9)
}

func variadic[B Backend](f func(n ...string) B) Backend { return f("a", "b") }

func fixedAndVariadic[B Backend](f func(p string, n ...int) (B, error)) Backend {
	b, _ := f("p", 1, 2)
	return b
}

func pointer[B Backend](f func(n *int) B) Backend { return f(new(int)) }

func callback[B Backend](f func(g func(int) string) B) Backend {
	return f(func(i int) string { return fmt.Sprint(i) })
}

func typed[C any, B Backend](c C, f func(c C) B) Backend { return f(c) }

func inside[C any, B Backend](c []C, f func(c []C, m map[string]C) B) Backend { return f(c, nil) }

func typedError[C any, B Backend](c C, f func(c C) (B, error)) (Backend, error) { return f(c) }

// The func's results.

func withError[B Backend](f func(n string, k int) (B, error)) (Backend, error) { return f("err", 2) }

func withBool[B Backend](f func(n string) (B, bool)) (Backend, bool) { return f("bool") }

func plainBool[B Backend](f func() (B, bool)) (Backend, bool) { return f() }

func second[B Backend](f func() (int, B)) (int, Backend) { return f() }

func errorFirst[B Backend](f func(n string) (error, B)) (error, Backend) { return f("last") }

func triple[B Backend](f func() (B, int, error)) (Backend, int, error) { return f() }

func twice[B Backend](f func(n string) (B, B)) (Backend, Backend) { return f("twice") }

func both[A, B Backend](f func(n string) (A, int, B)) (Backend, int, Backend) { return f("both") }

func mixed[A, B Backend](f func() (A, B)) (Backend, Backend) { return f() }

// The func takes the type parameter too.

func through[B Backend](f func(b B) B, b B) Backend { return f(b) }

func throughError[B Backend](f func(b B) (B, error), b B) Backend {
	r, _ := f(b)
	return r
}

func throughSecond[B Backend](f func(b B) (int, B), b B) Backend {
	_, r := f(b)
	return r
}

// The function that takes the func.

func isNil[B Backend](f func(n string) B) bool { return f == nil }

func isNilVariadic[B Backend](f func(n ...string) (B, error)) bool { return f == nil }

func later[B Backend](f func(n string) B) func(n string) Backend {
	return func(n string) Backend { return f(n) }
}

func each[B Backend](fs ...func(n string) B) {
	for _, f := range fs {
		show(f("each"))
	}
}

func twoFuncs[A, B Backend](f func(n string) A, g func(n string) B) {
	show(f("first"))
	show(g("second"))
}

func same[B Backend](f func(n string) B) B { return f("same") }

type maker[B Backend] func(n string) B

func named[B Backend](f maker[B]) Backend { return f("named") }

func parameters() {
	show(one(Create))
	show(one(func(n string) *Local { return &Local{n + "!"} }))
	show(one(func(n string) Val { return Val{len(n)} }))
	show(one(factory{"m"}.Make))
	show(three(func(n string, k int, m map[string]int) *Local { return &Local{fmt.Sprint(n, k, m == nil)} }))
	show(nine(func(a, b, c, d, e, g, h, i, j int) *Local { return &Local{fmt.Sprint(a+b+c+d+e+g+h+i, j)} }))
	show(variadic(func(n ...string) *Local { return &Local{fmt.Sprint(n)} }))
	show(fixedAndVariadic(func(p string, n ...int) (*Local, error) { return &Local{fmt.Sprint(p, n)}, nil }))
	show(pointer(func(n *int) *Local { *n = 5; return &Local{fmt.Sprint(*n)} }))
	show(callback(func(g func(int) string) *Local { return &Local{g(7)} }))
	show(typed("typed", Create))
	show(inside([]int{1}, func(c []int, m map[string]int) *Local { return &Local{fmt.Sprint(c, m == nil)} }))
	b, err := typedError("open", func(n string) (*Local, error) { return &Local{n}, errors.New("e") })
	show(b)
	fmt.Println(err)
	b, err = typedError[*int, *Local](nil, func(n *int) (*Local, error) { return &Local{fmt.Sprint(n == nil)}, nil })
	show(b)
	fmt.Println(err)
}

func results() {
	b, err := withError(func(n string, k int) (*Local, error) { return &Local{fmt.Sprint(n, k)}, errors.New("e") })
	show(b)
	fmt.Println(err)
	b, ok := withBool(func(n string) (*Local, bool) { return &Local{n}, true })
	show(b)
	fmt.Println(ok)
	b, ok = plainBool(func() (*Local, bool) { return &Local{"plain"}, true })
	show(b)
	fmt.Println(ok)
	i, b := second(func() (int, *Local) { return 3, &Local{"second"} })
	show(b)
	fmt.Println(i)
	err, b = errorFirst(func(n string) (error, *Local) { return nil, &Local{n} })
	show(b)
	fmt.Println(err)
	b, i, err = triple(func() (*Local, int, error) { return &Local{"triple"}, 4, nil })
	show(b)
	fmt.Println(i, err)
	b, c := twice(func(n string) (*Local, *Local) { return &Local{n}, &Local{n + "2"} })
	show(b)
	show(c)
	b, i, c = both(func(n string) (*Local, int, *Other) { return &Local{n}, 7, &Other{len(n)} })
	show(b)
	fmt.Println(i)
	show(c)
	b, c = mixed(func() (Val, *Other) { return Val{1}, &Other{2} })
	show(b)
	show(c)
	one(func(n string) *Local { return nil })
}

func takesAndReturns() {
	show(through(Next, &Local{"a"}))
	show(through(func(l *Local) *Local { return &Local{l.N + "!"} }, &Local{"a"}))
	show(throughError(func(l *Local) (*Local, error) { return Next(l), nil }, &Local{"b"}))
	show(throughError(func(l *Local) (r *Local, err error) {
		defer func() { err = nil }()
		r = l
		return
	}, &Local{"c"}))
	show(throughSecond(func(l *Local) (int, *Local) {
		if l.N == "" {
			return 0, nil
		}
		return 1, Next(l)
	}, &Local{"d"}))
}

func functions() {
	var none func(string) *Local
	fmt.Println(isNil(none), isNil[*Local](nil), isNil(Create), isNilVariadic[*Local](nil))
	show(later(Create)("later"))
	show(later[*Local](Create)("written"))
	value := one[*Local]
	show(value(Create))
	each(Create, Create)
	twoFuncs(Create, func(n string) *Other { return &Other{len(n)} })
	show(same(Create))
	fmt.Println(same(Create).N)
	show(named[*Local](Create))
	calls := 0
	pick := func() func(string) *Local { calls++; return Create }
	show(one(pick()))
	fmt.Println(calls)
}

func otherPackage() {
	b, err := lib.Make("lib", func(n string) (*Local, error) { return &Local{n}, nil })
	show(b)
	fmt.Println(err)
	show(lib.Named(func(n string, k int) (*Local, error) { return &Local{fmt.Sprint(n, k)}, nil }))
	show(lib.Spread(func(p string, n ...int) *Local { return &Local{fmt.Sprint(p, n)} }))
}

func main() {
	_, _ = any(Other{}), any(Val{})
	parameters()
	results()
	takesAndReturns()
	functions()
	otherPackage()
}
