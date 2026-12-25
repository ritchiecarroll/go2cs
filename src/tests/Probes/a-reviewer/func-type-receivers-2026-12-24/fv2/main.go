// Pointer methods of func types whose receiver has no name, in every way of declaring and calling them.
package main

import "fmt"

type F func() int

func (*F) Len() int                       { return 1 }
func (_ *F) Blank(_ int, _ string) string { return "blank" }
func (*F) Params(int, string) int         { return 2 }
func (*F) Named(n int, s string) string   { return fmt.Sprint(n, s) }
func (_ *F) Multi() (int, error)          { return 3, nil }
func (*F) Variadic(v ...int) int          { return len(v) }
func (*F) Closure() func() int            { return func() int { return 4 } }
func (*F) Deferred(log *[]string)         { defer func() { *log = append(*log, "deferred") }() }
func (f *F) Mixed() int                   { return f.Len() + (*f)() }

type GF[T any] func(T) T

func (*GF[T]) Len() int      { return 5 }
func (_ *GF[T]) Zero() (z T) { return }
func (g *GF[T]) Apply(x T) T { return (*g)(x) }

type Alias = F

func (*Alias) FromAlias() string { return "alias" }

type H func(string) string

func (*H) ServeX(s string) string { return "served " + s }
func (h H) Value() string         { return h("v") }

type Lener interface{ Len() int }

type All interface {
	Len() int
	Blank(int, string) string
	Params(int, string) int
	Named(int, string) string
	Multi() (int, error)
	Variadic(...int) int
}

func main() {
	f := F(func() int { return 10 })
	p := &f
	fmt.Println("01", p.Len(), f.Len(), p.Blank(1, "a"), p.Params(1, "a"), p.Named(7, "s"), f.Variadic(1, 2, 3))
	a, err := p.Multi()
	fmt.Println("02", a, err, p.Closure()(), p.Mixed())
	var i All = p
	b, _ := i.Multi()
	fmt.Println("03", i.Len(), i.Blank(0, ""), i.Params(0, ""), i.Named(1, "x"), b, i.Variadic())
	mv := p.Len
	me := (*F).Len
	mb := (*F).Blank
	fmt.Println("04", mv(), me(p), mb(nil, 1, "z"), (*F).Variadic(p, 1, 2))
	var log []string
	p.Deferred(&log)
	defer p.Deferred(&log)
	fmt.Println("05", log)
	g := GF[int](func(x int) int { return x * 2 })
	gs := GF[string](func(x string) string { return x + x })
	fmt.Println("06", g.Len(), (&gs).Len(), g.Zero(), gs.Zero() == "", g.Apply(4), gs.Apply("ab"))
	var l Lener = &g
	fmt.Println("07", l.Len(), f.FromAlias(), p.FromAlias())
	h := H(func(s string) string { return "h:" + s })
	fmt.Println("08", h.ServeX("q"), (&h).ServeX("r"), h.Value())
	var nilF *F
	fmt.Println("09", nilF.Len(), nilF.Blank(0, ""), (*F)(nil).Params(0, ""))
	fs := []F{f, nil}
	fmt.Println("10", fs[0].Len(), fs[1].Len(), fs[1] == nil)
	m := map[string]*F{"k": p}
	fmt.Println("11", m["k"].Len(), m["k"].Named(2, "m"))
	go func() { _ = p.Len() }()
	func() {
		defer func() { fmt.Println("12", recover() != nil) }()
		var z F
		z.Mixed()
	}()
}
