package lib

type Pair interface {
	A() string
	B() string
}

type P struct{ N string }

func (p P) A() string { return p.N + ".a" }
func (p P) B() string { return p.N + ".b" }

func Is(v any) string {
	if p, ok := v.(Pair); ok {
		return "pair " + p.A() + p.B()
	}
	return "no"
}
