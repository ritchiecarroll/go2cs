package lib

type Sealed interface {
	Decode() string
	seal() string
}
type Marker interface{ mark() }
type Marked interface {
	Sealed
	mark()
}
type V struct{ N string }

func (v V) Decode() string { return "decode " + v.N }
func (v V) seal() string   { return "seal " + v.N }

type M struct{}

func (M) mark() {}

type Counted struct{ Marks int }

func (c *Counted) mark() { c.Marks++ }

func Ask(v any) string {
	r := ""
	if d, ok := v.(Sealed); ok {
		r += " " + d.seal() + d.Decode()
	}
	if d, ok := v.(Marker); ok {
		d.mark()
		r += " marker"
	}
	if d, ok := v.(Marked); ok {
		d.mark()
		r += " marked" + d.seal()
	}
	return r
}
