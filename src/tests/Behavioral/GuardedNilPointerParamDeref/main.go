package main

import "fmt"

// digits mirrors text/scanner's shape: an optional out-param `*int` deref'd ONLY under a value
// guard (`i >= base`), and called once with a real pointer and once with nil. Go never derefs the
// nil because the guard is false on that path.
func digits(base int, invalid *int) int {
	n := 0
	for i := 0; i < 5; i++ {
		if i >= base && *invalid == 0 {
			*invalid = i
		}
		n++
	}
	return n
}

func main() {
	x := 0
	c1 := digits(3, &x)
	fmt.Println(c1, x)
	c2 := digits(10, nil)
	fmt.Println(c2)
	bools()
}

// A deref of a *bool as the right operand of && or ||. The C# compiler reads a bare local there whatever the left
// operand is, so each function is called with nil and with both values.
func and(p *bool) bool { return p != nil && *p }

func or(p *bool) bool { return p == nil || *p }

func paren(p *bool) bool { return p != nil && (*p) }

func not(p *bool) bool { return p != nil && !*p }

func chain(ok bool, p, q *bool) string {
	switch {
	case ok && (p != nil && *p || q != nil && *q):
		return "set"
	case ok && p != nil && *p == false:
		return "clear"
	}
	return "none"
}

// The parameter has no nil test of its own: the caller's flag says whether it may be read.
func flagged(ok bool, p *bool) bool { return ok && *p }

type flag bool

func (f *flag) on() bool { return f != nil && bool(*f) }

func named(f *flag) flag { return f != nil && *f }

type switches struct{ async, generator bool }

// lower reads its optional parameter inside a compound condition, writes through it, and reads it in a literal.
func lower(isAsync, isGenerator *bool, prefer *bool) string {
	if *isAsync && (prefer == nil || *prefer) {
		name := "async"
		if isGenerator != nil && *isGenerator {
			name = "asyncGenerator"
			*isGenerator = false
		}
		again := func() bool { return isGenerator != nil && *isGenerator }
		*isAsync = false
		return fmt.Sprint(name, " ", again())
	}
	return "plain"
}

// The other places an && or || stands in: conditions, a comparison, an argument, a deferred call.
func places(ok bool, p, q *bool) (out []string) {
	defer func(v bool) { out = append(out, fmt.Sprint("deferred ", v)) }(p != nil && *p)
	if p != nil && *p {
		out = append(out, "if")
	}
	if !(p != nil && *p) {
		out = append(out, "not")
	}
	if ok && q != nil && *p {
		out = append(out, "both")
	}
	if p != nil && *p && *q {
		out = append(out, "p then q")
	}
	for i := 0; p != nil && *p && i < 2; i++ {
		out = append(out, "for")
	}
	for p != nil && *p {
		p = nil
	}
	if (p == nil || *p) == ok {
		out = append(out, "equal")
	}
	return append(out, fmt.Sprint(q == nil || *q, p == nil || *p))
}

func repoint(p *bool) bool {
	first := p != nil && *p
	t := true
	p = &t
	return !first && p != nil && *p
}

func generic[T ~bool](p *T) bool { return p != nil && bool(*p) }

func bools() {
	yes, no := true, false
	for _, p := range []*bool{nil, &yes, &no} {
		fmt.Println(and(p), or(p), paren(p), not(p), chain(true, p, nil), chain(true, nil, p), flagged(p != nil, p), repoint(p), generic(p))
	}
	fmt.Println(places(true, nil, nil), places(false, &no, nil), places(true, &yes, &no), places(false, nil, &yes))
	on, off := flag(true), flag(false)
	for _, f := range []*flag{nil, &on, &off} {
		fmt.Println(f.on(), named(f), generic(f))
	}
	for _, s := range []switches{{true, true}, {true, false}, {false, true}} {
		w := s
		fmt.Println(lower(&w.async, &w.generator, nil), w)
		w = s
		fmt.Println(lower(&w.async, nil, &yes), w)
		w = s
		fmt.Println(lower(&w.async, &w.generator, &no), w)
	}
}
