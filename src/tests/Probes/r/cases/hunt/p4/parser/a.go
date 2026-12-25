package parser

import "example.com/p4/lib"

type parser struct {
	lib.Base
	n int
}

func (p *parser) Visit(n int) any { p.n += n; return p.VisitCtx(&lib.Ctx{N: n}) }

func (p *parser) VisitCtx(c *lib.Ctx) any { p.n += c.N; return p.n }

func Run() []any {
	p := &parser{Base: lib.Base{Root: &lib.Root{}}}
	return append(lib.Drive(p), p.Visit(5), p.VisitCtx(&lib.Ctx{N: 6}), p.Other(nil), p.Only(7))
}
