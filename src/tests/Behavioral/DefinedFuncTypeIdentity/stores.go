package main

import (
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"DefinedFuncTypeIdentity/hooks"
)

// Width, Sprinter and Failer are defined func types without methods, as a library's option struct declares them.
type Width func(string) int

type Sprinter func(format string, args ...any) string

type Failer func(format string, args ...any) error

type options struct {
	Width  Width
	Format Sprinter
	Fail   Failer
}

// A package variable takes a library function, plainly, blank and as part of a literal.
var measure Width = utf8.RuneCountInString

var _ Sprinter = fmt.Sprintf

var preset = options{Width: utf8.RuneCountInString, Format: fmt.Sprintf}

func (o *options) defaults() {
	if o.Width == nil {
		o.Width = utf8.RuneCountInString
	}
	if o.Format == nil {
		o.Format = fmt.Sprintf
	}
	if o.Fail == nil {
		o.Fail = fmt.Errorf
	}
}

func widthOf() Width { return utf8.RuneCountInString }

func widthAnd() (Width, error) { return utf8.RuneCountInString, nil }

func namedWidth() (w Width, n int) { w = utf8.RuneCountInString; n = 1; return }

func apply(w Width) int { return w("héé") }

func bytesOf(s string) int { return len(s) }

func each(yield func(func(string) int) bool) { yield(bytesOf) }

type counted int

func (c counted) plus(s string) int { return int(c) + len(s) }

type methodWidth func(counted, string) int

// storeValues puts func values into variables of a defined func type through every kind of store. A library function
// such as fmt.Sprintf is a delegate VALUE in C#, a declared function a method group, and a variable of the unnamed type
// a delegate of another type.
func storeValues() {
	var o options
	o.defaults()
	wrapped := o.Fail("wrapped: %w", io.EOF)
	fmt.Println("options", o.Width("é"), o.Format("%03d", 7), wrapped, errors.Is(wrapped, io.EOF))
	fmt.Println("package", measure("héé"), preset.Width("é"), preset.Format("%x", 255))

	r, err := widthAnd()
	n, one := namedWidth()
	fmt.Println("results", widthOf()("é"), r("éé"), err, n("ééé"), one)

	plain := bytesOf
	var unnamed func(string) int = bytesOf
	var none func(string) int
	var l Width = utf8.RuneCountInString
	p := &l
	*p = utf8.RuneCountInString
	fmt.Println("variable", l("é"), (*p)("éé"))

	list := []Width{utf8.RuneCountInString, nil, plain}
	list[1] = utf8.RuneCountInString
	list = append(list, utf8.RuneCountInString, unnamed)
	arr := [...]Width{1: utf8.RuneCountInString, 2: unnamed}
	arr[0] = (utf8.RuneCountInString)
	table := map[string]Width{"r": utf8.RuneCountInString, "b": unnamed}
	table["s"] = utf8.RuneCountInString
	fmt.Println("elements", list[0]("é"), list[1]("é"), list[2]("é"), list[3]("é"), list[4]("é"), arr[0]("é"), arr[1]("é"), arr[2]("é"), table["r"]("é"), table["b"]("é"), table["s"]("é"))

	// A map held in a map.
	nested := map[string]map[int]Width{"x": {}}
	nested["x"][0] = utf8.RuneCountInString
	nested["x"][1] = plain
	nested["x"][2] = unnamed
	nested["x"][3] = counted(10).plus
	nested["x"][4] = bytesOf
	nested["x"][5] = none
	nested["x"][6] = func(s string) int { return -len(s) }
	methods := map[int]map[int]methodWidth{0: {}}
	methods[0][0] = counted.plus
	back := map[int]map[int]func(string) int{0: {}}
	back[0][0] = l
	fmt.Println("nested", nested["x"][0]("é"), nested["x"][1]("é"), nested["x"][2]("é"), nested["x"][3]("é"), nested["x"][4]("é"), nested["x"][5] == nil, nested["x"][6]("é"), methods[0][0](20, "é"), back[0][0]("é"))

	ch := make(chan Width, 2)
	ch <- utf8.RuneCountInString
	select {
	case ch <- utf8.RuneCountInString:
	default:
	}
	fmt.Println("channel", (<-ch)("é"), (<-ch)("éé"))

	var x Width
	var f Sprinter
	x, f = utf8.RuneCountInString, fmt.Sprintf
	fmt.Println("tuple", x("é"), f("%q", "q"))

	// A short declaration that reuses a variable assigns it.
	x, two := unnamed, 2
	fmt.Println("declared again", x("é"), two)
	x, three := utf8.RuneCountInString, 3
	fmt.Println("declared again", x("é"), three)

	// A range clause that assigns a variable.
	for _, x = range []func(string) int{bytesOf, nil, utf8.RuneCountInString} {
		fmt.Print("range ", x == nil, " ")
	}
	for _, x = range map[string]func(string) int{"b": bytesOf} {
		fmt.Print("map ", x("é"), " ")
	}
	for x = range each {
		fmt.Print("func ", x("é"), " ")
	}
	fs := make(chan func(string) int, 1)
	fs <- bytesOf
	close(fs)
	for x = range fs {
		fmt.Print("channel ", x("é"))
	}
	fmt.Println()

	// A function literal called where it stands.
	func(w Width) { fmt.Println("literal", w("é")) }(utf8.RuneCountInString)
	func(w Width, tag string) { fmt.Println(tag, w("é")) }(unnamed, "literal two")
	func(w Width) { fmt.Println("literal nil", w == nil) }(none)
	func(m methodWidth) { fmt.Println("literal method", m(1, "ab")) }(counted.plus)
	func(g func(string) int) { fmt.Println("literal back", g("é")) }(l)
	func() { defer func(w Width) { fmt.Println("deferred", w("é")) }(utf8.RuneCountInString) }()
	fmt.Println("argument", apply(utf8.RuneCountInString), apply(unnamed), apply(bytesOf))

	h := hooks.Text(utf8.RuneCountInString)
	h = utf8.RuneCountInString
	fmt.Println("foreign", h("éé"))
}
