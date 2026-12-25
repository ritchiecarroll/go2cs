package main

import "fmt"

type PrinterHost interface {
	Pt(s struct{ X int }) struct{ Y string }
	Fn(f func(int) string) func() int
}

type SpecifierHost interface {
	Pt(s struct{ X int }) struct{ Y string }
	Fn(f func(int) string) func() int
	Dir() string
}

type EmitHost interface {
	PrinterHost
	SpecifierHost
}

type Small interface {
	Pt(s struct{ X int }) struct{ Y string }
	Fn(f func(int) string) func() int
}

type host struct{}

func (host) Pt(s struct{ X int }) struct{ Y string } { return struct{ Y string }{fmt.Sprint("y", s.X)} }
func (host) Fn(f func(int) string) func() int        { return func() int { return len(f(3)) } }
func (host) Dir() string                             { return "/src" }

func use(h Small) string { return h.Pt(struct{ X int }{4}).Y }

func main() {
	var h EmitHost = host{}
	fmt.Println(h.Pt(struct{ X int }{1}).Y, h.Fn(func(i int) string { return fmt.Sprint(i, i) })(), use(h), h.Dir())
}
