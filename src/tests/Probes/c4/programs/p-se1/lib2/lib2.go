package lib2

type Sealed interface {
	Decode() string
	seal() string
}

type Marker interface{ mark() }
type hidden interface{ seal() string }
type Other interface{ other() int }

type V struct{ N string }

func (v V) Decode() string { return "decode " + v.N }
func (v V) seal() string   { return "seal " + v.N }
func (V) mark()            {}

type P struct{ N int }

func (p *P) Decode() string { p.N++; return "pdecode" }
func (p *P) seal() string   { p.N += 10; return "pseal" }

type Deep struct{ V }
type inner struct{ V }
type Hid struct{ inner }

func IsSealed(v any) string {
	s, ok := v.(Sealed)
	if !ok {
		return "no"
	}
	return "yes " + s.Decode() + "/" + s.seal()
}

func IsMarker(v any) bool { _, ok := v.(Marker); return ok }

func Switch(v any) string {
	switch s := v.(type) {
	case Other:
		return "other"
	case Sealed:
		return "sealed " + s.seal()
	case Marker:
		return "marker"
	}
	return "none"
}

func IsHidden(v any) string {
	if h, ok := v.(hidden); ok {
		return h.seal()
	}
	return "no"
}

func IsAnon(v any) string {
	if h, ok := v.(interface{ seal() string }); ok {
		return h.seal()
	}
	return "no"
}
