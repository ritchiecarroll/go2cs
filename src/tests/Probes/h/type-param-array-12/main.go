package main

import "fmt"

type holder[B ~[3]int] struct {
	n   int
	row B
}

type box[T any] struct {
	v T
	n int
}

type nest[B ~[3]int] struct{ h holder[B] }

func swap[B ~[3]int](h, k holder[B], v int) string {
	s := h.row[:]
	h, k = k, h
	s[2] = v
	return fmt.Sprint(h, k)
}

func swapElems[B ~[3]int](hs []holder[B], v int) string {
	s := hs[0].row[:]
	hs[0], hs[1] = hs[1], hs[0]
	s[2] = v
	return fmt.Sprint(hs)
}

func rotate[B ~[3]int](a, b, c holder[B]) string {
	a, b, c = b, c, a
	return fmt.Sprint(a, b, c)
}

func swapBox[T any](a, b box[T]) string {
	a, b = b, a
	return fmt.Sprint(a, b)
}

func tuple[B ~[3]int](h, k holder[B], v int) string {
	n := 0
	s := h.row[:]
	h, n = k, 4
	s[2] = v
	return fmt.Sprint(h, k, n)
}

func deref[B ~[3]int](p, q *holder[B], v int) string {
	s := p.row[:]
	*p = *q
	s[2] = v
	return fmt.Sprint(*p, *q)
}

func field[B ~[3]int](x nest[B], k holder[B], v int) string {
	s := x.h.row[:]
	x.h = k
	s[2] = v
	return fmt.Sprint(x, k)
}

func nested[B ~[3]int](x, y nest[B], v int) string {
	s := x.h.row[:]
	x = y
	s[2] = v
	return fmt.Sprint(x, y)
}

func lit[B ~[3]int](h holder[B], r B, v int) string {
	s := h.row[:]
	h = holder[B]{n: 7, row: r}
	s[2] = v
	return fmt.Sprint(h, r)
}

func mapElem[B ~[3]int](m map[string]holder[B], k holder[B]) string {
	m["a"] = k
	k.row[0] = 99
	return fmt.Sprint(m["a"], k)
}

func rng[B ~[3]int](hs []holder[B], v int) string {
	h := hs[0]
	s := h.row[:]
	for _, h = range hs {
	}
	s[2] = v
	return fmt.Sprint(h, hs)
}

func self[B ~[3]int](h holder[B], v int) string {
	s := h.row[:]
	h = h
	s[2] = v
	return fmt.Sprint(h)
}

func boxAssign[T any](a, b box[T]) box[T] {
	a = b
	return a
}

func main() {
	type H = holder[[3]int]
	a := H{1, [3]int{1, 1, 1}}
	b := H{2, [3]int{2, 2, 2}}
	c := H{3, [3]int{3, 3, 3}}
	fmt.Println("swap:", swap(a, b, 10))
	fmt.Println("swap elems:", swapElems([]H{a, b}, 11))
	fmt.Println("rotate:", rotate(a, b, c))
	fmt.Println("swap box:", swapBox(box[[2]int]{[2]int{1, 2}, 1}, box[[2]int]{[2]int{3, 4}, 2}), swapBox(box[int]{1, 1}, box[int]{2, 2}), swapBox(box[string]{"a", 1}, box[string]{"b", 2}))
	fmt.Println("tuple:", tuple(a, b, 12))
	p, q := a, b
	fmt.Println("deref:", deref(&p, &q, 13))
	fmt.Println("field:", field(nest[[3]int]{a}, b, 14))
	fmt.Println("nested:", nested(nest[[3]int]{a}, nest[[3]int]{b}, 15))
	fmt.Println("lit:", lit(a, [3]int{4, 4, 4}, 16))
	fmt.Println("map:", mapElem(map[string]H{}, b))
	fmt.Println("range:", rng([]H{a, b}, 17))
	fmt.Println("self:", self(a, 19))
	fmt.Println("box:", boxAssign(box[int]{1, 1}, box[int]{2, 2}), boxAssign(box[error]{nil, 1}, box[error]{nil, 2}), boxAssign(box[[2]int]{[2]int{1, 2}, 1}, box[[2]int]{[2]int{3, 4}, 2}))
	fmt.Println("originals:", a, b, c)
}
