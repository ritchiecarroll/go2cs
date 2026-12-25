package channel

type Pipe struct{ Open bool }

func (p *Pipe) Name() string { return "pipe" }
func (p *Pipe) Grow()        { p.Open = true }

type Namer interface{ Name() string }

func Describe(n Namer) string { return "<" + n.Name() + ">" }
