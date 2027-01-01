// SwitchStringLabels guards the string labels of a switch over a defined string type and over an interface: a literal label
// is compared as the bytes it is, and one whose type matters keeps its type.
package main

import (
	"compress/flate"
	"fmt"
)

type verb string

type other string

type loud string

func (l loud) String() string { return "loud " + string(l) }

type kind byte

type wide rune

const (
	list  verb   = "list"
	plain        = "plain"
	typed string = "typed"
)

func defined(v verb) string {
	switch v {
	case "get", "head":
		return "read"
	case "":
		return "empty"
	case `raw "text"`:
		return "raw"
	case "é\n\x00z":
		return "escaped"
	case "\xff\xfe":
		return "bytes"
	case ("paren"):
		return "paren"
	case list:
		return "list"
	case plain:
		return "plain"
	case "a" + "b":
		return "sum"
	case verb("own"):
		return "own"
	}
	return "none"
}

func through(v verb) (out string) {
	switch v {
	case "one":
		out += "one "
		fallthrough
	case "two", "deux":
		out += "two "
		fallthrough
	default:
		out += "rest"
	case "three":
		out += "three"
	}
	return
}

func held(v any) string {
	switch v {
	case "get", "head":
		return "read"
	case "":
		return "empty"
	case `raw "text"`:
		return "raw"
	case "\xff\xfe":
		return "bytes"
	case verb("get"):
		return "a verb"
	case list:
		return "list"
	case plain:
		return "plain"
	case typed:
		return "typed"
	case "a" + "b":
		return "sum"
	case 1:
		return "one"
	case nil:
		return "nil"
	}
	return "none"
}

func heldThrough(v any) (out string) {
	switch v {
	case "one":
		out += "one "
		fallthrough
	case "two":
		out += "two"
	}
	return
}

func small(k kind, w wide) string {
	out := ""
	switch k {
	case 'a', 'b':
		out += "letter "
	case 7:
		out += "seven "
	}
	switch w {
	case 'é':
		out += "accent"
	case 8364:
		out += "euro"
	}
	return out
}

func generic[T ~string](v T) string {
	switch v {
	case "get":
		return "get"
	case "":
		return "empty"
	}
	return "none"
}

func boxed[T comparable](v T) string {
	switch any(v) {
	case "get":
		return "get"
	case 2:
		return "two"
	}
	return "none"
}

type record struct {
	verb verb
	any  any
}

func fields(r *record, m map[string]verb) string {
	out := ""
	switch r.verb {
	case "get":
		out += "verb "
	}
	switch r.any {
	case "get":
		out += "any "
	}
	switch m["k"] {
	case "get":
		out += "map "
	case "":
		out += "no key "
	}
	switch calls++; next() {
	case "nothing":
	case "get":
		out += "call"
	}
	return out
}

var calls int

func next() verb {
	calls++
	return "get"
}

func main() {
	for _, v := range []verb{"get", "head", "", `raw "text"`, "é\n\x00z", "\xff\xfe", "paren", "list", "plain", "ab", "own", "ge", "gets", "GET"} {
		fmt.Printf("%q %s | ", string(v), defined(v))
	}
	fmt.Println()
	fmt.Println(through("one"), "|", through("two"), "|", through("deux"), "|", through("three"), "|", through("four"))

	text := "namespace get"
	var failing error = flate.InternalError("get")
	var stringer fmt.Stringer = loud("get")
	var nothing error
	var pointer *verb
	for _, v := range []any{"get", text[10:], "head", "", text[:0], `raw "text"`, "\xff\xfe", verb("get"), verb("head"), other("get"), list, "list", "plain",
		"typed", "ab", 1, int32(1), 'g', byte('g'), nil, nothing, pointer, []byte("get"), [3]byte{'g', 'e', 't'}, failing, stringer, true, 2.5, struct{ s string }{"get"}} {
		fmt.Printf("%T %s | ", v, held(v))
	}
	fmt.Println()
	fmt.Println(heldThrough("one"), "|", heldThrough("two"), "|", heldThrough(verb("one")), "|", heldThrough(nil), "|")
	fmt.Println(small('a', 'é'), small(7, '€'), small(98, 'x'), small(0, 0))
	fmt.Println(generic("get"), generic(verb("get")), generic(other("")), generic(verb("x")))
	fmt.Println(boxed("get"), boxed(verb("get")), boxed(2), boxed(int64(2)), boxed[any]("get"))
	fmt.Println(fields(&record{"get", "get"}, map[string]verb{"k": "get"}), fields(&record{"x", verb("get")}, nil), calls)
}
