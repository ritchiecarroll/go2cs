package main

import "fmt"

type S struct {
	a [2]int
	n int
}

type N struct {
	s S
	t [2][2]int
}

type Arr [3]int

type Pair[V any] struct {
	v  V
	ok bool
}

type GM[K comparable, V any] struct{ m map[K]V }

func (g *GM[K, V]) Get(k K) (V, bool) { v, ok := g.m[k]; return v, ok }
func (g GM[K, V]) Load(k K) (v V, ok bool) {
	v, ok = g.m[k]
	return
}

func hRet[V any](m map[string]V, k string) (V, bool) { v, ok := m[k]; return v, ok }
func hRet1[V any](m map[string]V, k string) V        { v, _ := m[k]; return v }
func hSlice[V any](m map[string]V, k string) []V {
	v, ok := m[k]
	if !ok {
		return nil
	}
	return []V{v}
}
func hAppend[V any](m map[string]V, k string, out []V) []V { v, _ := m[k]; return append(out, v) }
func hBox[V any](m map[string]V, k string) *V              { v, _ := m[k]; return &v }
func hStruct[V any](m map[string]V, k string) Pair[V]      { v, ok := m[k]; return Pair[V]{v, ok} }
func hChan[V any](m map[string]V, k string, ch chan V)     { v, _ := m[k]; ch <- v }
func hMap[V any](m map[string]V, k string, m2 map[string]V) {
	v, _ := m[k]
	m2[k] = v
}
func hClos[V any](m map[string]V, k string) func() V { v, _ := m[k]; return func() V { return v } }
func hAssign[V any](m map[string]V, k string, dst *V) bool {
	v, ok := m[k]
	*dst = v
	return ok
}
func hAny[V any](m map[string]V, k string) any { v, _ := m[k]; return v }
func hCopy[V any](m map[string]V, k string, mut func(*V)) (V, V) {
	v, _ := m[k]
	w := v
	mut(&w)
	return v, w
}
func hArg[V any](m map[string]V, k string, f func(V) V) V { v, _ := m[k]; return f(v) }
func hTwice[V any](m map[string]V, k string, mut func(*V)) (V, V) {
	a, _ := m[k]
	mut(&a)
	b, _ := m[k]
	return a, b
}
func hMiss[V any](m map[string]V, mut func(*V)) (V, V, bool) {
	a, ok := m["none"]
	mut(&a)
	b, _ := m["none"]
	return a, b, ok
}
func hMissRO[V any](m map[string]V) (V, V) {
	a, _ := m["none"]
	b, _ := m["none"]
	return a, b
}
func hStale[V any](m map[string]V, k string, nv V) (V, bool) {
	v, ok := m[k]
	m[k] = nv
	return v, ok
}
func hIf[V any](m map[string]V, k string, d V) V {
	if v, ok := m[k]; ok {
		return v
	}
	return d
}
func hLoop[V any](m map[string]V, keys []string) []V {
	var out []V
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out = append(out, v)
		}
	}
	return out
}
func hVar[V any](m map[string]V, k string) (V, bool) {
	var v, ok = m[k]
	return v, ok
}
func hNamed[V any](m map[string]V, k string) (v V, ok bool) {
	v, ok = m[k]
	return
}
func hExisting[V any](m map[string]V, k string, mut func(*V)) (V, V) {
	var v V
	v, _ = m[k]
	mut(&v)
	return v, m[k]
}
func hKeyed[K comparable, V any](m map[K]V, k K) (V, bool) { v, ok := m[k]; return v, ok }
func hCore[T ~[3]int](m map[string]T, k string) (T, T) {
	v, ok := m[k]
	if ok {
		v[0] = 99
	}
	return v, m[k]
}
func hCoreSl[T ~[3]int](m map[string]T, k string) T {
	v, _ := m[k]
	s := v[:]
	s[1] = 77
	return m[k]
}
func recv2[V any](ch chan V, mut func(*V)) (V, V) {
	a, ok := <-ch
	_ = ok
	mut(&a)
	b, _ := <-ch
	return a, b
}
func assert2[V any](x any, mut func(*V)) (V, V, bool) {
	a, ok := x.(V)
	mut(&a)
	b, _ := x.(V)
	return a, b, ok
}
func assertRO[V any](x any) (V, bool) { v, ok := x.(V); return v, ok }

func drive[V any](name string, mk func() map[string]V, mut func(*V), show func(V) string) {
	tr := func(form string, args ...any) { fmt.Println(append([]any{name, form}, args...)...) }
	sh := show
	func() {
		defer rec()
		m := mk()
		v, ok := hRet(m, "k")
		mut(&v)
		tr("hRet", sh(v), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v := hRet1(m, "k")
		mut(&v)
		tr("hRet1", sh(v), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		s := hSlice(m, "k")
		mut(&s[0])
		tr("hSlice", sh(s[0]), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		s := hAppend(m, "k", nil)
		s = hAppend(m, "k", s)
		mut(&s[0])
		tr("hAppend", sh(s[0]), sh(s[1]), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		p := hBox(m, "k")
		mut(p)
		tr("hBox", sh(*p), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		p := hStruct(m, "k")
		mut(&p.v)
		tr("hStruct", sh(p.v), p.ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		ch := make(chan V, 1)
		hChan(m, "k", ch)
		v := <-ch
		mut(&v)
		tr("hChan", sh(v), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		m2 := map[string]V{}
		hMap(m, "k", m2)
		v := m2["k"]
		mut(&v)
		m2["k"] = v
		tr("hMap", sh(m2["k"]), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		f := hClos(m, "k")
		v := f()
		mut(&v)
		tr("hClos", sh(v), sh(f()), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		var d V
		ok := hAssign(m, "k", &d)
		mut(&d)
		tr("hAssign", sh(d), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		x := hAny(m, "k")
		v := x.(V)
		mut(&v)
		tr("hAny", sh(v), sh(x.(V)), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v, w := hCopy(m, "k", mut)
		tr("hCopy", sh(v), sh(w), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v := hArg(m, "k", func(v V) V { mut(&v); return v })
		tr("hArg", sh(v), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		a, b := hTwice(m, "k", mut)
		tr("hTwice", sh(a), sh(b), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		a, b, ok := hMiss(m, mut)
		c, _, _ := hMiss(map[string]V(nil), mut)
		tr("hMiss", sh(a), sh(b), ok, sh(c), len(m))
	}()
	func() {
		defer rec()
		m := mk()
		a, b := hMissRO(m)
		mut(&a)
		c, d := hMissRO(m)
		tr("hMissRO", sh(a), sh(b), sh(c), sh(d))
	}()
	func() {
		defer rec()
		m := mk()
		var nv V
		v, ok := hStale(m, "k", nv)
		tr("hStale", sh(v), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		var d V
		v := hIf(m, "k", d)
		mut(&v)
		w := hIf(m, "none", d)
		mut(&w)
		tr("hIf", sh(v), sh(w), sh(d), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		s := hLoop(m, []string{"k", "none", "k"})
		mut(&s[0])
		tr("hLoop", len(s), sh(s[0]), sh(s[1]), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v, ok := hVar(m, "k")
		mut(&v)
		tr("hVar", sh(v), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v, ok := hNamed(m, "k")
		mut(&v)
		tr("hNamed", sh(v), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v, w := hExisting(m, "k", mut)
		tr("hExisting", sh(v), sh(w), sh(m["k"]))
	}()
	func() {
		defer rec()
		m := mk()
		v, ok := hKeyed(m, "k")
		mut(&v)
		tr("hKeyed", sh(v), ok, sh(m["k"]))
	}()
	func() {
		defer rec()
		g := &GM[string, V]{mk()}
		v, ok := g.Get("k")
		mut(&v)
		w, _ := g.Load("k")
		mut(&w)
		tr("GM", sh(v), ok, sh(w), sh(g.m["k"]))
	}()
	func() {
		defer rec()
		g := &GM[string, V]{mk()}
		z, zok := g.Load("none")
		mut(&z)
		z2, _ := g.Get("none")
		tr("GMmiss", sh(z), zok, sh(z2))
	}()
	func() {
		defer rec()
		m := mk()
		ch := make(chan V, 2)
		ch <- m["k"]
		ch <- m["k"]
		a, b := recv2(ch, mut)
		tr("recv2", sh(a), sh(b), sh(m["k"]))
		close(ch)
		c, d := recv2(ch, mut)
		tr("recv2 closed", sh(c), sh(d))
	}()
	func() {
		defer rec()
		m := mk()
		var x any = m["k"]
		a, b, ok := assert2[V](x, mut)
		v, _ := assertRO[V](x)
		mut(&v)
		w, _ := assertRO[V](x)
		tr("assert2", sh(a), sh(b), ok, sh(v), sh(w), sh(m["k"]))
		var y any = 3.5
		c, d, nok := assert2[V](y, mut)
		tr("assert2 miss", sh(c), sh(d), nok)
	}()
}

func concrete() {
	tr := func(args ...any) { fmt.Println(append([]any{"concrete"}, args...)...) }
	m := map[string][3]int{"k": {1, 2, 3}}
	func() {
		defer rec()
		v, ok := m["k"]
		v[0] = 9
		tr("decl", v, ok, m)
	}()
	func() {
		defer rec()
		a, ok1 := m["k"]
		b, ok2 := m["k"]
		a[1] = 7
		tr("twice", a, b, ok1, ok2, m)
	}()
	func() {
		defer rec()
		z1, ok := m["none"]
		z1[0] = 5
		z2, _ := m["none"]
		tr("miss", z1, z2, ok)
		var nm map[string][3]int
		z3, ok := nm["k"]
		z3[1] = 1
		z4, _ := nm["k"]
		tr("nilmiss", z3, z4, ok)
	}()
	func() {
		defer rec()
		_, ok := m["k"]
		_, no := m["none"]
		tr("blank", ok, no)
	}()
	func() {
		defer rec()
		var ex [3]int
		p := &ex
		ok := false
		ex, ok = m["k"]
		ex[0] = 100
		p[1] = 55
		tr("existing", ex, *p, ok, m)
		ex, ok = m["none"]
		tr("existing miss", ex, *p, ok)
	}()
	func() {
		defer rec()
		var h struct {
			arr [3]int
			ok  bool
		}
		h.arr, h.ok = m["k"]
		h.arr[0] = 11
		var aa [2][3]int
		ok := false
		aa[1], ok = m["k"]
		aa[1][0] = 42
		ss := make([][3]int, 2)
		ss[0], ok = m["k"]
		ss[0][2] = 8
		pp := new([3]int)
		*pp, ok = m["k"]
		pp[0] = 13
		m2 := map[int][3]int{}
		m2[1], ok = m["k"]
		t := m2[1]
		t[1] = 14
		tr("targets", h, aa, ss, *pp, m2, t, ok, m)
	}()
	func() {
		defer rec()
		var v2, ok2 = m["k"]
		v2[0] = 21
		var v3, ok3 [3]int
		_ = ok3
		v3, ok4 := m["k"]
		v3[2] = 22
		tr("var", v2, ok2, v3, ok4, m)
	}()
	func() {
		defer rec()
		if v, ok := m["k"]; ok {
			v[2] = 77
			tr("if", v)
		}
		switch v, ok := m["k"]; {
		case ok:
			v[1] = 78
			tr("switch", v)
		}
		for v, ok := m["k"]; ok; ok = false {
			v[0]++
			tr("for", v)
		}
		tr("headers", m)
	}()
	func() {
		defer rec()
		ms := map[int]S{1: {a: [2]int{1, 2}, n: 3}}
		s, ok := ms[1]
		s.a[0] = 9
		s.n = 4
		mn := map[int]N{1: {s: S{a: [2]int{1, 2}}, t: [2][2]int{{1, 2}, {3, 4}}}}
		n, _ := mn[1]
		n.s.a[1] = 5
		n.t[1][0] = 6
		maa := map[string][2][2]int{"k": {{1, 2}, {3, 4}}}
		aa, _ := maa["k"]
		aa[0][1] = 7
		mas := map[string][2]S{"k": {{a: [2]int{1, 2}}, {n: 5}}}
		as, _ := mas["k"]
		as[0].a[0] = 8
		as[1].n = 9
		tr("struct", s, ok, ms, n, mn, aa, maa, as, mas)
	}()
	func() {
		defer rec()
		type M map[string]Arr
		dm := M{"k": {1, 2, 3}}
		v, ok := dm["k"]
		v[0] = 31
		mm := map[string]map[string][3]int{"a": {"b": {1, 2, 3}}}
		w, _ := mm["a"]["b"]
		w[1] = 32
		get := func() map[string][3]int { return m }
		x, _ := get()["k"]
		x[2] = 33
		h := struct{ m map[string][3]int }{m}
		y, _ := h.m["k"]
		y[0] = 34
		pm := &m
		z, _ := (*pm)["k"]
		z[1] = 35
		tr("maps", v, ok, dm, w, mm, x, y, z, m)
	}()
	func() {
		defer rec()
		mi := map[int][3]int{7: {1, 2, 3}}
		a, _ := mi[7]
		a[0] = 41
		type key struct{ a, b int }
		mk := map[key][3]int{{1, 2}: {1, 2, 3}}
		b, _ := mk[key{1, 2}]
		b[1] = 42
		ma := map[any][3]int{"s": {1, 2, 3}, 5: {4, 5, 6}}
		c, _ := ma["s"]
		c[2] = 43
		d, _ := ma[5]
		d[0] = 44
		bs := []byte("k")
		e, _ := m[string(bs)]
		e[0] = 45
		tr("keys", a, mi, b, mk, c, d, ma["s"], ma[5], e, m)
	}()
	func() {
		defer rec()
		v, ok := m["k"]
		f := func() { v[0]++ }
		f()
		f()
		w, _ := m["k"]
		p := &w
		p[2] = 51
		tr("captured", v, ok, w, m)
		var acc [][3]int
		for i := range 3 {
			v, ok := m["k"]
			if ok {
				v[0] += i * 10
			}
			acc = append(acc, v)
		}
		tr("loop", acc, m)
	}()
	func() {
		defer rec()
		ch := make(chan [3]int, 2)
		src := [3]int{1, 2, 3}
		ch <- src
		ch <- src
		v1, ok1 := <-ch
		v1[0] = 9
		v2, ok2 := <-ch
		close(ch)
		z1, ok3 := <-ch
		z1[1] = 8
		z2, ok4 := <-ch
		tr("chan", v1, v2, src, ok1, ok2, z1, z2, ok3, ok4)
		chs := make(chan S, 2)
		ss := S{a: [2]int{1, 2}, n: 3}
		chs <- ss
		chs <- ss
		s1, _ := <-chs
		s1.a[0] = 9
		s2, _ := <-chs
		tr("chanS", s1, s2, ss)
	}()
	func() {
		defer rec()
		var x any = [3]int{1, 2, 3}
		a1, ok1 := x.([3]int)
		a1[0] = 9
		a2, ok2 := x.([3]int)
		b1, ok3 := x.([2]int)
		b1[0] = 1
		b2, _ := x.([2]int)
		tr("assert", a1, a2, x, ok1, ok2, b1, b2, ok3)
		var y any = S{a: [2]int{1, 2}, n: 3}
		s1, _ := y.(S)
		s1.a[1] = 9
		s2, _ := y.(S)
		t1, _ := y.(N)
		t1.s.a[0] = 1
		t2, _ := y.(N)
		tr("assertS", s1, s2, y, t1, t2)
		ma := map[string]any{"k": [3]int{1, 2, 3}}
		e, ok := ma["k"]
		arr := e.([3]int)
		arr[0] = 61
		tr("anymap", arr, e, ok, ma)
	}()
}

func rec() {
	if e := recover(); e != nil {
		fmt.Println("PANIC", e)
	}
}

func main() {
	concrete()
	drive("[3]int", func() map[string][3]int { return map[string][3]int{"k": {1, 2, 3}} }, func(p *[3]int) { p[0] += 100 }, func(v [3]int) string { return fmt.Sprint(v) })
	drive("int", func() map[string]int { return map[string]int{"k": 1} }, func(p *int) { *p += 100 }, func(v int) string { return fmt.Sprint(v) })
	drive("string", func() map[string]string { return map[string]string{"k": "s"} }, func(p *string) { *p += "!" }, func(v string) string { return v })
	drive("S", func() map[string]S { return map[string]S{"k": {a: [2]int{1, 2}, n: 3}} }, func(p *S) { p.a[1] += 100; p.n++ }, func(v S) string { return fmt.Sprint(v) })
	drive("N", func() map[string]N { return map[string]N{"k": {s: S{a: [2]int{1, 2}}, t: [2][2]int{{1, 2}, {3, 4}}}} }, func(p *N) { p.s.a[0] += 100; p.t[1][1] += 100 }, func(v N) string { return fmt.Sprint(v) })
	drive("[2]S", func() map[string][2]S { return map[string][2]S{"k": {{a: [2]int{1, 2}}, {n: 5}}} }, func(p *[2]S) { p[0].a[0] += 100; p[1].n++ }, func(v [2]S) string { return fmt.Sprint(v) })
	drive("[2][2]int", func() map[string][2][2]int { return map[string][2][2]int{"k": {{1, 2}, {3, 4}}} }, func(p *[2][2]int) { p[1][0] += 100 }, func(v [2][2]int) string { return fmt.Sprint(v) })
	drive("Arr", func() map[string]Arr { return map[string]Arr{"k": {1, 2, 3}} }, func(p *Arr) { p[2] += 100 }, func(v Arr) string { return fmt.Sprint(v) })
	drive("[]int", func() map[string][]int { return map[string][]int{"k": {1, 2, 3}} }, func(p *[]int) {
		if len(*p) > 0 {
			(*p)[0] += 100
		}
	}, func(v []int) string { return fmt.Sprint(v) })
	drive("*S", func() map[string]*S { return map[string]*S{"k": {a: [2]int{1, 2}, n: 3}} }, func(p **S) {
		if *p != nil {
			(*p).a[0] += 100
		}
	}, func(v *S) string {
		if v == nil {
			return "nil"
		}
		return fmt.Sprint(*v)
	})
	drive("any", func() map[string]any { return map[string]any{"k": [3]int{1, 2, 3}} }, func(p *any) {
		if a, ok := (*p).([3]int); ok {
			a[0] += 100
			*p = a
		}
	}, func(v any) string { return fmt.Sprint(v) })
	func() {
		defer rec()
		m := map[string][3]int{"k": {1, 2, 3}}
		v, w := hCore(m, "k")
		fmt.Println("hCore", v, w, m)
		fmt.Println("hCoreSl", hCoreSl(m, "k"), m)
		ma := map[string]Arr{"k": {1, 2, 3}}
		va, wa := hCore(ma, "k")
		fmt.Println("hCore Arr", va, wa, hCoreSl(ma, "k"), ma)
		r, ok := hRet(m, "k")
		r[0] = 9
		g := GM[string, [3]int]{m}
		q, _ := g.Get("k")
		q[1] = 9
		l, _ := g.Load("k")
		l[2] = 9
		fmt.Println("concrete callers", r, ok, q, l, m)
	}()
}
