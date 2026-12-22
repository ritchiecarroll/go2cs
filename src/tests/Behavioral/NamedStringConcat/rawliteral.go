package main

import "fmt"

// A string LITERAL beside a defined string type normally emits as a u8 span, which binds the defined
// type's span operator directly. Two literal forms emit as an @string instead, and then meet the same
// pair of equally good operators a named untyped constant does (CS9342): a raw string that spans lines
// (`"""…"""u8.Raw()`, protobuf's multi-line descriptor text) and an interpreted string holding a raw
// byte (a byte-array @string).
type descName string

func (n descName) size() int { return len(n) }

func takeName(n descName) descName { return n }

func rawLiteralArm() {
	n := descName(`m
n`)

	// Comparisons on either side, a concatenation on either side and a compound assignment.
	fmt.Println(n == `m
n`, `m
n` == n, n != `x
y`)
	joined := n + `
z`
	prefixed := `a
` + n
	acc := n
	acc += `
w`
	fmt.Println(len(joined), len(prefixed), len(acc))

	// protobuf's internal/impl test splices two names into one descriptor text, and converts the result to
	// bytes: every raw piece spans lines, so each `+` in the chain is a site.
	text := []byte(`
name: "` + n + `"
type: "` + takeName(n) + `"
`)
	fmt.Println(len(text), string(text))

	// An ordering, a parenthesized literal, and a literal beside a constant of the type.
	const typed descName = "k"
	fmt.Println(n < `z
z`, n == (`m
n`), len(typed+`
t`), len(typed+"\xff"), len(takeName(typed+`
u
`)))

	// Slots that convert implicitly already: a switch label, a struct field, a map key, an argument and an
	// assignment.
	switch n {
	case `m
n`:
		fmt.Println("case multi-line")
	}
	type holder struct{ name descName }
	h := holder{name: `r
s`}
	names := map[descName]int{`k
l`: 3}
	var assigned descName
	assigned = `p
q`
	fmt.Println(h.name.size(), names[`k
l`], takeName(`u
v`).size(), assigned.size())

	// An interpreted literal with a raw byte.
	b := descName("\xff")
	fmt.Println(b == "\xff", "\xfe" != b, len(b+"\xfd"), len("\xfc"+b))
	b += "\xfb"
	fmt.Println(len(b))
}
