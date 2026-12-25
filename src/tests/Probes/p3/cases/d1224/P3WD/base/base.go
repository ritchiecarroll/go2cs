package base

import "P3WD/low"

type Proxy struct{ S string }

func (p *Proxy) Build(s string) error {
	if s == "" {
		return low.ErrEmpty
	}
	p.S = "proxy " + s
	return nil
}

func (p *Proxy) Name() string {
	if p == nil {
		return "nil proxy"
	}
	return p.S
}
