package main

import "fmt"

var log []string

func note(s string) {
	if len(log) < 200 {
		log = append(log, s)
	}
}

func flush(label string) {
	fmt.Println(label, log)
	log = nil
}

func g() (int, int)      { note("g"); return 1, 2 }
func f(a, b int) int     { note("f"); return a + b }
func h() int             { note("h"); return 3 }
func ok(a, b int) bool   { note("ok"); return a < b }
func wrap(a, b int) any  { note("wrap"); return a + b }
func b8(a, b int) uint8  { note("b8"); return uint8(a+b) + 97 }
func one(v int) any      { return v }

type Color int

const Red Color = 3

func col(a, b int) Color { note("col"); return Color(a + b) }

func main() {
	// a: an interface tag against integer constants, no spread
	var a any = 3
	switch a {
	case 3:
		note("int three")
	case "3":
		note("string")
	default:
		note("default")
	}
	flush("a any tag, no spread")
	switch one(3) {
	case 3:
		note("int three")
	default:
		note("default")
	}
	flush("a2 any call tag")
	var u any = uint8(3)
	switch u {
	case 3:
		note("WRONG: an int case matched a uint8")
	case uint8(3):
		note("uint8 three")
	}
	flush("a3 any holding uint8")

	// b: tagless cases
	switch {
	case f(g()) == 4:
		note("no")
	case ok(g()):
		note("ok")
	}
	flush("b tagless")

	// c: a tagged case with a spread inside a larger expression
	switch h() {
	case f(g()) + 1:
		note("no")
	case f(g()):
		note("three")
	}
	flush("c case expr")

	// d: type switch guards
	switch v := wrap(g()).(type) {
	case int:
		note(fmt.Sprint("int ", v))
	}
	flush("d type switch")
	switch wrap(g()).(type) {
	case string:
		note("string")
	default:
		note("default")
	}
	flush("d2 type switch, no binding")

	// e: two inits of one name
	switch x := h(); f(g()) + x {
	case 6:
		note("six")
	}
	switch x := h() + 1; f(g()) + x {
	case 7:
		note("seven")
	}
	flush("e two inits")

	// f: a uint8 tag that wraps, a named tag
	switch b8(g()) + 200 {
	case 44:
		note("wrapped to 44")
	case 100:
		note("no")
	}
	flush("f uint8")
	switch col(g()) {
	case Red:
		note("red")
	}
	flush("g named")
}
