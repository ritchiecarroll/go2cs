package main

import "fmt"

// A `:=` local from a function of a self-referential func type has the unnamed type, as any other such local. A state
// machine's local that is only called, assigned and compared with nil cannot show it (methodValueLocals); each local
// here has another use.

func stateLocalName(v any) string {
	switch v.(type) {
	case stateFn:
		return "case stateFn"
	case func(*lexer) stateFn:
		return "case unnamed"
	case ping:
		return "case ping"
	case func(*lexer) pong:
		return "case unnamed ping"
	}
	return "other"
}

func takesState(s stateFn) string                   { return s.Name() }
func takesUnnamed(s func(*lexer) stateFn, l *lexer) { s(l) }
func nextState(l *lexer) (stateFn, int)             { return lexEnd, 7 }

func returnsLocal() func(*lexer) stateFn {
	st := lexStart
	return st
}

func returnsNamed() stateFn {
	st := lexStart
	return st
}

type stateHolder struct {
	named   stateFn
	unnamed func(*lexer) stateFn
}

func stateLocals() {
	l := &lexer{}

	st := lexStart
	fmt.Printf("%T %s\n", st, stateLocalName(st))
	for st != nil {
		st = st(l)
		fmt.Printf("%T %s %v\n", st, stateLocalName(st), st == nil)
	}

	pp := pingStart
	fmt.Printf("%T %s\n", pp, stateLocalName(pp))

	arg := lexStart
	fmt.Println(takesState(arg), stateFn(arg).Name())
	takesUnnamed(arg, l)

	h := stateHolder{arg, arg}
	fmt.Printf("%T %T %s\n", h.named, h.unnamed, stateLocalName(h.unnamed))
	fmt.Println(stateLocalName([]stateFn{arg}[0]), stateLocalName([]func(*lexer) stateFn{arg}[0]))

	captured := lexStart
	show := func() string { return stateLocalName(captured) }
	captured = captured(l)
	fmt.Println(show())

	addressed := lexStart
	p := &addressed
	*p = (*p)(l)
	fmt.Println(stateLocalName(*p), addressed == nil)

	tuple := lexStart
	var n int
	tuple, n = nextState(l)
	fmt.Println(stateLocalName(tuple), n)

	// Only called and assigned: one from a tuple, one from a func variable of the unnamed type.
	quiet := lexStart
	quiet, n = nextState(l)
	quiet = quiet(l)
	fmt.Println(quiet == nil, n)
	var unnamed func(*lexer) stateFn = lexEnd
	quiet = unnamed
	fmt.Println(quiet(l) == nil)
	unnamed = nil
	quiet = unnamed
	fmt.Println(quiet == nil)

	fmt.Println(stateLocalName(returnsLocal()), stateLocalName(returnsNamed()), l.steps)
}
