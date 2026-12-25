package inner

type Span interface{ span() string }

type real struct{ n string }

func (r real) span() string { return r.n + ".sealed" }

func New(n string) Span { return real{n} }

func Read(v any) string {
	if s, ok := v.(Span); ok {
		return s.span()
	}
	return "no"
}
