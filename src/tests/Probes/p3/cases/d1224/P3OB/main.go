// One function makes, another asks.
package main

import "fmt"

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

type box struct{ p *struct{ N int } }

func (b *box) make() any                         { b.p = &struct{ N int }{1}; return b.p }
func (b box) ask(a any) (*struct{ N int }, bool) { p, ok := a.(*struct{ N int }); return p, ok }

type gen[T any] struct{ v T }

func (g gen[T]) make() any      { return &struct{ G int }{2} }
func (g gen[T]) ask(a any) bool { _, ok := a.(*struct{ G int }); return ok }

func mkClosure() func() any { return func() any { return &struct{ C int }{3} } }

var askClosure = func(a any) bool { _, ok := a.(*struct{ C int }); return ok }

func mkGo() any {
	ch := make(chan any, 1)
	go func() { ch <- &struct{ D int }{4} }()
	return <-ch
}
func askGo(a any) bool { _, ok := a.(*struct{ D int }); return ok }

func mkField() any {
	type h struct{ f *struct{ F int } }
	x := h{&struct{ F int }{5}}
	return x.f
}
func askField(a any) int {
	if p, ok := a.(*struct{ F int }); ok {
		p.F++
		return p.F
	}
	return -1
}

func mkNew() any        { return new(struct{ E int }) }
func askNew(a any) bool { _, ok := a.(*struct{ E int }); return ok }

func mkVar() any {
	var v struct{ V int }
	v.V = 6
	return &v
}
func askVar(a any) int {
	if p, ok := a.(*struct{ V int }); ok {
		return p.V
	}
	return -1
}

func mkParam(p *struct{ P int }) any { return p }
func askParam(a any) bool            { _, ok := a.(*struct{ P int }); return ok }

func mkRet() *struct{ R int } { return &struct{ R int }{7} }
func askRet(a any) bool       { _, ok := a.(*struct{ R int }); return ok }

func mkSlice() any {
	s := []struct{ S int }{{1}, {2}}
	return &s[1]
}
func askSlice(a any) int {
	if p, ok := a.(*struct{ S int }); ok {
		return p.S
	}
	return -1
}

func mkMapVal() any {
	m := map[int]*struct{ M int }{1: {8}}
	return m[1]
}
func askMapVal(a any) int {
	if p, ok := a.(*struct{ M int }); ok {
		return p.M
	}
	return -1
}

func mkMulti(i int) any {
	if i == 0 {
		return &struct{ A int }{1}
	}
	return &struct{ B int }{2}
}
func askMulti(a any) string {
	switch t := a.(type) {
	case *struct{ A int }, *struct{ B int }:
		return fmt.Sprintf("%T", t)
	}
	return "-"
}

type opt[T any] struct {
	v  T
	ok bool
}

func some[T any](v T) opt[T] { return opt[T]{v, true} }
func as[T any](a any) (T, bool) {
	v, ok := a.(T)
	return v, ok
}
func mkOpt() any { return some(&struct{ O int }{9}).v }

func mkPanic() any { return &struct{ W int }{10} }
func askPanic(a any) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "panic"
		}
	}()
	return fmt.Sprint(a.(*struct{ W int }).W)
}

func main() {
	b := &box{}
	a := b.make()
	p, ok := b.ask(a)
	line(1, ok, p == b.p)
	g := gen[string]{}
	line(2, g.ask(g.make()), gen[int]{}.ask(g.make()), g.ask(b.p))
	line(3, askClosure(mkClosure()()), askGo(mkGo()), askGo(mkClosure()()))
	f := mkField()
	line(4, askField(f), askField(f), askNew(mkNew()), askVar(mkVar()))
	line(5, askParam(mkParam(&struct{ P int }{})), askParam(mkParam(nil)), askRet(mkRet()), askRet(nil))
	line(6, askSlice(mkSlice()), askMapVal(mkMapVal()))
	line(7, askMulti(mkMulti(0)), askMulti(mkMulti(1)), askMulti(mkRet()))
	o, ok2 := as[*struct{ O int }](mkOpt())
	_, ok3 := as[*struct{ O int8 }](mkOpt())
	line(8, ok2, ok3, o != nil && o.O == 9)
	line(9, askPanic(mkPanic()), askPanic(mkRet()))
}
