package lib2

type I interface {
	Name() string
	m() string
}
type V struct{ N string }

func (v V) Name() string { return v.N }
func (v V) m() string    { return v.N + ".m2" }
func Is(v any) string {
	if i, ok := v.(I); ok {
		return i.Name() + " " + i.m()
	}
	return "no2"
}
func Call(i I) string { return i.Name() + "/" + i.m() }
