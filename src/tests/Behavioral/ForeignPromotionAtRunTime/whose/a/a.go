// Package a asks for its own m in each way.
package a

type T struct{}

func (T) m() string { return "a.T.m" }

type K interface{ m() string }
type k interface{ m() string }

func Lit(v any) string {
	p, ok := v.(interface{ m() string })
	if !ok {
		return "no"
	}
	return p.m()
}

func Hid(v any) string {
	p, ok := v.(k)
	if !ok {
		return "no"
	}
	return p.m()
}

func Exp(v any) string {
	p, ok := v.(K)
	if !ok {
		return "no"
	}
	return p.m()
}

func Sw(v any) string {
	switch x := v.(type) {
	case interface{ m() string }:
		return x.m()
	}
	return "no"
}

type I interface{ m() string }
type V struct{ N int }

func (*V) m() string { return "a.V.m" }
