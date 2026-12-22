package main

import "fmt"

type names []string

type nameArr [4]string

type gridArr [3][2]int

type shape interface{ sides() int }

type polygon int

func (p polygon) sides() int { return int(p) }

type shapes []shape

const last int = 2

// definedArm is a keyed literal of a defined slice or array type. The type's constructor wraps the inner literal, which
// takes the same form an unnamed type's does. With a key that is a constant and not a literal, that form was a C# array
// initializer holding `[key] = value`, which does not compile; nor did a literal key in a defined slice of arrays.
func definedArm() {
	n := names{1: "x"}
	n[0] = "w"
	fmt.Println(n, names{second: "x"}, names{last: "z", 0: "y"}, nameArr{second: "x"}, nameArr{last: "z", "end"})

	g := grid{second: {1, 2}}
	g[0][1] = 9
	h := grid{last: {1, 2}, 0: {3, 4}}
	h[1][1] = 9
	x := gridArr{second: {1, 2}}
	x[2][0] = 9
	fmt.Println(g, h, x)

	p := &grid{last: {1, 2}}
	p2 := map[string]grid{"q": {second: {5, 6}}}
	p2["q"][0][0] = 4
	fmt.Println(*p, p2, []grid{{second: {5, 6}}, {1: {5, 6}}}, grid{low: {1, 2}, mid: {3, 4}})

	s := shapes{last: polygon(5), 0: polygon(3)}
	fmt.Println(len(s), s[0].sides(), s[1] == nil, s[last].sides())
}
