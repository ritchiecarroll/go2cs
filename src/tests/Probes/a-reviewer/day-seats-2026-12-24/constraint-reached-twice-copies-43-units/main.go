// Every place where Go copies a value of a type parameter, for constraints that reach one interface more than once.
package main

import "fmt"

type labeled interface{ Label() string }

type sized interface {
	labeled
	Size() int
}

type lab = labeled

type sizedOf[T any] interface {
	labeled
	Get() T
}

type left interface {
	labeled
	Size() int
}

type right interface {
	labeled
	Get() int
}

type coords [2]int

func (c coords) Label() string { return "c" }
func (c coords) Size() int     { return c[0] }
func (c coords) Get() int      { return c[1] }

type rec struct {
	a [2]int
	s []int
}

func (r rec) Label() string { return "r" }
func (r rec) Size() int     { return r.a[0] }
func (r rec) Get() int      { return r.s[0] }

type list []int

func (l list) Label() string { return "l" }
func (l list) Size() int     { return len(l) }
func (l list) Get() int      { return l[0] }

type table map[string]int

func (t table) Label() string { return "t" }
func (t table) Size() int     { return len(t) }
func (t table) Get() int      { return t["k"] }

type node struct{ n int }

func (n *node) Label() string { return "n" }
func (n *node) Size() int     { return n.n }
func (n *node) Get() int      { return n.n }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

type once interface {
	sized
}

type box_once[S once] struct {
	v S
	n int
}

func (b box_once[S]) get() S { return b.v }

func ident_once[S once](v S) S { return v }

func param_once[S once](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_once[S once](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_once(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_once(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_once[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0001() string {
	return "once coords: " + ops_once(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0002() string {
	return "once rec: " + ops_once(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0003() string {
	return "once list: " + ops_once(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0004() string {
	return "once table: " + ops_once(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0005() string {
	return "once ref: " + ops_once(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type narrow interface {
	sized
	labeled
}

type box_narrow[S narrow] struct {
	v S
	n int
}

func (b box_narrow[S]) get() S { return b.v }

func ident_narrow[S narrow](v S) S { return v }

func param_narrow[S narrow](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_narrow[S narrow](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_narrow(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_narrow(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_narrow[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0006() string {
	return "narrow coords: " + ops_narrow(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0007() string {
	return "narrow rec: " + ops_narrow(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0008() string {
	return "narrow list: " + ops_narrow(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0009() string {
	return "narrow table: " + ops_narrow(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0010() string {
	return "narrow ref: " + ops_narrow(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type flipped interface {
	labeled
	sized
}

type box_flipped[S flipped] struct {
	v S
	n int
}

func (b box_flipped[S]) get() S { return b.v }

func ident_flipped[S flipped](v S) S { return v }

func param_flipped[S flipped](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_flipped[S flipped](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_flipped(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_flipped(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_flipped[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0011() string {
	return "flipped coords: " + ops_flipped(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0012() string {
	return "flipped rec: " + ops_flipped(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0013() string {
	return "flipped list: " + ops_flipped(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0014() string {
	return "flipped table: " + ops_flipped(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0015() string {
	return "flipped ref: " + ops_flipped(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type viaAlias interface {
	lab
	sized
}

type box_viaAlias[S viaAlias] struct {
	v S
	n int
}

func (b box_viaAlias[S]) get() S { return b.v }

func ident_viaAlias[S viaAlias](v S) S { return v }

func param_viaAlias[S viaAlias](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_viaAlias[S viaAlias](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_viaAlias(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_viaAlias(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_viaAlias[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0016() string {
	return "viaAlias coords: " + ops_viaAlias(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0017() string {
	return "viaAlias rec: " + ops_viaAlias(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0018() string {
	return "viaAlias list: " + ops_viaAlias(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0019() string {
	return "viaAlias table: " + ops_viaAlias(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0020() string {
	return "viaAlias ref: " + ops_viaAlias(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type viaGeneric interface {
	sizedOf[int]
	labeled
	sized
}

type box_viaGeneric[S viaGeneric] struct {
	v S
	n int
}

func (b box_viaGeneric[S]) get() S { return b.v }

func ident_viaGeneric[S viaGeneric](v S) S { return v }

func param_viaGeneric[S viaGeneric](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_viaGeneric[S viaGeneric](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_viaGeneric(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_viaGeneric(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_viaGeneric[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0021() string {
	return "viaGeneric coords: " + ops_viaGeneric(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0022() string {
	return "viaGeneric rec: " + ops_viaGeneric(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0023() string {
	return "viaGeneric list: " + ops_viaGeneric(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0024() string {
	return "viaGeneric table: " + ops_viaGeneric(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0025() string {
	return "viaGeneric ref: " + ops_viaGeneric(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type deep interface {
	narrow
	sized
	labeled
}

type box_deep[S deep] struct {
	v S
	n int
}

func (b box_deep[S]) get() S { return b.v }

func ident_deep[S deep](v S) S { return v }

func param_deep[S deep](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_deep[S deep](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_deep(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_deep(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_deep[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0026() string {
	return "deep coords: " + ops_deep(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0027() string {
	return "deep rec: " + ops_deep(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0028() string {
	return "deep list: " + ops_deep(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0029() string {
	return "deep table: " + ops_deep(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0030() string {
	return "deep ref: " + ops_deep(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type diamond interface {
	left
	right
}

type box_diamond[S diamond] struct {
	v S
	n int
}

func (b box_diamond[S]) get() S { return b.v }

func ident_diamond[S diamond](v S) S { return v }

func param_diamond[S diamond](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_diamond[S diamond](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_diamond(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_diamond(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_diamond[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0031() string {
	return "diamond coords: " + ops_diamond(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0032() string {
	return "diamond rec: " + ops_diamond(func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }, func(r *rec) { r.a[0] += 100; r.s[0] += 100 })
}

func u0033() string {
	return "diamond list: " + ops_diamond(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

func u0034() string {
	return "diamond table: " + ops_diamond(func() table { return table{"k": 7} }, func(t *table) { (*t)["k"] += 100 })
}

func u0035() string {
	return "diamond ref: " + ops_diamond(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type terms interface {
	labeled
	~[2]int | ~[]int
}

type box_terms[S terms] struct {
	v S
	n int
}

func (b box_terms[S]) get() S { return b.v }

func ident_terms[S terms](v S) S { return v }

func param_terms[S terms](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_terms[S terms](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_terms(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_terms(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_terms[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0036() string {
	return "terms coords: " + ops_terms(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0037() string {
	return "terms list: " + ops_terms(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

type termsTwice interface {
	terms
	labeled
	sized
}

type box_termsTwice[S termsTwice] struct {
	v S
	n int
}

func (b box_termsTwice[S]) get() S { return b.v }

func ident_termsTwice[S termsTwice](v S) S { return v }

func param_termsTwice[S termsTwice](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_termsTwice[S termsTwice](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_termsTwice(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_termsTwice(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_termsTwice[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0038() string {
	return "termsTwice coords: " + ops_termsTwice(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0039() string {
	return "termsTwice list: " + ops_termsTwice(func() list { return list{5, 6} }, func(l *list) { (*l)[0] += 100 })
}

type cmp interface {
	comparable
	labeled
}

type box_cmp[S cmp] struct {
	v S
	n int
}

func (b box_cmp[S]) get() S { return b.v }

func ident_cmp[S cmp](v S) S { return v }

func param_cmp[S cmp](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_cmp[S cmp](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_cmp(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_cmp(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_cmp[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0040() string {
	return "cmp coords: " + ops_cmp(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0041() string {
	return "cmp ref: " + ops_cmp(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

type cmpTwice interface {
	cmp
	comparable
	sized
}

type box_cmpTwice[S cmpTwice] struct {
	v S
	n int
}

func (b box_cmpTwice[S]) get() S { return b.v }

func ident_cmpTwice[S cmpTwice](v S) S { return v }

func param_cmpTwice[S cmpTwice](v S, change func(*S)) string {
	change(&v)
	return fmt.Sprint(v)
}

func ops_cmpTwice[S cmpTwice](mk func() S, change func(*S)) string {
	r := ""
	{
		v := mk()
		w := v
		change(&w)
		r += fmt.Sprint("local ", v, w, v.Label())
	}
	{
		v := mk()
		p := param_cmpTwice(v, change)
		r += fmt.Sprint(" param ", v, p)
	}
	{
		v := mk()
		w := ident_cmpTwice(v)
		change(&w)
		r += fmt.Sprint(" result ", v, w)
	}
	{
		vs := []S{mk(), mk()}
		for _, e := range vs {
			change(&e)
		}
		r += " range"
		for _, e := range vs {
			r += fmt.Sprint(" ", e)
		}
	}
	{
		b := box_cmpTwice[S]{mk(), 1}
		c := b
		change(&c.v)
		g := b.get()
		change(&g)
		r += fmt.Sprint(" struct ", b.v, c.v, g)
	}
	{
		a := [2]S{mk(), mk()}
		b := a
		change(&b[0])
		r += fmt.Sprint(" array ", a[0], b[0])
	}
	{
		v := mk()
		var i any = v
		w := i.(S)
		change(&w)
		r += fmt.Sprint(" any ", v, i, w)
	}
	{
		v := mk()
		c := make(chan S, 1)
		c <- v
		w := <-c
		change(&w)
		m := map[int]S{0: v}
		x := m[0]
		change(&x)
		r += fmt.Sprint(" chan ", v, w, " map ", m[0], x)
	}
	{
		v := mk()
		p := &v
		w := *p
		change(&w)
		f := func() S { return v }
		y := f()
		change(&y)
		r += fmt.Sprint(" deref ", *p, w, " closure ", v, y)
	}
	return r
}

func u0042() string {
	return "cmpTwice coords: " + ops_cmpTwice(func() coords { return coords{1, 2} }, func(c *coords) { c[0] += 100 })
}

func u0043() string {
	return "cmpTwice ref: " + ops_cmpTwice(func() *node { return &node{8} }, func(n **node) { (*n).n += 100 })
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(25, u0025)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
}
