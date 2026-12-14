package decl

// Setter is the pointer-method idiom's named constraint, exported, as zap's ObjectMarshalerPtr.
type Setter[T any] interface {
	*T
	Set(string)
}

// Fill calls the method through PT; decl instantiates it over its own L, so it is witnessed in decl.
func Fill[T any, PT Setter[T]](vals ...string) []T {
	out := make([]T, len(vals))
	for i, v := range vals {
		PT(&out[i]).Set(v)
	}
	return out
}

func (l *L) Set(s string) { l.N = "L:" + s }

// Own is decl's own pointer instantiation: it places the pair LжSetterΔshape in decl.
var Own = Fill[L]("x")
