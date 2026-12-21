package main

import "fmt"

// protobuf's protodesc (desc_resolve.go): a NAMED untyped string constant concatenated with a defined string
// type. Go types the constant as the defined type, and the result is one.
type partialName string

type fullName string

const unknownPrefix = "*."

func (s partialName) fullName() fullName {
	if len(s) > 0 && s[0] == '.' {
		return fullName(s[1:])
	}
	return fullName(unknownPrefix + s)
}

func untypedConstArm() {
	s := partialName("a.b")
	fmt.Println(s.fullName(), partialName(".x.y").fullName())

	// The constant on the right, on both sides, inside a constant expression, and in a compound assignment.
	t := s + unknownPrefix
	u := unknownPrefix + s + unknownPrefix
	w := s + (unknownPrefix + "z")
	acc := s
	acc += unknownPrefix

	// A compound assignment to a struct field through a pointer, to a variable whose address escapes, and to a
	// map element.
	type holder struct{ name partialName }
	h := &holder{name: s}
	h.name += unknownPrefix
	esc := s
	escaped := &esc
	esc += unknownPrefix
	names := map[string]partialName{"k": s}
	names["k"] += unknownPrefix
	fmt.Println(h.name, *escaped, names["k"])

	// A compound assignment to a target with no identifier root: a deref of a call result, a parenthesized target and
	// a parenthesized deref.
	ref := func() *partialName { return &esc }
	*ref() += unknownPrefix
	(acc) += unknownPrefix
	(*escaped) += unknownPrefix
	fmt.Println(esc, acc)

	// Two constants fold to one untyped string before the defined type is applied.
	var folded partialName = unknownPrefix + "q"
	fmt.Println(t, u, w, acc, folded, len(u), u == unknownPrefix+s+unknownPrefix)
}
