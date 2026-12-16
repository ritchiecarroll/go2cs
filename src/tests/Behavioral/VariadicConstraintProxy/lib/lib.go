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

// Count calls no method through T, so its clause is elided and T binds the box.
func Count[T Namer](xs ...T) int { return len(xs) }

// Local calls with the package's own pointer type: listed arguments, a spread slice, and a plain parameter first.
func Local() string {
	a, b := &Own{"a"}, &Own{"b"}
	s := []*Own{a, b}
	return Names(a, b) + "|" + Names(s...) + "|" + Tagged("t", a, b)
}
