package main

import "fmt"

type Str string
type Bl bool
type T struct{ N int }

func (t T) S(v ...Str)           { fmt.Println("S", t.N, v) }
func (t T) One(s Str)            { fmt.Println("One", t.N, s) }
func (t T) B(v ...Bl)            { fmt.Println("B", t.N, v) }
func (t T) OneB(b Bl)            { fmt.Println("OneB", t.N, b) }
func (t *T) P(v ...Str)          { fmt.Println("P", t.N, v) }
func (t T) N1(v ...*T)           { fmt.Println("N1", t.N, len(v)) }
func (t T) N2(v ...[]int)        { fmt.Println("N2", t.N, len(v), v[0] == nil) }
func (t T) N3(v ...error)        { fmt.Println("N3", t.N, len(v), v) }
func (t T) N4(v ...func())       { fmt.Println("N4", t.N, len(v), v[0] == nil) }
func (t T) N5(a []int, m ...any) { fmt.Println("N5", t.N, a == nil, m) }

func main() {
	t := T{1}
	p := &t
	func() { defer t.S("a", "b") }()
	func() { defer t.One("o") }()
	func() { defer t.B(true, false) }()
	func() { defer t.OneB(true) }()
	func() { defer p.P("c") }()
	func() { defer t.N1(nil, p) }()
	func() { defer t.N2(nil, []int{1}) }()
	func() { defer t.N3(nil, nil) }()
	func() { defer t.N4(nil) }()
	func() { defer t.N5(nil, "x", nil, 1) }()
	done := make(chan bool)
	func() { defer func() { go func() { t.S("g"); done <- true }() }() }()
	<-done
}
