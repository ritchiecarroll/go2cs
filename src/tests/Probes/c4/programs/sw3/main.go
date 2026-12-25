package main

import "fmt"

type Arr interface{ ~[3]int }

type D3 [3]int

type H[P Arr] struct {
	v P
	n int
}

func redeclare[P Arr](q P, mk func() P) (P, P) {
	a, q := q, mk()
	return a, q
}

func redeclareIn[P Arr](q P, mk func() P) (r []P) {
	w := mk()
	{
		r = append(r, w)
	}
	a, w := q, mk()
	b, w := w, a
	r = append(r, a, b, w)
	return
}

func defineBoth[P Arr](q P, mk func() P) (P, P) {
	w := mk()
	a, w := w, q
	return a, w
}

func boxed[P Arr](q P, mk func() P) (any, P) {
	var i any
	o := mk()
	o, i = q, o
	return i, o
}

func boxedLast[P Arr](q P, mk func() P) any {
	var i any
	o := mk()
	o, i = q, o
	return i
}

func elemFirst[P Arr](q P, mk func() P) P {
	o := mk()
	o[0], q = 9, o
	return q
}

func elemSelf[P ~[2]any](o P) P {
	o[0] = o
	return o
}

func holder[P Arr](q H[P], mk func() P) H[P] {
	o := H[P]{v: mk(), n: 7}
	o, q = q, o
	return q
}

func holderField[P Arr](q H[P], mk func() P) P {
	o := mk()
	o, q.v = q.v, o
	return q.v
}

func paren[P Arr](q P, mk func() P) P {
	o := mk()
	(o), q = q, (o)
	return q
}

func self[P Arr](q P) P {
	q = q
	return q
}

func loopVar[P Arr](s []P) (r []P) {
	for i, o := 0, s[0]; i < 2; i++ {
		var q P
		o, q = s[1], o
		r = append(r, q)
	}
	return
}

func inLiteral[P Arr](q P, mk func() P) P {
	f := func(q P) P {
		o := mk()
		o, q = q, o
		return q
	}
	return f(q)
}

func inSwitch[P Arr](v any, q P) P {
	switch o := v.(type) {
	case P:
		o, q = q, o
		return q
	}
	return q
}

func three[P Arr](q P, mk func() P) P {
	a, b := mk(), mk()
	a, b, q = q, a, b
	_ = a
	return q
}

func all[P Arr](x, y P) {
	n := 1
	mk := func() P { n++; z := y; z[1] = n; return z }
	fmt.Println(redeclare(x, mk))
	fmt.Println(redeclareIn(x, mk))
	fmt.Println(defineBoth(x, mk))
	fmt.Println(boxed(x, mk))
	fmt.Println(boxedLast(x, mk))
	fmt.Println(elemFirst(x, mk))
	fmt.Println(holder(H[P]{v: x, n: 1}, mk))
	fmt.Println(holderField(H[P]{v: x, n: 1}, mk))
	fmt.Println(paren(x, mk))
	fmt.Println(self(x))
	fmt.Println(loopVar([]P{x, y}))
	fmt.Println(inLiteral(x, mk))
	fmt.Println(inSwitch(y, x))
	fmt.Println(three(x, mk))
	fmt.Println(x, y)
}

func main() {
	all([3]int{1}, [3]int{2})
	all(D3{1}, D3{2})
	r := elemSelf([2]any{1, 2})
	fmt.Println(r[1], r[0].([2]any)[0])
}
