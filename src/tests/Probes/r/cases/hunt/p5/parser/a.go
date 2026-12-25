package parser

import "example.com/p5/parser/gen"

type parser struct {
	gen.Base
	n int
}

func (p *parser) Visit(n int) any { p.n += n; return p.VisitCtx(&gen.Ctx{N: n}) }

func (p *parser) VisitCtx(c *gen.Ctx) any { p.n += c.N; return p.n }

func Run() []any {
	p := &parser{Base: gen.Base{Root: &gen.Root{}}}
	return append(gen.Drive(p), p.Visit(5), p.VisitCtx(&gen.Ctx{N: 6}), p.Other(nil), p.Only(7))
}
