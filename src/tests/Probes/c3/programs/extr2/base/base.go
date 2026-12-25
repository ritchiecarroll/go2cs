package base

type Proxy struct{ S string }

func (p *Proxy) Build(s string) error { p.S = "p" + s; return nil }
