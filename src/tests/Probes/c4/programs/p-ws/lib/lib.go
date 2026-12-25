package lib

type I interface {
	Decode() string
	m() string
}
type hidden interface{ m() string }
type Of[E any] interface{ m() E }
type OnlyM interface{ m() string }

type T struct{}

func (T) Decode() string { return "T" }
func (T) m() string      { return "T.m" }

type O struct{}

func (O) Decode() string { return "O" }

func Ask(v any) string {
	i, ok := v.(I)
	_, h := v.(hidden)
	_, l := v.(interface{ m() string })
	_, g := v.(Of[string])
	r := ""
	for _, b := range []bool{ok, h, l, g} {
		if b {
			r += "t"
		} else {
			r += "f"
		}
	}
	if ok {
		r += " " + i.Decode() + " " + i.m()
	}
	return r
}
