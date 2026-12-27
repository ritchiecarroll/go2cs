package main

import "fmt"

// An assignment of several values, one of them a variable that the same assignment writes: every value is read before the
// first store, so the one taken from that variable is a copy.

type triple interface{ ~[3]int }

type trio [3]int

type tray[P triple] struct {
	v P
	n int
}

type bunch[E any] struct {
	a [3]E
	n int
}

func sameLoop[P triple](s []P, y P) (r P) {
	for _, q := range s {
		o := at([]P{y}, 0)
		o, q = q, o
		r = q
	}
	return
}

func sameLine[P triple](q, y P) (r P) {
	o := at([]P{y}, 0)
	o, q = q, o
	r = q
	return
}

func sameRet[P triple](q P, mk func() P) P {
	o := mk()
	o, q = q, o
	return q
}

func sameRetOther[P triple](q P, mk func() P) P {
	o := mk()
	q, o = o, q
	return q
}

func sameThree[P triple](q P, mk func() P) (P, P) {
	o := mk()
	t := mk()
	o, t, q = q, o, t
	return q, t
}

func sameFromVar[P triple](q, y P) P {
	o := y
	o, q = q, o
	return q
}

func sameElem[P triple](s []P, mk func() P) []P {
	o := mk()
	o, s[0] = s[0], o
	return s
}

func sameRotate[P triple](s []P) P {
	prev := s[len(s)-1]
	for i := range s {
		prev, s[i] = s[i], prev
	}
	return s[0]
}

func sameStrukt[E any](q bunch[E], mk func() bunch[E]) bunch[E] {
	o := mk()
	o, q = q, o
	return q
}

func sameRaw[E any](q [3]E, mk func() [3]E) [3]E {
	o := mk()
	o, q = q, o
	return q
}

func samePlainT[T any](q T, mk func() T) T {
	o := mk()
	o, q = q, o
	return q
}

func sameRedeclare[P triple](q P, mk func() P) (P, P) {
	a, q := q, mk()
	return a, q
}

func sameRedeclareIn[P triple](q P, mk func() P) (r []P) {
	w := mk()
	{
		r = append(r, w)
	}
	a, w := q, mk()
	b, w := w, a
	r = append(r, a, b, w)
	return
}

func sameDefineBoth[P triple](q P, mk func() P) (P, P) {
	w := mk()
	a, w := w, q
	return a, w
}

func sameBoxed[P triple](q P, mk func() P) (any, P) {
	var i any
	o := mk()
	o, i = q, o
	return i, o
}

func sameBoxedLast[P triple](q P, mk func() P) any {
	var i any
	o := mk()
	o, i = q, o
	return i
}

func sameElemFirst[P triple](q P, mk func() P) P {
	o := mk()
	o[0], q = 9, o
	return q
}

func sameHolder[P triple](q tray[P], mk func() P) tray[P] {
	o := tray[P]{v: mk(), n: 7}
	o, q = q, o
	return q
}

func sameHolderField[P triple](q tray[P], mk func() P) P {
	o := mk()
	o, q.v = q.v, o
	return q.v
}

func sameParen[P triple](q P, mk func() P) P {
	o := mk()
	(o), q = q, (o)
	return q
}

func sameSelf[P triple](q P) P {
	q = q
	return q
}

func sameLoopVar[P triple](s []P) (r []P) {
	for i, o := 0, s[0]; i < 2; i++ {
		var q P
		o, q = s[1], o
		r = append(r, q)
	}
	return
}

func sameInLiteral[P triple](q P, mk func() P) P {
	f := func(q P) P {
		o := mk()
		o, q = q, o
		return q
	}
	return f(q)
}

func sameInSwitch[P triple](v any, q P) P {
	switch o := v.(type) {
	case P:
		o, q = q, o
		return q
	}
	return q
}

func sameAll[P triple](x, y, z P) {
	n := 1
	mk := func() P {
		n++
		made := y
		made[1] = n
		return made
	}
	fmt.Println("in a loop:", sameLoop([]P{x, z}, y))
	fmt.Println("in a line:", sameLine(x, y))
	fmt.Println("returned:", sameRet(x, mk), sameRetOther(x, mk))
	fmt.Println(sameThree(x, mk))
	fmt.Println("from a variable:", sameFromVar(x, y))
	fmt.Println("an element:", sameElem([]P{x, z}, mk), sameRotate([]P{x, y, z}))
	fmt.Println("any type:", samePlainT(x, mk))
	fmt.Println(sameRedeclare(x, mk))
	fmt.Println("one variable declared:", sameRedeclareIn(x, mk))
	fmt.Println(sameDefineBoth(x, mk))
	fmt.Println(sameBoxed(x, mk))
	fmt.Println("boxed:", sameBoxedLast(x, mk))
	fmt.Println("an element first:", sameElemFirst(x, mk))
	fmt.Println("in a struct:", sameHolder(tray[P]{v: x, n: 1}, mk), sameHolderField(tray[P]{v: x, n: 1}, mk))
	fmt.Println("in parentheses:", sameParen(x, mk))
	fmt.Println("itself:", sameSelf(x))
	fmt.Println("a loop's variable:", sameLoopVar([]P{x, y}))
	fmt.Println("in a function literal:", sameInLiteral(x, mk))
	fmt.Println("in a type switch:", sameInSwitch(y, x))
	fmt.Println("the arguments:", x, y, z)
}

func sameAssignment() {
	sameAll([3]int{1}, [3]int{2}, [3]int{3})
	sameAll(trio{1}, trio{2}, trio{3})
	fmt.Println("a generic struct:", sameStrukt(bunch[int]{n: 1}, func() bunch[int] { return bunch[int]{n: 2} }))
	fmt.Println("an array of a type parameter:", sameRaw([3]int{1}, func() [3]int { return [3]int{2} }))
}
