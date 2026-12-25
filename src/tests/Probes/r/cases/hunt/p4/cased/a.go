package cased

import "example.com/p4/lib"

// Walker differs from walker only in case.
type Walker struct{ X int }

func (w *Walker) Visit(n int) any { return w.X }

type walker struct {
	lib.Base
	n int
}

func (p *walker) Visit(n int) any { p.n += n; return p.VisitCtx(&lib.Ctx{N: n}) }

func (p *walker) VisitCtx(c *lib.Ctx) any { p.n += c.N; return p.n }

func Run() []any {
	p := &walker{Base: lib.Base{Root: &lib.Root{}}}
	return append(lib.Drive(p), p.Visit(5), p.VisitCtx(&lib.Ctx{N: 6}), p.Other(nil), p.Only(7))
}
