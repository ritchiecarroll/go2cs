package main

import "fmt"

// A case of a tagged switch that is a pointer parameter or the receiver compares the pointer, and not what it points to.

type squarePointer *sq

func labelParameter(s shape, a *sq) string {
	switch s {
	case a:
		return "a"
	case nil:
		return "nil interface"
	}
	return "none"
}

func labelInAny(s any, a *sq) string {
	switch s {
	case a:
		return "a"
	case nil:
		return "nil interface"
	}
	return "none"
}

func labelNamed(s any, a squarePointer) string {
	switch s {
	case a:
		return "a"
	case nil:
		return "nil interface"
	}
	return "none"
}

func labelList(s shape, a, b *sq) string {
	switch s {
	case a, b:
		return "a or b"
	case nil:
		return "nil interface"
	default:
		return "none"
	}
}

func labelFallsThrough(s any, a, b, c *sq) (r string) {
	switch s {
	case a, b:
		r += "ab"
		fallthrough
	case c:
		r += "c"
	case nil:
		r += "nil"
	default:
		r += "none"
	}
	return
}

func labelInClosure(s shape, a *sq) string {
	f := func() string {
		switch s {
		case (a):
			return "a"
		}
		return "none"
	}
	return f()
}

func labelGeneric[T any](s any, a *T) string {
	switch s {
	case a:
		return "a"
	}
	return "none"
}

func labelPointee(s any, a **sq) string {
	switch s {
	case a:
		return "a"
	case *a:
		return "*a"
	}
	return "none"
}

func labelValue(s shape, a *tri) string {
	switch s {
	case a:
		return "a"
	case *a:
		return "*a"
	}
	return "none"
}

func labelInit(a *sq, get func() shape) string {
	switch s := get(); s {
	case a:
		return "a"
	}
	return "none"
}

// The tag is the pointer: a pointer parameter as its case did not compile.
func pointerTag(p, a, b *sq) string {
	switch p {
	case a:
		return "a"
	case b:
		return "b"
	case nil:
		return "nil"
	}
	return "none"
}

func pointerTagAndInterface(p *sq, s shape, x any) string {
	switch p {
	case s:
		return "s"
	case x:
		return "x"
	case nil:
		return "nil"
	}
	return "none"
}

func (s *sq) labelReceiver(o shape) string {
	switch o {
	case s:
		return "receiver"
	case nil:
		return "nil interface"
	}
	return "other"
}

func (s *sq) labelReceiverOfPointer(o *sq) string {
	switch o {
	case s:
		return "receiver"
	}
	return "other"
}

func (s *sq) labelReceiverRead(o any) string {
	s.n++
	switch o {
	case s:
		return "receiver"
	}
	return "other"
}

func labelTry(f func() string) string {
	defer func() {
		if r := recover(); r != nil {
			fmt.Print("panic: ", r, " ")
		}
	}()
	return f()
}

func switchLabels() {
	live, other := &sq{1}, &sq{1}
	var none *sq
	three := &tri{3}
	labels := []*sq{live, other, none}

	for i, s := range []shape{live, other, none, nil, *three, three} {
		for j, p := range labels {
			fmt.Println("switch", i, j,
				labelTry(func() string { return labelParameter(s, p) }),
				labelTry(func() string { return labelInAny(s, p) }),
				labelTry(func() string { return labelNamed(s, p) }),
				labelTry(func() string { return labelList(s, other, p) }),
				labelTry(func() string { return labelFallsThrough(s, p, live, other) }),
				labelTry(func() string { return labelInClosure(s, p) }),
				labelTry(func() string { return labelGeneric(s, p) }),
				labelTry(func() string { return labelPointee(s, &p) }),
				labelTry(func() string { return labelInit(p, func() shape { return s }) }),
				labelTry(func() string { return pointerTagAndInterface(p, s, live) }),
				labelTry(func() string { return p.labelReceiver(s) }),
				labelTry(func() string { return p.labelReceiverRead(s) }))
		}
		fmt.Println("switch value", i, labelTry(func() string { return labelValue(s, three) }))
		fmt.Println("switch value nil", i, labelTry(func() string { return labelValue(s, nil) }))
	}

	for i, p := range labels {
		for j, q := range labels {
			fmt.Println("switch pointer", i, j, pointerTag(p, q, other), p.labelReceiverOfPointer(q))
		}
	}
}
