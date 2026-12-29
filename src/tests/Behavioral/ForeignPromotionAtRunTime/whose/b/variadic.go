package b

// v is b's; a has a v of its own.
func (T) v(x ...int) string { return "b.T.v" + tail(x) }

type W interface{ v(...int) string }

type G[X any] interface{ v(...X) string }

func tail[X any](x []X) string {
	r := ""
	for range x {
		r += "."
	}
	return r
}

// Variadic asks for v in each way.
func Variadic(v any) string {
	r := ""
	if x, ok := v.(W); ok {
		r += "W " + x.v(1)
	}
	if x, ok := v.(interface{ v(...int) string }); ok {
		r += " literal " + x.v()
	}
	if x, ok := v.(G[int]); ok {
		r += " G " + x.v(1, 2)
	}
	if _, ok := v.(G[string]); ok {
		r += " G[string]"
	}
	return r
}

func (*P) v(x ...int) string { return "b.P.v" + tail(x) }
func (*P) m() string         { return "b.P.m" }

type P struct{ N int }
