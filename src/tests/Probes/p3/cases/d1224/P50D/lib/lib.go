package lib

type Spanner interface{ span() string }

type Real struct{ N string }

func (r Real) span() string { return r.N + ".lib-span" }

func AskSpan(v any) string {
	if s, ok := v.(Spanner); ok {
		return s.span()
	}
	return "no"
}
