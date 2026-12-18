package main

import "fmt"

// A slice expression of an erased P reached other than by its own name slices the array the pointer names, as the
// own name and the tilde form do: a slice element, through a pointer to it, a call result, a map value, a local
// copy, a full slice expression.
func sliceOther[P *[3]int](ps []P, pp *P, m map[string]P) int {
	s := ps[0][:]
	s[0] = 41
	t := (*pp)[1:]
	t[0] = 42
	u := reachSame(ps[0])[2:]
	u[0]++
	v := m["a"][:2]
	v[1] += 10
	q := ps[0]
	w := q[0:1:2]
	w[0]--
	return len(s) + len(t) + len(u) + len(v) + cap(w)
}

func sliceOwn[P *[3]int](p P) int {
	s := p[:]
	s[0] = 43
	return len(s) + len(p[1:])
}

func sliceTildeBoth[P ~*[3]int](p P, ps []P) int {
	s := p[:]
	s[0] = 44
	t := ps[0][1:]
	t[0] = 45
	return len(s) + len(t)
}

// The own name of an erased P converted to its plain pointer type is the pointer, not the array it names.
func convPlain[P *[3]int](p P) int {
	(*[3]int)(p)[1] = 41
	q := (*[3]int)(p)
	q[2] += 5
	return (*[3]int)(p)[1] + len((*[3]int)(p))
}

func convOther[P *[3]int](ps []P) int {
	(*[3]int)(ps[0])[0] = 7
	return (*[3]int)(ps[0])[0]
}

func convSame[P *[3]int](p P) int {
	P(p)[2] = 46
	return P(p)[2]
}

func convTilde[P ~*[3]int](p P) int {
	(*[3]int)(p)[0] = 9
	return (*[3]int)(p)[0]
}

// The address of an erased P is the address of the parameter variable, as a plain pointer parameter's is, so a
// write through it re-points p.
func viaTaken[P *[3]int](p P, o P) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func takenPlain(p *[3]int, o *[3]int) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func takenNested[P *[2][3]int](p P, o P) int {
	pp := &p
	q := &p[1][2]
	*q = 5
	p[0][1] += 2
	(*pp)[0][0]--
	*pp = o
	r := &p[1][2]
	*r = 6
	return p[1][2] + *q
}

func slicedConv() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	z := [3]int{7, 8, 9}
	px := &x
	fmt.Println("slice", sliceOther([]*[3]int{&x}, &px, map[string]*[3]int{"a": &z}), x, z)
	fmt.Println("sliceOwn", sliceOwn(&x), x)
	fmt.Println("sliceTildeBoth", sliceTildeBoth(&x, []*[3]int{&y}), x, y)
	fmt.Println("convPlain", convPlain(&x), x)
	fmt.Println("convOther", convOther([]*[3]int{&y}), y)
	fmt.Println("convSame", convSame(&x), x)
	fmt.Println("convTilde", convTilde(&z), z)
	a := [3]int{1, 2, 3}
	b := [3]int{4, 5, 6}
	fmt.Println("taken", viaTaken(&a, &b), a, b)
	fmt.Println("takenPlain", takenPlain(&a, &b), a, b)
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	h := [2][3]int{{10, 20, 30}, {40, 50, 60}}
	fmt.Println("takenNested", takenNested(&g, &h), g, h)
}
