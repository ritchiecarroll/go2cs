package gen

type Root struct{}

func (r *Root) Visit(n int) any { return -n }
func (r *Root) Only(n int) any  { return n * 2 }

type Ctx struct{ N int }

type Base struct{ *Root }

func (b *Base) VisitCtx(c *Ctx) any { return "base" }
func (b *Base) Other(c *Ctx) any    { return "other" }

type Visitor interface {
	Visit(n int) any
	Only(n int) any
	VisitCtx(c *Ctx) any
	Other(c *Ctx) any
}

func Drive(v Visitor) []any {
	return []any{v.Visit(1), v.Only(2), v.VisitCtx(&Ctx{3}), v.Other(&Ctx{4})}
}
