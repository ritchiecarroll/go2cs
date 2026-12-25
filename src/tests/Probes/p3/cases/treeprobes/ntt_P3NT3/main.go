package main

import "fmt"

type IntPtr *int

// controls: the term alone
func incPlain[T *int](p T)           { *p += 1 }
func readPlain[T ~*int](p T) int     { return *p }
func samePlain[T ~*int](a, b T) bool { return a == b }

// the same beside an element that adds no term
func incAny[T interface {
	*int
	any
}](p T) {
	*p += 10
}

func readCmp[T interface {
	~*int
	comparable
}](p T) int {
	return *p
}

// forwarding: no-term exact into plain exact, into plain approximate, into no-term approximate
func fwdExact[T interface {
	*int
	comparable
}](p T) int {
	incPlain(p)
	incAny(p)
	return readPlain(p) + readCmp(p)
}

// forwarding: plain exact into the no-term forms
func fwdPlain[T *int](p T) int {
	incAny(p)
	return readCmp(p)
}

// forwarding: no-term approximate into plain approximate and into the exact forms through a conversion
func fwdApx[T interface {
	~*int
	any
}](p T) int {
	incAny((*int)(p))
	incPlain((*int)(p))
	return readPlain(p) + readCmp(p)
}

// a slice, a map and a closure over the erased parameter
func collect[T interface {
	*int
	any
}](ps ...T) (int, int) {
	s := []T{}
	m := map[T]bool{}
	sum := 0
	add := func(p T) { sum += *p }
	for _, p := range ps {
		s = append(s, p)
		m[p] = true
		add(p)
	}
	return len(s) + len(m), sum
}

// a generic type whose method forwards its parameter
type cell[P interface {
	~*int
	comparable
}] struct{ p P }

func (c cell[P]) get() int          { return readCmp(c.p) + readPlain(c.p) }
func (c cell[P]) eq(o cell[P]) bool { return c.p == o.p && samePlain(c.p, o.p) }

func main() {
	x := 1
	fmt.Println(fwdExact(&x), x)
	fmt.Println(fwdPlain(&x), x)
	fmt.Println(fwdApx(&x), fwdApx(IntPtr(&x)), x)
	y := 5
	fmt.Println(collect(&x, &x, &y))
	c := cell[IntPtr]{p: &x}
	d := cell[*int]{p: &y}
	fmt.Println(c.get(), d.get(), c.eq(c), d.eq(cell[*int]{p: &x}))
}
