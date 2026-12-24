// Go boxes a value that has no address, such as a byte of a string or a field of a map's element, at its place among
// the calls of a statement, so it holds what the operand was before the calls to its right. Any other operand is read
// after the calls. go2cs asks for the type each operand is converted to, and two places did not have it:
//
//	append([]any{}, s[0], set())                an argument of append is converted to the slice's element
//	func() (any, any) { return s[0], set() }    a return in a function literal returns the literal's results
//
// Both held the byte of the new string. A literal's return also read the types of the function around it, where that one
// has as many results.
package main

import (
	"errors"
	"fmt"
)

type shape struct {
	b    bool
	n    int
	c    complex128
	u    byte
	in   inner
	name string
}

type inner struct{ x, y int }

type speaker interface{ speak() string }

type small byte

func (s small) speak() string { return fmt.Sprint("small ", byte(s)) }
func (i inner) speak() string { return fmt.Sprint("inner ", i.x, i.y) }

var (
	text  string
	flag  bool
	num   int
	cplx  complex128
	one   shape
	byKey map[string]shape
	flags map[string]bool
	array [2]byte
	loud  map[string]inner
	quiet map[string]small
	ptr   *shape
)

func reset() {
	text, flag, num, cplx = "abc", false, 1, 1+2i
	one = shape{b: false, n: 1, c: 1 + 2i, u: 1, in: inner{1, 2}, name: "old"}
	byKey = map[string]shape{"k": one}
	flags = map[string]bool{"k": false}
	array = [2]byte{1, 2}
	loud = map[string]inner{"k": {1, 2}}
	quiet = map[string]small{"k": 1}
	ptr = &shape{n: 1, u: 1}
}

//go:noinline
func set() string {
	text, flag, num, cplx = "zyx", true, 9, 9+8i
	one = shape{b: true, n: 9, c: 9 + 8i, u: 9, in: inner{9, 8}, name: "new"}
	byKey["k"] = one
	flags["k"] = true
	array = [2]byte{9, 8}
	loud["k"] = inner{9, 8}
	quiet["k"] = 9
	ptr = &shape{n: 9, u: 9}
	return "set"
}

//go:noinline
func setSpeaker() speaker { set(); return small(200) }

//go:noinline
func setError() error { set(); return errors.New("set") }

//go:noinline
func setNumber() int { set(); return 77 }

//go:noinline
func setByte() byte { set(); return 77 }

func appends() {
	line := func(name string, values []any) { fmt.Println("append", name, values); reset() }
	reset()

	line("string byte", append([]any{}, text[0], set()))
	line("bool of a map", append([]any{}, flags["k"], set()))
	line("not", append([]any{}, !flag, set()))
	line("comparison", append([]any{}, num == 1, set()))
	line("complex", append([]any{}, -cplx, set()))
	line("complex sum", append([]any{}, cplx+1, set()))
	line("map element", append([]any{}, byKey["k"], set()))
	line("map element's fields", append([]any{}, byKey["k"].b, byKey["k"].c, byKey["k"].u, byKey["k"].in, set()))
	line("byte arithmetic", append([]any{}, array[0]+1, set()))
	line("conversion", append([]any{}, small(array[0]), inner(one.in), set()))

	// These have an address, or are not boxed by one: read after the call.
	line("variables", append([]any{}, flag, num, cplx, text, set()))
	line("fields", append([]any{}, one.b, one.n, one.c, one.u, one.in, one.name, set()))
	line("elements", append([]any{}, array[0], array[1], ptr.n, ptr.u, set()))
	line("int and string of a map", append([]any{}, byKey["k"].n, byKey["k"].name, num+1, text+"!", set()))

	line("after the call", append([]any{}, set(), text[0], flags["k"]))
	line("between calls", append([]any{}, text[0], set(), text[0], setNumber(), text[0]))
	line("base", append([]any{text[1]}, text[0], set()))
	line("nested", append(append([]any{}, text[0], set()), text[0], setNumber()))
	line("nested, one call", append(append([]any{}, text[0]), text[1], set()))
	line("converted", append([]any{}, any(text[0]), set()))
	line("in a call's argument", append([]any{}, fmt.Sprint(text[0], set()), text[0], setNumber()))

	// A spread hands its slice over, and no element is converted.
	some := []any{text[0], flag}
	line("spread", append(some, some...))
	line("spread beside a call", append(append(some[:1:1], text[0], set()), some...))
	letters := append([]byte{text[0]}, text...)
	fmt.Println("append bytes of a string", letters, string(append(letters[:1:1], set()...)), text[0])
	reset()

	// No conversion: the element is the operand's own type.
	fmt.Println("append bytes", append([]byte{}, text[0], setByte()))
	reset()
	fmt.Println("append bools", append([]bool{}, flags["k"], set() == "set"))
	reset()
	fmt.Println("append structs", append([]shape{}, byKey["k"], shape{name: set()}))
	reset()
}

type anys []any

type list[T any] []T

func (l *list[T]) add(value, last T) { *l = append(*l, value, last) }

func elements[T any](first map[string]T, last func() T) []T { return append([]T{}, first["k"], last()) }

func interfaces() {
	line := func(name string, values []speaker) {
		fmt.Print("speakers ", name, ":")

		for _, value := range values {
			fmt.Print(" ", value.speak(), ";")
		}

		fmt.Println()
		reset()
	}

	line("byte of a string", append([]speaker{}, small(text[0]), setSpeaker()))
	line("map elements", append([]speaker{}, loud["k"], quiet["k"], setSpeaker()))
	line("field", append([]speaker{}, one.in, byKey["k"].in, setSpeaker()))

	var named anys
	named = append(named, text[0], set())
	fmt.Println("named slice", named)
	reset()
	fmt.Println("generic elements", elements(flags, func() bool { return set() == "set" }))
	reset()

	var l list[any]
	l.add(text[0], set())
	l = append(l, text[0], set())
	fmt.Println("generic slice", l)
	reset()

	var errs []error
	errs = append(errs, code(text[0]), setError())
	fmt.Println("errors", errs)
	reset()
}

type code byte

func (c code) Error() string { return fmt.Sprint("code ", byte(c)) }

func show(name string, values ...any) { fmt.Println("return", name, values); reset() }

// The function around the literals has as many results as they have, of other types.
func otherResults() (byte, string) {
	a, b := func() (any, any) { return text[0], set() }()
	show("in a function of bytes", a, b)
	return text[0], set()
}

// Here the literals are the ones that convert nothing.
func anyResults() (any, any) {
	a, b := func() (byte, string) { return text[0], set() }()
	show("bytes in a function of any", a, b)
	c, d := func() (bool, int) { return flags["k"], setNumber() }()
	show("bool in a function of any", c, d)
	return text[0], set()
}

func literals() {
	a, b := func() (any, any) { return text[0], set() }()
	show("in a literal", a, b)

	var c, d, e any
	c, d, e = func() (any, any, any) { return flags["k"], byKey["k"].c, set() }()
	show("three results", c, d, e)

	c, d = func() (any, any) { return one.in, set() }()
	show("with an address", c, d)

	s, err := func() (speaker, error) { return small(text[0]), setError() }()
	show("interfaces with methods", s.speak(), err)

	a, b = func() (any, any) {
		x, y, z := func() (byte, any, any) { return text[0], text[1], set() }()
		show("literal in a literal", x, y, z)
		p, q := func() (any, string) { return text[0], set() }()
		show("literal in a literal, two", p, q)
		return text[2], set()
	}()
	show("the outer literal", a, b)

	a, b = otherResults()
	show("of the function of bytes", a, b)
	a, b = anyResults()
	show("of the function of any", a, b)

	named := func() (first, second any) { return text[0], set() }
	a, b = named()
	show("named results", a, b)
	a, b = func() (first any, second any) {
		defer func() { second = fmt.Sprint(first, " then ", second) }()
		return text[0], set()
	}()
	show("named results and a defer", a, b)
	a, b = func() (first any, second string) {
		first, second = text[0], set()
		return
	}()
	show("a bare return", a, b)

	done := make(chan struct{})
	go func() {
		defer close(done)
		x, y := func() (any, any) { return text[0], set() }()
		show("in a goroutine", x, y)
	}()
	<-done

	func() {
		defer func() {
			x, y := func() (any, any) { return text[0], set() }()
			show("in a deferred literal", x, y)
		}()
	}()
	reset()

	func() {
		defer func() {
			stopped := recover()
			x, y := func() (any, any) { return stopped == "stop" && !flag, set() }()
			show("in a recover", x, y)
		}()
		panic("stop")
	}()

	a, b = func(byKey map[string]shape) (any, any) {
		for range byKey {
			if num == 1 {
				return byKey["k"].b, set()
			}
		}
		return nil, nil
	}(byKey)
	show("inside a loop", a, b)

	show("passed on", fmt.Sprint(func() (any, any) { return text[0], set() }()))

	single := func() any { return append([]any{}, text[0], set()) }
	show("append in a literal", single())
	results := func() ([]any, any) { return append([]any{}, text[0]), set() }
	x, y := results()
	show("append beside a call", x, y)
}

var packageLiteral = func() (any, any) { return text[0], set() }

type holder struct{ pick func() (any, any) }

func (h holder) results() (int, error) {
	a, b := func() (any, error) { return text[0], setError() }()
	show("in a method", a, b)
	a, c := h.pick()
	show("of a field", a, c)
	return 0, nil
}

func main() {
	appends()
	interfaces()
	literals()

	a, b := packageLiteral()
	show("of a package variable", a, b)
	holder{func() (any, any) { return flags["k"], set() }}.results()
}
