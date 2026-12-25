package main

import "fmt"

type pt struct{ x int }

type kind int

func (k kind) String() string { return "k" }

type impl struct{}

func (impl) At() pt          { return pt{7} }
func (impl) Do(k kind) error { fmt.Println(k); return nil }

var hook interface {
	At() pt
	Do(kind) error
} = impl{}

var tab = []struct {
	P pt
	K kind
}{{pt{1}, 2}}

func takes(r interface{ At() pt }) int { return r.At().x }

type hidden struct{}

func (hidden) Get() struct{ Q pt } { return struct{ Q pt }{pt{3}} }

var q struct{ Q pt }

var sp struct {
	B uint8
	A interface{}
}

func main() {
	Spell(sp)
	q = hidden{}.Get()
	fmt.Println(q, takes(hook), Rows(tab), Use(hook), Holder{R: impl{}}.R.At())
	var h hidden
	fmt.Println(any(h.Get()) == any(q))
}
