package main

import "fmt"

type cell struct {
	x  int
	in [2]int
}

type Ep struct{ e int }

func (e *Ep) Bump() { e.e++ }

type Elp struct {
	*Ep
	n int
}

func sameG[P *[2][3]int](p P) P { return p }

type holdG[P *[2][3]int] struct{ p P }

// an element address two levels deep, the erased P reached by another route
func addrRoutesE[P *[2][3]int](ps []P, pp *P, m map[string]P, h holdG[P], p P) int {
	a := &ps[0][1][2]
	*a += 1
	b := &(*pp)[1][1]
	*b += 2
	c := &sameG(p)[1][0]
	*c += 3
	d := &m["a"][0][2]
	*d += 4
	e := &h.p[0][1]
	*e += 5
	q := p
	f := &q[0][0]
	*f += 6
	return *a + *b + *c + *d + *e + *f
}

func addrRoutesT[P ~*[2][3]int](ps []P, pp *P, m map[string]P, p P) int {
	a := &ps[0][1][2]
	*a += 1
	b := &(*pp)[1][1]
	*b += 2
	d := &m["a"][0][2]
	*d += 4
	q := p
	f := &q[0][0]
	*f += 6
	return *a + *b + *d + *f
}

func addrCellE[P *[2]cell](ps []P, pp *P) int {
	a := &ps[0][1].in[0]
	*a += 1
	b := &(*pp)[0].in[1]
	*b += 2
	c := &ps[0][1].x
	*c += 3
	return *a + *b + *c
}

// one level by another route (the earlier fold's form)
func addrOneE[P *[3]int](ps []P, pp *P) int {
	a := &ps[0][1]
	*a += 1
	b := &(*pp)[2]
	*b += 2
	return *a + *b
}

// an element that embeds a pointer
func embedE[P *[2]Elp](p P, ps []P) int {
	a := &p[1].e
	*a += 1
	p[0].Bump()
	f := p[1].Bump
	f()
	b := &ps[0][1].e
	*b += 10
	ps[0][0].Bump()
	return *a + p[0].e + *b
}

func embedT[P ~*[2]Elp](p P, ps []P) int {
	a := &p[1].e
	*a += 1
	p[0].Bump()
	f := p[1].Bump
	f()
	b := &ps[0][1].e
	*b += 10
	ps[0][0].Bump()
	return *a + p[0].e + *b
}

// other operations on an erased P reached by another route
func otherLen[P *[3]int](ps []P, pp *P) int { return len(ps[0]) + cap(*pp) }

func otherRange[P *[3]int](ps []P, pp *P) int {
	n := 0
	for i, v := range ps[0] {
		n += i * v
	}
	for i := range *pp {
		n += i
	}
	return n
}

func otherDeref[P *[3]int](ps []P, pp *P) int {
	a := *ps[0]
	a[0] = 99
	*ps[0] = [3]int{7, 8, 9}
	(**pp)[1] = 5
	return a[0] + ps[0][0]
}

func otherNil[P *[3]int](ps []P, pp *P) bool { return ps[0] != nil && *pp != nil && ps[0] == *pp }

func otherAssert[P *[3]int](p P) int {
	var i any = p
	i.(P)[1] = 77
	return i.(P)[1]
}

func otherSwitch[P *[3]int](p P) int {
	var i any = p
	switch q := i.(type) {
	case P:
		q[2] = 78
		return q[2]
	}
	return 0
}

func main() {
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	pg := &g
	fmt.Println("addrE", addrRoutesE([]*[2][3]int{&g}, &pg, map[string]*[2][3]int{"a": &g}, holdG[*[2][3]int]{&g}, &g), g)
	fmt.Println("addrT", addrRoutesT([]*[2][3]int{&g}, &pg, map[string]*[2][3]int{"a": &g}, &g), g)
	c := [2]cell{{x: 1}, {x: 3}}
	pc := &c
	fmt.Println("cellE", addrCellE([]*[2]cell{&c}, &pc), c)
	x := [3]int{1, 2, 3}
	px := &x
	fmt.Println("oneE", addrOneE([]*[3]int{&x}, &px), x)
	e := [2]Elp{{Ep: &Ep{1}}, {Ep: &Ep{5}}}
	fmt.Println("embedE", embedE(&e, []*[2]Elp{&e}), e[0].e, e[1].e)
	fmt.Println("embedT", embedT(&e, []*[2]Elp{&e}), e[0].e, e[1].e)
	fmt.Println("len", otherLen([]*[3]int{&x}, &px))
	fmt.Println("range", otherRange([]*[3]int{&x}, &px))
	fmt.Println("deref", otherDeref([]*[3]int{&x}, &px), x)
	fmt.Println("nil", otherNil([]*[3]int{&x}, &px))
	fmt.Println("assert", otherAssert(&x), x)
	fmt.Println("switch", otherSwitch(&x), x)
}
