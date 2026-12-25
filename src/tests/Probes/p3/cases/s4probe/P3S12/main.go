package main

import "fmt"

type cell struct {
	x  int
	in [2]int
}

func same[P *[3]int](p P) P { return p }

type holder[P *[3]int] struct{ p P }

func (h holder[P]) get() int { return h.p[1] }

func (h holder[P]) put(v int) { h.p[1] = v; h.p[2] += v; h.p[0]-- }

func (h *holder[P]) putPtr(q P, v int) { h.p[0] += v; q[2] -= v }

// read, write, += and -- through each route of an erased P
func viaSlice[P *[3]int](ps []P) int {
	ps[0][1] = 50
	ps[0][1] += 2
	ps[0][2]--
	ps[0][0]++
	return ps[0][1] + ps[0][2]
}

func viaPtr[P *[3]int](pp *P) int {
	(*pp)[1] = 60
	(*pp)[1] += 2
	(*pp)[2]--
	return (*pp)[1] + (*pp)[2]
}

func viaCall[P *[3]int](p P) int {
	same(p)[1] = 70
	same(p)[1] += 2
	same(p)[2]--
	return same(p)[1] + same(p)[2]
}

func viaMap[P *[3]int](m map[string]P) int {
	m["a"][1] = 80
	m["a"][1] += 2
	m["a"][2]--
	return m["a"][1] + m["a"][2]
}

func viaLocal[P *[3]int](p P) int {
	q := p
	q[1] = 90
	q[1] += 2
	q[2]--
	var r P = p
	r[0] = 9
	var z P
	z = q
	z[0]++
	return q[1] + q[2] + p[1] + r[0]
}

func viaField[P *[3]int](h holder[P], hp *holder[P]) int {
	h.p[1] = 100
	h.p[1] += 2
	h.p[2]--
	hp.p[0] = 7
	hp.p[0] += 2
	hp.p[0]--
	return h.p[1] + h.p[2] + hp.p[0]
}

func viaArray[P *[3]int](arr [2]P) int {
	arr[1][1] = 110
	arr[1][1] += 2
	arr[1][2]--
	return arr[1][1] + arr[1][2]
}

func viaVariadic[P *[3]int](vs ...P) int {
	vs[0][1] = 120
	vs[0][1] += 2
	vs[0][2]--
	return vs[0][1] + vs[0][2]
}

func viaRange[P *[3]int](ps []P) int {
	n := 0
	for _, q := range ps {
		q[1] = 130
		q[1] += 2
		q[2]--
		n += q[1] + q[2]
	}
	return n
}

func viaChan[P *[3]int](p P) int {
	ch := make(chan P, 3)
	ch <- p
	ch <- p
	ch <- p
	(<-ch)[1] = 140
	(<-ch)[1] += 2
	(<-ch)[2]--
	return p[1] + p[2]
}

func viaLit[P *[3]int](p P) int {
	f := func(q P, v int) int {
		q[1] = v
		q[1] += 2
		q[2]--
		return q[1] + q[2]
	}
	g := func() { p[0] = 150; p[0] += 2; p[0]-- }
	g()
	return f(p, 150)
}

func viaResult[P *[3]int](p P) (r P) {
	r = p
	r[1] = 160
	r[1] += 2
	r[2]--
	return
}

func viaParen[P *[3]int](p P) int {
	(p)[1] = 170
	(p)[1] += 2
	(p)[2]--
	return (p)[1] + p[2]
}

func viaShadow[P *[3]int](p P, ps []P) int {
	p[0] = 1
	{
		p := ps[0]
		p[1] = 180
		p[1] += 2
		p[2]--
	}
	if p := ps[0]; p[1] > 0 {
		p[0] += 4
	}
	return p[0] + p[1]
}

func viaReassign[P *[3]int](p, o P) int {
	p[1] = 200
	p = o
	p[1] = 201
	p[1] += 2
	p[2]--
	return p[1]
}

func viaElem2[P *[2][3]int](ps []P, pp *P) int {
	ps[0][1][2] = 210
	ps[0][1][2] += 2
	(*pp)[0][1]--
	return ps[0][1][2] + (*pp)[0][1]
}

func viaCell[P *[2]cell](ps []P, pp *P) int {
	ps[0][1].x = 5
	ps[0][1].x += 2
	(*pp)[0].in[1]--
	ps[0][0].in[0]++
	return ps[0][1].x + (*pp)[0].in[1] + ps[0][0].in[0]
}

// the same routes with one core pointer type
func tildeRoutes[P ~*[3]int](ps []P, pp *P, m map[string]P, arr [2]P) int {
	ps[0][1] = 220
	ps[0][1] += 2
	(*pp)[2]--
	m["a"][0] += 5
	arr[1][0]--
	q := ps[0]
	q[1]++
	for _, r := range ps {
		r[2] += 3
	}
	f := func(q P) { q[0] *= 2 }
	f(q)
	return ps[0][1] + (*pp)[2] + m["a"][0] + arr[1][0] + q[1]
}

func main() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	px := &x
	fmt.Println("slice", viaSlice([]*[3]int{&x}), x)
	fmt.Println("ptr", viaPtr(&px), x)
	fmt.Println("call", viaCall(&x), x)
	fmt.Println("map", viaMap(map[string]*[3]int{"a": &x}), x)
	fmt.Println("local", viaLocal(&x), x)
	h := holder[*[3]int]{&y}
	fmt.Println("field", viaField(holder[*[3]int]{&x}, &h), x, y)
	fmt.Println("method", h.get(), y)
	h.put(4)
	fmt.Println("method", h.get(), y)
	h.putPtr(&x, 3)
	fmt.Println("method", x, y)
	fmt.Println("array", viaArray([2]*[3]int{&y, &x}), x, y)
	fmt.Println("variadic", viaVariadic(&x, &y), x, y)
	fmt.Println("range", viaRange([]*[3]int{&x, &y}), x, y)
	fmt.Println("chan", viaChan(&x), x)
	fmt.Println("lit", viaLit(&x), x)
	fmt.Println("result", *viaResult(&x), x)
	fmt.Println("paren", viaParen(&x), x)
	fmt.Println("shadow", viaShadow(&x, []*[3]int{&y}), x, y)
	fmt.Println("reassign", viaReassign(&x, &y), x, y)
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	pg := &g
	fmt.Println("elem2", viaElem2([]*[2][3]int{&g}, &pg), g)
	c := [2]cell{{x: 1}, {x: 3}}
	pc := &c
	fmt.Println("cell", viaCell([]*[2]cell{&c}, &pc), c)
	fmt.Println("tilde", tildeRoutes([]*[3]int{&x}, &px, map[string]*[3]int{"a": &y}, [2]*[3]int{&x, &y}), x, y)
}
