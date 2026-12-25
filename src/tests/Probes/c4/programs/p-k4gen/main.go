package main

import (
	"fmt"
	"os"
	"strings"
)

type Opts struct{ F func() }

func (o Opts) Run() { o.F() }

type N interface{ Name() string }
type P struct{ s string }

func (p *P) Name() string { return p.s }

var pkg []*P

func each[T N](o Opts, xs []T) { for _, x := range xs { o.Run(); fmt.Print(x.Name(), " ") }; fmt.Println() }
func call(f func()) { f() }
func each2[T N](f func(), xs []T) { for _, x := range xs { call(f); fmt.Print(x.Name(), " ") }; fmt.Println() }
func wr()                       { pkg[1] = &P{"new"} }
func each3[T N](xs []T)          { for _, x := range xs { wr(); fmt.Print(x.Name(), " ") }; fmt.Println() }

func main() {
	xs := []*P{{"a"}, {"b"}}
	each(Opts{func() { xs[1] = &P{"new"} }}, xs)
	xs = []*P{{"a"}, {"b"}}
	each2(func() { xs[1] = &P{"new"} }, xs)
	pkg = []*P{{"a"}, {"b"}}
	each3(pkg)
	_ = os.Args
	_ = strings.ToUpper
}
