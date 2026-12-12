// A local declared inside a func literal that is part of a package-level var initializer, written through
// its own address. A pointer, interface, slice, map, chan or func local must take its heap box there just as
// it does in a function declaration, or the write through &local lands in a copy and is lost. The int and
// struct locals are the controls: a value local was always boxed.
package main

import (
	"encoding/json"
	"fmt"
)

type namedPtr *int

type named struct{ n int }

func setAny(p *any)             { *p = 42 }
func setPtr(pp **int)           { x := 7; *pp = &x }
func setNamedPtr(pp *namedPtr)  { x := 8; *pp = &x }
func setErr(p *error)           { *p = fmt.Errorf("boom") }
func grow(p *[]int)             { *p = append(*p, 1, 2, 3) }
func makeMap(p *map[string]int) { *p = map[string]int{"x": 1} }
func setFunc(p *func() int)     { *p = func() int { return 9 } }
func makeChan(p *chan int)      { *p = make(chan int, 2) }
func setInt(p *int)             { *p = 5 }
func setNamed(p *named)         { p.n = 6 }

type setter struct{ val any }

func (s setter) put(p *any) { *p = s.val }

// A table of func literals, the shape of a test table.
var cases = []struct {
	name string
	f    func() string
}{
	{"any", func() string { var v any; setAny(&v); return fmt.Sprint(v) }},
	{"ptr", func() string { var p *int; setPtr(&p); return fmt.Sprint(*p) }},
	{"namedptr", func() string { var q namedPtr; setNamedPtr(&q); return fmt.Sprint(*q) }},
	{"error", func() string { var err error; setErr(&err); return fmt.Sprint(err) }},
	{"json", func() string {
		var v interface{}
		if err := json.Unmarshal([]byte(`{"a":1}`), &v); err != nil {
			return err.Error()
		}
		return fmt.Sprint(v)
	}},
	{"nested", func() string {
		var v any
		g := func() { setAny(&v) }
		g()
		return fmt.Sprint(v)
	}},
	{"slice", func() string { var s []int; grow(&s); return fmt.Sprint(s) }},
	{"map", func() string { var m map[string]int; makeMap(&m); return fmt.Sprint(m) }},
	{"func", func() string { var f func() int; setFunc(&f); return fmt.Sprint(f()) }},
	{"chan", func() string { var c chan int; makeChan(&c); return fmt.Sprint(cap(c)) }},
	{"methodvalue", func() string { var v any; f := setter{"mv"}.put; f(&v); return fmt.Sprint(v) }},
	{"methodexpr", func() string { var v any; g := setter.put; g(setter{"me"}, &v); return fmt.Sprint(v) }},
	{"int", func() string { var n int; setInt(&n); return fmt.Sprint(n) }},
	{"struct", func() string { var s named; setNamed(&s); return fmt.Sprint(s.n) }},
}

// A single func var, initialized from a literal.
var single = func() string {
	var v any
	var p *int
	setAny(&v)
	setPtr(&p)
	return fmt.Sprint(v, " ", *p)
}

// A struct literal whose keyed field is the literal.
type holder struct{ f func() string }

var field = holder{f: func() string { var v any; var p *int; setAny(&v); setPtr(&p); return fmt.Sprint(v, " ", *p) }}

// A var whose initializer CALLS the literal: the value is computed during package initialization. The recover
// keeps a lost write from ending the program before main reports the other arms.
var computed = func() (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	var err error
	setErr(&err)
	return err.Error()
}()

// run reports one arm, a panic included, so a lost write in one arm does not hide the others.
func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+":", "panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

func main() {
	for _, c := range cases {
		run(c.name, c.f)
	}
	run("single", single)
	run("second", second)
	run("field", field.f)
	fmt.Println("computed:", computed)
}
