package lib

type Namer interface{ Name() string }

// One reaches T directly: the non-self constraint proxy.
func One[T Namer](x T) string { return x.Name() }

// Pick returns T: the proxy, with the result cast back to the box.
func Pick[T Namer](a, b T) T {
	if a.Name() < b.Name() {
		return a
	}
	return b
}

// Names reaches T as ...T: the proxy, widened element-wise from the pack.
func Names[T Namer](xs ...T) string {
	s := ""
	for _, x := range xs {
		s += x.Name() + ";"
	}
	return s
}

// Mix reaches T directly and as ...T.
func Mix[T Namer](first T, rest ...T) string {
	s := first.Name()
	for _, x := range rest {
		s += "+" + x.Name()
	}
	return s
}

// Walk reaches N only inside []N: the element-wise widening to the constraint.
func Walk[N Namer](ns []N) string {
	s := ""
	for _, n := range ns {
		s += n.Name()
	}
	return s
}

// Make reaches H only as a func result: the func-result projection.
func Make[H Namer](mk func() H) string { return mk().Name() }

// Mk is an ordinary function: its value is a method group, the control for identity.
func Mk() string { return "mk" }
