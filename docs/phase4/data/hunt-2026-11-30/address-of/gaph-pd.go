package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type St struct {
	a [2]C
	c C
	s []C
}

func (r *St) a1() { p := &r.c; p.Inc() }
func (r *St) a2() { p := &(*r).c; p.Inc() }
func (r *St) a3() { p := &(*(r)).c; p.Inc() }
func (r *St) a4() { p := &(r).c; p.Inc() }
func (r *St) b1() { q := &r.a[1]; q.Inc() }
func (r *St) b2() { q := &(*r).a[1]; q.Inc() }
func (r *St) b3() { q := &(*(r)).a[1]; q.Inc() }
func (r *St) b4() { q := &(r).a[1]; q.Inc() }
func (r *St) c1() { q := &r.a[1].n; *q += 1 }
func (r *St) c3() { q := &(*(r)).a[1].n; *q += 1 }
func (r *St) c4() { q := &(r).a[1].n; *q += 1 }
func (r *St) d3() { (*(r)).a[0].Inc(); (*(r)).c.Inc(); (r).c.Inc(); (r).a[0].Inc() }

func main() {
	st := St{s: make([]C, 1)}
	st.a1()
	st.a2()
	st.a3()
	st.a4()
	st.b1()
	st.b2()
	st.b3()
	st.b4()
	st.c1()
	st.c3()
	st.c4()
	st.d3()
	fmt.Println(st.c.n, st.a[0].n, st.a[1].n)
}
