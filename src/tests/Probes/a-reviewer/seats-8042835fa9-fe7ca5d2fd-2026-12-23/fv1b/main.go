// Func values reaching a defined func type (and back) at stores and values the seat's list does not name.
package main

import (
	"errors"
	"fmt"
	"strings"
)

type W func(string) int

type P func(string, ...any) string

type G[T any] func(T) T

type T struct{ n int }

func (t T) Len(s string) int   { return len(s) + t.n }
func (t *T) PLen(s string) int { return len(s) + 2*t.n }

func plain(s string) int { return len(s) }

func mk() (func(string) int, error)  { return plain, nil }
func mkW() (W, error)                { return plain, errors.New("e") }
func mkNil() (func(string) int, int) { return nil, 7 }
func ret() func(string) int          { return plain }
func retW() W                        { return plain }
func id[X any](x X) X                { return x }
func takeW(w W, err error) string    { return fmt.Sprint(w("ab"), err) }
func takeF(f func(string) int, err error) string {
	return fmt.Sprint(f("abc"), err)
}

type S struct {
	w  W
	f  func(string) int
	p  P
	ws []W
}

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panic:", r)
		}
	}()
	fmt.Println(name, "|", f())
}

func isW(x any) string {
	switch x.(type) {
	case W:
		return "W"
	case func(string) int:
		return "func"
	case P:
		return "P"
	case func(string, ...any) string:
		return "funcP"
	}
	return fmt.Sprintf("%T", x)
}

func twoW() (W, W)       { return plain, T{1}.Len }
func tupRet() (W, error) { return mk() }
func tupRet2() (func(string) int, error) {
	return mkW()
}
func tupRet3() (w W, n int) {
	w, n = mkNil()
	return
}

func main() {
	run("01 tuple call into W, err", func() string {
		var w W
		var err error
		w, err = mk()
		return fmt.Sprint(w("ab"), err, isW(w))
	})
	run("02 tuple call into func, err", func() string {
		var f func(string) int
		var err error
		f, err = mkW()
		return fmt.Sprint(f("ab"), err, isW(f))
	})
	run("03 return of a tuple call", func() string {
		w, err := tupRet()
		f, err2 := tupRet2()
		return fmt.Sprint(w("a"), err, isW(w), f("a"), err2, isW(f))
	})
	run("04 tuple call with nil func", func() string {
		w, n := tupRet3()
		return fmt.Sprint(w == nil, n)
	})
	run("05 tuple call as arguments", func() string {
		return takeW(mk()) + " " + takeF(mkW())
	})
	run("06 comma-ok from a map", func() string {
		m := map[string]func(string) int{"a": plain}
		var w W
		var ok bool
		w, ok = m["a"]
		r := fmt.Sprint(w("abcd"), ok, isW(w))
		w, ok = m["zz"]
		return r + fmt.Sprint(" ", w == nil, ok)
	})
	run("07 comma-ok from a channel", func() string {
		ch := make(chan func(string) int, 1)
		ch <- plain
		var w W
		var ok bool
		w, ok = <-ch
		close(ch)
		r := fmt.Sprint(w("abc"), ok)
		w, ok = <-ch
		return r + fmt.Sprint(" ", w == nil, ok)
	})
	run("08 comma-ok from an assertion", func() string {
		var x any = plain
		var w W
		var ok bool
		w, ok = x.(func(string) int)
		r := fmt.Sprint(w("abc"), ok, isW(w))
		_, ok2 := x.(W)
		return r + fmt.Sprint(" ", ok2)
	})
	run("09 receive into W", func() string {
		ch := make(chan func(string) int, 2)
		ch <- plain
		var w W
		w = <-ch
		ch <- T{3}.Len
		var w2 W = <-ch
		return fmt.Sprint(w("ab"), w2("ab"), isW(w2))
	})
	run("10 send a func on a chan W", func() string {
		ch := make(chan W, 4)
		f := plain
		ch <- f
		ch <- ret()
		ch <- T{1}.Len
		ch <- cnt
		a, b, c := <-ch, <-ch, <-ch
		return fmt.Sprint(a("x"), b("xy"), c("xyz"), isW(a))
	})
	run("11 select send and receive", func() string {
		in := make(chan func(string) int, 1)
		out := make(chan W, 1)
		f := plain
		in <- f
		var w W
		select {
		case w = <-in:
		}
		select {
		case out <- f:
		}
		w2 := <-out
		return fmt.Sprint(w("abc"), w2("ab"), isW(w), isW(w2))
	})
	run("12 range over a channel into W", func() string {
		ch := make(chan func(string) int, 2)
		ch <- plain
		ch <- T{5}.Len
		close(ch)
		var w W
		n := 0
		for w = range ch {
			n += w("ab")
		}
		return fmt.Sprint(n, isW(w))
	})
	run("13 range over an array and a map into W", func() string {
		arr := [2]func(string) int{plain, T{1}.Len}
		m := map[int]func(string) int{1: plain}
		var w W
		var i int
		n := 0
		for i, w = range arr {
			n += w("ab") + i
		}
		for i, w = range m {
			n += w("abc") + i
		}
		for _, w = range &arr {
			n += w("a")
		}
		return fmt.Sprint(n, isW(w))
	})
	run("14 range over a func iterator into W", func() string {
		seq := func(yield func(func(string) int) bool) {
			if !yield(plain) {
				return
			}
			yield(T{2}.Len)
		}
		seq2 := func(yield func(int, func(string) int) bool) {
			yield(4, plain)
		}
		var w W
		var k int
		n := 0
		for w = range seq {
			n += w("ab")
		}
		for k, w = range seq2 {
			n += w("ab") + k
		}
		return fmt.Sprint(n, isW(w))
	})
	run("15 range the other way: W into func", func() string {
		ws := []W{plain, T{1}.Len}
		var f func(string) int
		n := 0
		for _, f = range ws {
			n += f("ab")
		}
		return fmt.Sprint(n, isW(f))
	})
	run("16 defer and go of a literal taking W", func() string {
		out := ""
		done := make(chan string)
		f := plain
		func() {
			defer func(w W) { out += fmt.Sprint("d", w("ab"), isW(w)) }(f)
			defer func(p P) { out += p("%d;", 3) }(fmt.Sprintf)
		}()
		go func(w W) { done <- fmt.Sprint("g", w("abc"), isW(w)) }(f)
		go func(p P) { done <- p("%d", 4) }(fmt.Sprintf)
		a, b := <-done, <-done
		if a > b {
			a, b = b, a
		}
		return out + " " + a + " " + b
	})
	run("17 defer and go of a named func taking W", func() string {
		out := ""
		done := make(chan bool)
		f := plain
		use := func(w W) { out += fmt.Sprint(w("ab"), isW(w)) }
		func() { defer use(f) }()
		go func() { use(ret()); done <- true }()
		<-done
		return out
	})
	run("18 twin as a value at more stores", func() string {
		var p P = fmt.Sprintf
		s := S{p: fmt.Sprintf}
		ps := []P{fmt.Sprintf}
		pm := map[string]P{"a": fmt.Sprintf}
		pa := [1]P{fmt.Sprintf}
		ps = append(ps, fmt.Sprintf)
		ch := make(chan P, 1)
		ch <- fmt.Sprintf
		get := func() P { return fmt.Sprintf }
		var x any = P(fmt.Sprintf)
		pp := &p
		*pp = fmt.Sprintf
		s.p = fmt.Sprintf
		ps[0] = fmt.Sprintf
		pm["b"] = fmt.Sprintf
		return p("%d", 1) + s.p("%d", 2) + ps[1]("%d", 3) + pm["b"]("%d", 4) + pa[0]("%d", 5) + (<-ch)("%d", 6) + get()("%d", 7) + isW(x) + isW(p)
	})
	run("19 twin the other way and through a local", func() string {
		f := fmt.Sprintf
		var p P = f
		var g func(string, ...any) string = p
		var x any = f
		return p("%d", 1) + g("%d", 2) + isW(x) + isW(g)
	})
	run("20 variadic W parameter", func() string {
		sum := func(ws ...W) (n int) {
			for _, w := range ws {
				n += w("ab")
			}
			return
		}
		f := plain
		return fmt.Sprint(sum(f, ret(), T{1}.Len, plain, cnt))
	})
	run("21 method expressions and method values", func() string {
		type M func(T, string) int
		var m M = T.Len
		var pm func(*T, string) int = (*T).PLen
		type PM func(*T, string) int
		var pm2 PM = pm
		t := &T{3}
		var w W = t.PLen
		var w2 W = t.Len
		ws := []W{t.Len, t.PLen}
		return fmt.Sprint(m(T{1}, "a"), pm2(t, "a"), w("a"), w2("a"), ws[1]("ab"), isW(w))
	})
	run("22 generic instantiation as a value", func() string {
		type I func(int) int
		var g I = id[int]
		var gg G[string] = id[string]
		f := id[int]
		var g2 I = f
		var g3 G[int] = f
		return fmt.Sprint(g(3), gg("s"), g2(4), g3(5))
	})
	run("23 inside a generic function", func() string {
		return fmt.Sprint(conv(func(x int) int { return x + 1 }, 4), 4)
	})
	run("24 pointer, field of a pointer, element of a field", func() string {
		f := plain
		var w W
		pw := &w
		*pw = f
		s := &S{ws: make([]W, 2)}
		s.w = f
		s.ws[1] = f
		s.f = w
		ss := []S{{}}
		ss[0].w = ret()
		ms := map[string]*S{"a": {}}
		ms["a"].w = f
		return fmt.Sprint(w("a"), s.w("ab"), s.ws[1]("abc"), s.f("abcd"), ss[0].w("a"), ms["a"].w("ab"), isW(s.f), isW(s.w))
	})
	run("25 composite literals of every kind", func() string {
		f := plain
		s := S{f, T{1}.Len, nil, []W{f, ret()}}
		ps := &S{w: f, f: retW()}
		arr := [...]W{2: f}
		m := map[string]W{"a": f, "b": ret()}
		mm := map[string]map[string]W{"a": {"b": f}}
		sl := [][]W{{f}, {ret(), f}}
		st := []struct{ w W }{{f}, {w: ret()}}
		return fmt.Sprint(s.w("a"), s.ws[1]("ab"), ps.w("abc"), ps.f("a"), arr[2]("ab"), m["b"]("abc"), mm["a"]["b"]("a"), sl[1][0]("ab"), st[1].w("abc"), isW(ps.f))
	})
	run("26 nil func stays nil through each conversion", func() string {
		var f func(string) int
		var w W = f
		ws := []W{f}
		m := map[string]W{"a": f}
		var s S
		s.w = f
		var w2 W
		w2, _ = f, 1
		ch := make(chan W, 1)
		ch <- f
		var x any = w
		return fmt.Sprint(w == nil, ws[0] == nil, m["a"] == nil, s.w == nil, w2 == nil, <-ch == nil, x == nil, isW(x))
	})
	run("27 results and named results", func() string {
		a := func() W { f := plain; return f }
		b := func() (w W) { f := plain; w = f; return }
		c := func() (W, error) { f := plain; return f, nil }
		d := func() func(string) int { var w W = plain; return w }
		e := func() (w W, n int) { f := plain; return f, 2 }
		cw, _ := c()
		ew, _ := e()
		return fmt.Sprint(a()("a"), b()("ab"), cw("abc"), d()("a"), ew("ab"), isW(d()), isW(a()))
	})
	run("28 parallel and define-again forms", func() string {
		f := plain
		var w, w2 W
		w, w2 = f, ret()
		w3, n := w, 1
		w, m := f, 2
		var f2 func(string) int
		f2, k := w, 3
		w, w2 = w2, w
		return fmt.Sprint(w("a"), w2("ab"), w3("abc"), n, m, f2("a"), k, isW(f2), isW(w3))
	})
	run("29 a defined func type with a method", func() string {
		var h H = plain
		f := plain
		h2 := H(f)
		var h3 H
		h3 = f
		hs := []H{f, plain}
		return fmt.Sprint(h.Twice("ab"), h2.Twice("a"), h3("abc"), hs[0].Twice("a"))
	})
	run("30 if, switch and for headers", func() string {
		f := plain
		var w W
		n := 0
		if w = f; w != nil {
			n += w("a")
		}
		switch w = ret(); {
		case w != nil:
			n += w("ab")
		}
		for w = f; n < 10; w = ret() {
			n += w("abc")
		}
		return fmt.Sprint(n, isW(w))
	})
	run("31 two W results from one call, swapped", func() string {
		a, b := twoW()
		a, b = b, a
		var f, g func(string) int
		f, g = twoW()
		return fmt.Sprint(a("ab"), b("ab"), f("a"), g("a"), isW(f), isW(a))
	})
	run("32 closure variable captured and stored later", func() string {
		var w W
		set := func(f func(string) int) { w = f }
		set(plain)
		r := w("ab")
		set(T{4}.Len)
		return fmt.Sprint(r, w("ab"), isW(w))
	})
}

type H func(string) int

func (h H) Twice(s string) int { return 2 * h(s) }

func conv[X any](f func(X) X, x X) X {
	var g G[X] = f
	gs := []G[X]{f}
	var h func(X) X = g
	return gs[0](h(g(x)))
}

func cnt(s string) int { return strings.Count(s, "x") }
