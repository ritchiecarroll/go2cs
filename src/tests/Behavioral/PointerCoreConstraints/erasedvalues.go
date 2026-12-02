package main

import "fmt"

// A P value under an erased pointer constraint is the pointer itself, wherever a pointer is wanted: converted from a
// *T parameter, compared, boxed into an interface and asserted back, passed to an inferred call from a local, and
// passed on with explicit type arguments from a closure.

type cell struct{ v int }

func conv[T any, P interface{ *T }](v *T) P {
	q := P(v)
	return q
}

func setVia[P *T, T any](p P, v T) { *p = v }

func sameAndBox[T any, P interface{ *T }](v, w *T) (bool, bool, bool, bool) {
	q := P(v)
	r := P(v)
	other := P(w)
	var x any = q
	back := x.(P)
	return q == r, q == other, x != nil, back == q
}

func viaLocal[P *T, T any](v *T, n T) {
	p := P(v)
	setVia(p, n)
}

func countDown[T any, P interface{ *T }](n int, p P) P {
	if n == 0 {
		return p
	}
	f := func() P { return countDown[T, P](n-1, p) }
	return f()
}

// The methodless term spelled through a generic alias erases like [P *T].
type ptrTo[T any] = *T

func storeVia[T any, P ptrTo[T]](p P, v T) { *p = v }

func erasedValues() {
	c := cell{v: 1}
	q := conv[cell](&c)
	q.v = 2
	fmt.Println(c.v, q == &c)

	d := cell{v: 3}
	fmt.Println(sameAndBox[cell](&c, &d))

	viaLocal(&c, cell{v: 7})
	fmt.Println(c)

	fmt.Println(countDown[cell](3, &d) == &d, *countDown[cell](0, &d))
	storeVia(&d, cell{v: 11})
	fmt.Println(d)
}
