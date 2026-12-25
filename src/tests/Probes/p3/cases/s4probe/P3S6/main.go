package main

import "fmt"

type cell struct {
	x  int
	in [2]int
}

func (c *cell) inc() { c.x++ }

type arr [3]int
type AP *[3]int

var calls int

func idx() int { calls++; return 1 }

func nestedT[P ~*[2][3]int](p P) int {
	q := &p[1][2]
	*q = 9
	r := &p[0]
	r[1] = 5
	return p[1][2] + p[0][1]
}

func nestedE[P *[2][3]int](p P) int {
	q := &p[1][2]
	*q = 9
	r := &p[0]
	r[1] = 5
	return p[1][2] + p[0][1]
}

func idxOnceT[P ~*[3]int](p P) int {
	q := &p[idx()]
	*q = 8
	return p[1]*100 + calls
}

func idxOnceE[P *[3]int](p P) int {
	q := &p[idx()]
	*q = 8
	return p[1]*100 + calls
}

func derefT[P ~*[3]int](p P) int {
	q := &(*p)[1]
	*q = 6
	return p[1]
}

func derefE[P *[3]int](p P) int {
	q := &(*p)[1]
	*q = 6
	return p[1]
}

func mvalT[P ~*[2]cell](p P) int {
	f := p[0].inc
	f()
	f()
	return p[0].x
}

func mvalE[P *[2]cell](p P) int {
	f := p[0].inc
	f()
	f()
	return p[0].x
}

func innerT[P ~*[2]cell](p P) int {
	q := &p[1].in[0]
	*q = 3
	return p[1].in[0]
}

func innerE[P *[2]cell](p P) int {
	q := &p[1].in[0]
	*q = 3
	return p[1].in[0]
}

func closT[P ~*[3]int](p P) int {
	f := func() *int { return &p[2] }
	*f() = 77
	return p[2]
}

func closE[P *[3]int](p P) int {
	f := func() *int { return &p[2] }
	*f() = 77
	return p[2]
}

func rangeT[P ~*[3]int](p P) int {
	for i := range p {
		q := &p[i]
		*q += 10
	}
	return p[0] + p[2]
}

func rangeE[P *[3]int](p P) int {
	for i := range p {
		q := &p[i]
		*q += 10
	}
	return p[0] + p[2]
}

func namedArrT[P ~*arr](p P) int {
	q := &p[1]
	*q = 4
	return p[1]
}

func nilT[P ~*[3]int](p P) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	q := &p[1]
	*q = 1
	return "no panic"
}

func nilE[P *[3]int](p P) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	q := &p[1]
	*q = 1
	return "no panic"
}

func oobT[P ~*[3]int](p P, i int) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	q := &p[i]
	*q = 1
	return "no panic"
}

func oobE[P *[3]int](p P, i int) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	q := &p[i]
	*q = 1
	return "no panic"
}

func sameT[P ~*[3]int](p P) bool { return &p[1] == &p[1] }

func sameE[P *[3]int](p P) bool { return &p[1] == &p[1] }

func swapT[P ~*[3]int](p P) {
	a, b := &p[0], &p[2]
	*a, *b = *b, *a
}

func swapE[P *[3]int](p P) {
	a, b := &p[0], &p[2]
	*a, *b = *b, *a
}

func retT[P ~*[3]int](p P) *int { return &p[1] }

func retE[P *[3]int](p P) *int { return &p[1] }

func sliceOfT[P ~*[3]int](ps []P) int {
	q := &ps[0][1]
	*q = 12
	return ps[0][1]
}

func sliceOfE[P *[3]int](ps []P) int {
	q := &ps[0][1]
	*q = 12
	return ps[0][1]
}

func getT[P ~*[3]int](p P) P { calls++; return p }

func callResT[P ~*[3]int](p P) int {
	q := &getT(p)[1]
	*q = 13
	return p[1]*100 + calls
}

func getE[P *[3]int](p P) P { calls++; return p }

func callResE[P *[3]int](p P) int {
	q := &getE(p)[1]
	*q = 13
	return p[1]*100 + calls
}

type box[P ~*[3]int] struct{ p P }

func (b box[P]) at() *int { return &b.p[1] }

type boxE[P *[3]int] struct{ p P }

func (b boxE[P]) at() *int { return &b.p[1] }

func main() {
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("nestedT", nestedT(&g), g)
	g = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("nestedE", nestedE(&g), g)
	a := [3]int{1, 2, 3}
	fmt.Println("idxOnceT", idxOnceT(&a), a)
	fmt.Println("idxOnceE", idxOnceE(&a), a)
	fmt.Println("derefT", derefT(&a), a)
	a[1] = 0
	fmt.Println("derefE", derefE(&a), a)
	c := [2]cell{{x: 1}, {x: 3}}
	fmt.Println("mvalT", mvalT(&c), c)
	fmt.Println("mvalE", mvalE(&c), c)
	fmt.Println("innerT", innerT(&c), c)
	c[1].in[0] = 0
	fmt.Println("innerE", innerE(&c), c)
	fmt.Println("closT", closT(&a), a)
	a[2] = 0
	fmt.Println("closE", closE(&a), a)
	fmt.Println("rangeT", rangeT(&a), a)
	fmt.Println("rangeE", rangeE(&a), a)
	var na arr
	fmt.Println("namedArrT", namedArrT(&na), na)
	var ap AP = &a
	a[1] = 0
	fmt.Println("namedPtr", idxOnceT(ap), derefT(ap), a)
	fmt.Println("nilT", nilT[*[3]int](nil))
	fmt.Println("nilE", nilE[*[3]int](nil))
	fmt.Println("oobT", oobT(&a, 3), oobT(&a, -1+calls*0))
	fmt.Println("oobE", oobE(&a, 3))
	fmt.Println("same", sameT(&a), sameE(&a))
	a = [3]int{1, 2, 3}
	swapT(&a)
	fmt.Println("swapT", a)
	swapE(&a)
	fmt.Println("swapE", a)
	*retT(&a) = 21
	fmt.Println("retT", a)
	*retE(&a) = 22
	fmt.Println("retE", a)
	fmt.Println("sliceOfT", sliceOfT([]*[3]int{&a}), a)
	a[1] = 0
	fmt.Println("sliceOfE", sliceOfE([]*[3]int{&a}), a)
	calls = 0
	fmt.Println("callResT", callResT(&a), a)
	fmt.Println("callResE", callResE(&a), a)
	*box[*[3]int]{&a}.at() = 31
	fmt.Println("box", a)
	*boxE[*[3]int]{&a}.at() = 32
	fmt.Println("boxE", a)
}
