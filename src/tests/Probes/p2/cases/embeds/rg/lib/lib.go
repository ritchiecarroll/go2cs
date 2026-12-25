package lib

type I interface{ Name() string }
type V struct{ N string }

func (v V) Name() string { return v.N }

type Wrap struct{ I }

func NewWrap() Wrap { return Wrap{V{"wrap"}} }

func F[X I](x X) string { return x.Name() }
