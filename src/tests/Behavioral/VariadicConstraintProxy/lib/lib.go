package lib

// Namer is a named, non-self-referential method-set constraint.
type Namer interface{ Name() string }

type Own struct{ N string }

func (o *Own) Name() string { return o.N }

// Names reaches T only in its variadic parameter.
func Names[T Namer](xs ...T) string {
	s := ""
	for _, x := range xs {
		s += x.Name() + ";"
	}
	return s
}

// Tagged has a plain parameter before the variadic ...T.
func Tagged[T Namer](tag string, xs ...T) string { return tag + ":" + Names(xs...) }

// Mix has T both as a plain parameter and in its variadic ...T.
func Mix[T Namer](first T, rest ...T) string {
	s := first.Name() + "+"
	for _, x := range rest {
		s += x.Name()
	}
	return s
}

// IsNil reports whether its variadic slice is nil: a nil spread stays nil, an empty one does not, and no arguments is nil.
func IsNil[T Namer](xs ...T) bool {
	if len(xs) > 0 {
		_ = xs[0].Name()
	}
	return xs == nil
}

// Count calls no method through T, so its clause is elided and T binds the box.
func Count[T Namer](xs ...T) int { return len(xs) }

// Local calls with the package's own pointer type: listed arguments, a spread slice, and a plain parameter first.
func Local() string {
	a, b := &Own{"a"}, &Own{"b"}
	s := []*Own{a, b}
	return Names(a, b) + "|" + Names(s...) + "|" + Tagged("t", a, b)
}
