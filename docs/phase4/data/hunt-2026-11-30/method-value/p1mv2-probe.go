package main

import (
	"fmt"
	"strings"
)

var log []string

func note(s string) { log = append(log, s) }
func flush(tag string, v any) {
	fmt.Println(tag+":", strings.Join(log, ","), v)
	log = nil
}

type T struct{ n int }

func (t T) Get() int       { return t.n }
func (t T) Add(d int) int  { return t.n + d }
func (t *T) PGet() int     { return t.n }

type W struct{ T }
type PW struct{ *T }

type I interface{ Get() int }

var s = []T{{1}, {2}}
var st = struct{ t T }{T{1}}
var gp = &T{1}
var ch = make(chan T, 4)

func h() int           { note("h"); s[0] = T{9}; st.t = T{9}; gp = &T{9}; return 0 }
func h2() int          { note("h2"); return 0 }
func mk() T            { note("mk"); return T{5} }
func mkw() W           { note("mkw"); return W{T{6}} }
func mkpw() PW         { note("mkpw"); return PW{&T{7}} }
func mkp() *T          { note("mkp"); return &T{8} }
func mki() I           { note("mki"); return T{4} }
func idx() int         { note("idx"); return 0 }
func g() (int, int)    { note("g"); return 1, 2 }
func f(a, b int) int   { note("f"); return a + b }
func use(a int, fn func() int) int          { note("use"); return a*100 + fn() }
func use3(a int, fn func() int, b int) int  { note("use3"); return fn() }
func useA(a int, fn func(int) int) int      { note("useA"); return fn(1) }
func use2f(fa, fb func() int) int           { note("use2f"); return fa()*10 + fb() }
func reset()           { s[0] = T{1}; st.t = T{1}; gp = &T{1} }

func ret() func() int { h(); return nil }

func main() {
	flush("1 call receiver", use(h(), mk().Get))
	reset()
	flush("2 promoted value embed", use(h(), mkw().Get))
	reset()
	flush("3 promoted pointer embed", use(h(), mkpw().Get))
	reset()
	flush("4 pointer method", use(h(), mkp().PGet))
	reset()
	flush("5 interface", use(h(), mki().Get))
	reset()
	flush("6 index read, left call writes it", use(h(), s[0].Get))
	reset()
	flush("7 field read", use(h(), st.t.Get))
	reset()
	flush("8 deref read", use(h(), (*gp).Get))
	reset()
	flush("8b pointer var value method", use(h(), gp.Get))
	reset()
	ch <- T{3}
	flush("9 receive", use(h(), (<-ch).Get))
	reset()
	flush("10 index with call", use(h(), s[idx()].Get))
	reset()
	flush("11 three args", use3(h(), mk().Get, h2()))
	reset()
	flush("12 spread after", use(f(g()), mk().Get))
	reset()
	flush("13 two receivers", use2f(mk().Get, mkw().Get))
	reset()
	flush("14 with params", useA(h(), mk().Add))
	reset()
	x := h() + use(h2(), mk().Get)
	flush("15 nested", x)
	reset()
	if h() == 0 && use(h2(), mk().Get) > 0 {
		note("then")
	}
	flush("16 and", 0)
	reset()
	fns := []func() int{mk().Get, s[h()].Get}
	flush("17 literal", fns[0]()*10+fns[1]())
	reset()
	a, fn := h(), s[0].Get
	flush("18 tuple read", a*100+fn())
	reset()
	m := map[int]func() int{h(): s[0].Get}
	flush("19 map literal", m[0]())
}
