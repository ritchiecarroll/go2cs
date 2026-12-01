package main

import "fmt"

type C struct{ n int }

func (c *C) Inc()    { c.n++ }
func (c C) Get() int { return c.n }

type D float64

func (d D) Abs() D {
	if d < 0 {
		return -d
	}
	return d
}

type I interface{ Get() int }

type W struct {
	c  C
	pc *C
	cs []C
	m  map[string]*C
}

func mk() *C { return &C{n: 40} }

func val() C { return C{n: 50} }

func keep() string {
	c := C{n: 1}
	p := &c
	pp := &p
	x, y := D(1.5), D(-4)
	ch := make(chan *C, 1)
	ch <- p
	var i I = c
	(*p).Inc()
	(**pp).Inc()
	(&c).Inc()
	(<-ch).Inc()
	a := (x + y).Abs()
	b := (-y).Abs()
	e := (C{n: 7}).Get()
	f := (i.(C)).Get()
	g := (mk()).Get()
	h := (val()).Get()
	k := (C)(c).Get()
	l := (func() C { return C{n: 9} })().Get()
	return fmt.Sprint(c.n, a, b, e, f, g, h, k, l)
}

func bases() string {
	s := []C{{1}, {2}, {3}}
	arr := [3]int{1, 2, 3}
	m := map[string]*C{"k": {n: 5}}
	str := "hello"
	var i I = C{n: 6}
	t := (s)[1:]
	u := (arr)[:2]
	(t)[0].Inc()
	(m)["k"].Inc()
	(m["k"]).Inc()
	n := (m)["k"].n + int((str)[1:3][0]-'e')
	b := ("abc")[1]
	v := (i).(C).n
	(s)[0], (s)[2] = (s)[2], (s)[0]
	total := 0
	for j := range s {
		total += (s)[j].n * (j + 1)
	}
	switch w := (i).(type) {
	case C:
		total += (w).n
	}
	return fmt.Sprint(len(t), u, s, n, b, v, total, len((s)), cap((u)))
}

func nested() string {
	w := W{pc: &C{}, cs: []C{{}, {}}, m: map[string]*C{"a": {}}}
	pw := &w
	(pw).c.Inc()
	(pw.c).Inc()
	((pw).pc).Inc()
	((pw.cs)[1]).Inc()
	((pw).cs)[0].Inc()
	((pw).m["a"]).Inc()
	(*pw).c.Inc()
	((*pw).cs)[1].Inc()
	q := &(pw.cs)[1]
	(q).Inc()
	r := &((*pw).c)
	(r).n += 10
	fn := (pw.c).Get
	(w).c.n++
	return fmt.Sprint(w.c.n, w.pc.n, w.cs, w.m["a"].n, fn(), (fmt.Sprint)((w).c.Get()))
}

func main() {
	fmt.Println(keep())
	fmt.Println(bases())
	fmt.Println(nested())
}
