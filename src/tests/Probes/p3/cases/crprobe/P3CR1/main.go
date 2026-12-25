package main

import "fmt"

type Arr [3]int

type ArrPtr *[3]int

type AliasArr = [3]int

type pt struct{ x, y int }

func keys[P ~*[3]int](p P) (s int) {
	for i := range p {
		s += i
	}
	return
}

func vals[P ~*[3]int](p P) (s int) {
	for _, v := range p {
		s += v
	}
	return
}

func both[P ~*[3]int](p P) (s int) {
	for i, v := range p {
		s += i * v
	}
	return
}

func count[P ~*[3]int](p P) (n int) {
	for range p {
		n++
	}
	return
}

func exactBoth[P *[3]int](p P) (s int) {
	for i, v := range p {
		s += i*10 + v
	}
	return
}

func exactMutate[P *[3]int](p P) (s int) {
	for i, v := range p {
		if i == 0 {
			(*p)[2] = 50
		}
		s += v
	}
	return
}

func mutate[P ~*[3]int](p P) (s int) {
	for i, v := range p {
		if i == 0 {
			(*p)[2] = 100
		}
		s += v
	}
	return
}

func namedArr[P ~*Arr](p P) (s int) {
	for _, v := range p {
		s += v
	}
	return
}

func aliasArr[P ~*AliasArr](p P) (s int) {
	for i, v := range p {
		s += i + v
	}
	return
}

func elem[T any, P ~*[2]T](p P) (out []T) {
	for _, v := range p {
		out = append(out, v)
	}
	return
}

func structs[P ~*[2]pt](p P) (s int) {
	for _, e := range p {
		s += e.x + e.y
	}
	return
}

func grid[P ~*[2][2]int](p P) (s int) {
	for i, row := range p {
		for j, v := range row {
			s += i*j + v
		}
	}
	return
}

func assign[P ~*[3]int](p P) (int, int) {
	var i, v int
	for i, v = range p {
	}
	return i, v
}

func labeled[P ~*[3]int](p P) (s int) {
outer:
	for i := range p {
		for _, v := range p {
			if v == 2 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			s += v
		}
	}
	return
}

func closures[P ~*[3]int](p P) (s int) {
	var fs []func() int
	for i, v := range p {
		fs = append(fs, func() int { return i * v })
	}
	for _, f := range fs {
		s += f()
	}
	return
}

func nilVals[P ~*[3]int](p P) (r string) {
	defer func() {
		if recover() != nil {
			r = "panic"
		}
	}()
	for _, v := range p {
		_ = v
	}
	return "no panic"
}

func nilExact[P *[3]int](p P) (r string) {
	defer func() {
		if recover() != nil {
			r = "panic"
		}
	}()
	n := 0
	for range p {
		n++
	}
	for _, v := range p {
		_ = v
	}
	return "no panic"
}

type holder[P ~*[3]int] struct{ p P }

func (h holder[P]) sum() (s int) {
	for _, v := range h.p {
		s += v
	}
	return
}

func (h *holder[P]) sumPtr() (s int) {
	for i, v := range h.p {
		s += i + v
	}
	return
}

type exact[P *[3]int] struct{ p P }

func (h exact[P]) sum() (s int) {
	for _, v := range h.p {
		s += v
	}
	return
}

func get[P ~*[3]int](p P) P { return p }

func viaCall[P ~*[3]int](p P) (s int) {
	for _, v := range get(p) {
		s += v
	}
	return
}

func viaConv[P ~*[3]int](q *[3]int) (s int) {
	for _, v := range P(q) {
		s += v
	}
	return
}

func viaSlice[P ~*[3]int](ps []P) (s int) {
	for _, v := range ps[0] {
		s += v
	}
	return
}

func viaLocal[P ~*[3]int](p P) (s int) {
	q := p
	for _, v := range q {
		s += v
	}
	return
}

func chain[Q ~*[3]int](q Q) int { return vals(q) + both(q) }

func namedExact[P ArrPtr](p P) (s int) {
	for _, v := range p {
		s += v
	}
	return
}

func deferred[P ~*[3]int](p P) (s int) {
	defer func() {
		for _, v := range p {
			s += v
		}
	}()
	return 1
}

func main() {
	a := [3]int{1, 2, 3}
	fmt.Println(keys(&a), vals(&a), both(&a), count(&a), keys(ArrPtr(&a)), vals(ArrPtr(&a)))
	b := [3]int{1, 2, 3}
	c := [3]int{1, 2, 3}
	fmt.Println(exactBoth(&a), exactMutate(&b), b[2], mutate(&c), c[2], mutate(ArrPtr(&a)), a[2])
	na := Arr{4, 5, 6}
	fmt.Println(namedArr(&na), aliasArr(&a), elem(&[2]string{"x", "y"}), structs(&[2]pt{{1, 2}, {3, 4}}), grid(&[2][2]int{{1, 2}, {3, 4}}))
	d := [3]int{7, 2, 9}
	i, v := assign(&d)
	fmt.Println(i, v, labeled(&d), closures(&d), nilVals[*[3]int](nil), nilVals(&d), nilExact[*[3]int](nil), keys[ArrPtr](nil))
	h := holder[*[3]int]{&d}
	hn := holder[ArrPtr]{&d}
	fmt.Println(h.sum(), h.sumPtr(), hn.sum(), hn.sumPtr(), exact[*[3]int]{&d}.sum())
	fmt.Println(viaCall(&d), viaConv[ArrPtr](&d), viaSlice([]*[3]int{&d}), viaLocal(ArrPtr(&d)), chain(&d), namedExact(ArrPtr(&d)), deferred(&d))
}
