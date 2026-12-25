package lib2

type Sealed interface {
	Decode() string
	seal() string
}

func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }

type V struct{ S string }

func (V) Decode() string { return "V" }
func (V) seal() string   { return "v" }

type P struct{ N int }

func (p *P) Decode() string { p.N++; return "P" }
func (p *P) seal() string   { return "p" }

type D struct{}

func (D) Decode() string { return "D" }
