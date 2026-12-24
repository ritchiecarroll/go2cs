package base

import (
	"PointerMethodForeignConstraint/low"
)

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

// All is a generic of a third package under low's constraint, which another package instantiates.
func All[T low.Buildable[N], N any](keys ...string) (out []T, err error) {
	for _, k := range keys {
		var n T = new(N)
		if err := n.Build(k); err != nil {
			return out, err
		}
		out = append(out, n)
	}
	return out, nil
}
