package mid

import "unr/lib"

type M struct{ lib.A }

func (M) seal() string { return "mid own" }

type N struct{ M }

type Sealer interface{ seal() string }

func Call(s Sealer) string { return s.seal() }
func Ask(v any) string {
	if s, ok := v.(Sealer); ok {
		return s.seal()
	}
	return "no"
}

type Plain struct{ lib.A }
