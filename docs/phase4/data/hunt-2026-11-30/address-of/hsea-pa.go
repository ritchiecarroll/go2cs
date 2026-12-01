package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Arr [2]S

type Ep struct{ e S }

func (e *Ep) Bump() { e.e.n += 10 }

type Elp struct{ *Ep }
type Ap [2]Elp

type V struct{ Elp }

type Ea struct{ e Arr }
type Ela struct{ *Ea }

type row struct{ cells [3]int }

type grid struct{ g [2][]row }

func mk() Ap { return Ap{Elp{&Ep{e: S{n: 1}}}, Elp{&Ep{e: S{n: 1}}}} }

func arrayOfPointers() {
	r := [2]*S{{n: 1}, {n: 1}}
	p := &r[1].n
	*p += 5
	fmt.Println("array of pointers", r[1].n)
}

func valueEmbedOfPointerEmbed() {
	var r [2]V
	r[1] = V{Elp{&Ep{e: S{n: 1}}}}
	p := &r[1].e
	p.n += 5
	fmt.Println("value embed of pointer embed", r[1].e.n)
}

func boxedArray() {
	r := mk()
	q := &r
	p := &r[1].e
	p.n += 5
	fmt.Println("boxed array", r[1].e.n, q[1].e.n)
}

func pointerToArray() {
	r := mk()
	pr := &r
	p := &pr[1].e
	p.n += 5
	fmt.Println("pointer to array", r[1].e.n)
}

func paramArray(r Ap) int {
	p := &r[1].e
	p.n += 5
	return r[1].e.n
}

func fieldArray() {
	var h struct{ a Ap }
	h.a = mk()
	p := &h.a[1].e
	p.n += 5
	fmt.Println("field array", h.a[1].e.n)
}

func sliceOfEmbed() {
	s := []Elp{{&Ep{e: S{n: 1}}}, {&Ep{e: S{n: 1}}}}
	p := &s[1].e
	p.n += 5
	fmt.Println("slice of embed", s[1].e.n)
}

func twoLevels() {
	var g [2]Ap
	g[1] = mk()
	p := &g[1][0].e
	p.n += 5
	fmt.Println("two levels", g[1][0].e.n)
}

func arrayBehindEmbed() {
	var r [2]Ela
	r[1] = Ela{&Ea{e: Arr{{n: 1}, {n: 1}}}}
	p := &r[1].e[1]
	p.n += 5
	r[1].e[0].Inc()
	fmt.Println("array behind embed", r[1].e[1].n, r[1].e[0].n)
}

func methods() {
	r := mk()
	r[1].Bump()
	f := r[0].Bump
	f()
	r[1].e.Inc()
	fmt.Println("methods", r[1].e.n, r[0].e.n)
}

func explicitPath() {
	r := mk()
	p := &r[1].Ep.e
	p.n += 5
	fmt.Println("explicit path", r[1].e.n)
}

func ranged() {
	s := []row{{}, {}}
	for i := range s {
		p := &s[i].cells[i]
		*p = i + 3
	}
	fmt.Println("ranged", s)
}

func generic[T any](s [][2]T, v T) {
	p := &s[1][1]
	*p = v
}

func get(s []row) []row { return s }

func bases() {
	s := []row{{}, {}, {}}
	p := &s[1:][0].cells[1]
	*p = 4
	q := &get(s)[2].cells[2]
	*q = 5
	ps := &s
	t := &(*ps)[0].cells[0]
	*t = 6
	m := map[string][]row{"k": s}
	u := &m["k"][0].cells[2]
	*u = 7
	fmt.Println("bases", s)
}

func arrayOfSlices() {
	var h grid
	h.g[1] = []row{{}, {}}
	p := &h.g[1][0].cells[1]
	*p = 8
	var a [2][]row
	a[0] = []row{{}}
	q := &a[0][0].cells[2]
	*q = 9
	fmt.Println("array of slices", h.g[1][0].cells, a[0][0].cells)
}

func closures() {
	s := []row{{}, {}}
	func() {
		p := &s[1].cells[1]
		*p = 2
	}()
	defer func() { fmt.Println("closures", s) }()
	defer func(p *int) { *p += 1 }(&s[0].cells[0])
}

func main() {
	arrayOfPointers()
	valueEmbedOfPointerEmbed()
	boxedArray()
	pointerToArray()
	fmt.Println("param array", paramArray(mk()))
	fieldArray()
	sliceOfEmbed()
	twoLevels()
	arrayBehindEmbed()
	methods()
	explicitPath()
	ranged()
	g := [][2]string{{}, {}}
	generic(g, "v")
	fmt.Println("generic", g)
	bases()
	arrayOfSlices()
	closures()
}
