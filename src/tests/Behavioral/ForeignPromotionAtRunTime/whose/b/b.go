// Package b has an m of its own.
package b

type I interface{ m() string }
type J interface {
	m() string
	E() string
}
type T struct{}

func (T) m() string { return "b.T.m" }
func (T) E() string { return "E" }
func Lit(v any) string {
	p, ok := v.(interface{ m() string })
	if !ok {
		return "no"
	}
	return p.m()
}
func Exp(v any) string {
	p, ok := v.(I)
	if !ok {
		return "no"
	}
	return p.m()
}
