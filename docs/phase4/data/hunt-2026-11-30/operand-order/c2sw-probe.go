package main

import "fmt"

var log []string

func note(s string) {
	if len(log) < 200 {
		log = append(log, s)
	}
}

func flush(label string, v any) {
	fmt.Println(label, v, log)
	log = nil
}

type T struct{ n int }

func (t T) m(a, b int) int { note("m"); return a + b + t.n }

var s = []int{1, 2, 3}

func g() (int, int)        { note("g"); s[0] = 5; return 1, 2 }
func f(a, b int) int       { note("f"); return a + b }
func h() int               { note("h"); return 3 }
func c1() int              { note("c1"); return 9 }
func c2() int              { note("c2"); return 3 }
func wrap(a, b int) any    { note("wrap"); return a + b }
func name(a, b int) string { note("name"); return fmt.Sprint(a + b) }
func mk() T                { note("mk"); return T{10} }
func ok(a, b int) bool     { note("ok"); return a < b }
func ptr(a, b int) *T      { note("ptr"); return &T{a + b} }

func ret() int {
	switch f(g()) {
	case 3:
		return 30
	}
	return 0
}

func main() {
	// 1: an init statement runs before the tag
	switch x := h(); f(g()) + x {
	case 6:
		note("six")
	}
	flush("1 init", 0)

	// 2: an init that is a plain call
	switch h(); f(g()) {
	case 3:
		note("three")
	}
	flush("2 init call", 0)

	// 3: case expressions are calls, run in order until one matches
	switch f(g()) {
	case c1():
		note("nine")
	case c2():
		note("three")
	case c1():
		note("never")
	}
	flush("3 case calls", 0)

	// 4: a labeled switch in a loop, with break and continue
loop:
	for i := 0; i < 2; i++ {
	sw:
		switch f(g()) + i {
		case 3:
			note("three")
			break sw
		case 4:
			note("four")
			continue loop
		}
		note("after")
	}
	flush("4 labeled", 0)

	// 5: an interface tag, a pointer tag, a bool tag, a string tag
	switch wrap(g()) {
	case 3:
		note("any three")
	case "3":
		note("any string")
	}
	flush("5 any tag", 0)
	p := ptr(g())
	log = nil
	switch ptr(g()) {
	case p:
		note("same")
	case nil:
		note("nil")
	default:
		note("other")
	}
	flush("6 pointer tag", 0)
	switch ok(g()) {
	case true:
		note("true")
	case false:
		note("false")
	}
	flush("7 bool tag", 0)
	switch name(g()) {
	case "3":
		note("three")
	default:
		note("default")
	}
	flush("8 string tag", 0)

	// 9: the tag reads a slice the spread writes
	s[0] = 1
	switch s[0] + f(g()) {
	case 4:
		note("four: s read first")
	case 8:
		note("eight: s read after g")
	}
	flush("9 read beside", 0)

	// 10: method call receiver, nested spread, short circuit
	switch mk().m(g()) {
	case 13:
		note("thirteen")
	}
	flush("10 method", 0)
	switch f(f(g()), h()) {
	case 6:
		note("six")
	}
	flush("11 nested", 0)
	switch h() > 5 && ok(g()) {
	case false:
		note("false, g not run")
	}
	flush("12 and", 0)

	// 13: a spread inside a literal in the tag is not evaluated ahead
	switch func() int { return f(g()) }() {
	case 3:
		note("three")
	}
	flush("13 literal", 0)

	// 14: return inside, default first, no match
	flush("14 return", ret())
	switch f(g()) {
	default:
		note("default")
	case 99:
		note("no")
	}
	flush("15 default first", 0)

	// 16: tagless switch with a spread in a case
	switch {
	case h() > 5:
		note("no")
	case f(g()) == 3:
		note("three")
	case f(g()) == 4:
		note("never")
	}
	flush("16 tagless", 0)

	// 17: a spread in a case of a tagged switch
	switch h() {
	case 3:
		note("three")
	case f(g()):
		note("never")
	}
	flush("17 case spread", 0)

	// 18: type switch guard
	switch v := wrap(g()).(type) {
	case int:
		note(fmt.Sprint("int ", v))
	case string:
		note("string")
	}
	flush("18 type switch", 0)

	// 19: two switches in one block, and a nested one
	switch f(g()) {
	case 3:
		switch f(g()) + 1 {
		case 4:
			note("inner four")
		}
	}
	flush("19 nested switch", 0)

	// 20: in a deferred literal and a go literal
	done := make(chan bool)
	go func() {
		switch f(g()) {
		case 3:
			note("go three")
		}
		done <- true
	}()
	<-done
	flush("20 go literal", 0)
}
