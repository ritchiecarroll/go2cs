package main

import (
	"fmt"
	"testing"

	"example.com/probe/lib"
)

type own struct{ lib.All }

func (*own) private() {}

type priv interface{ private() }
type both struct {
	testing.TB
	n int
}

func (both) private()     { fmt.Print("own private ") }
func (both) Name() string { return "both" }

type d struct{ both }
type tbp interface {
	testing.TB
	Extra() int
}
type ex struct{ testing.TB }

func (*ex) Extra() int { return 7 }

func isTB(v any) bool   { _, ok := v.(testing.TB); return ok }
func isPriv(v any) bool { _, ok := v.(priv); return ok }
func kind(v any) string {
	switch v := v.(type) {
	case *testing.T:
		return "T"
	case tbp:
		return "tbp " + fmt.Sprint(v.Extra())
	case testing.TB:
		return "TB " + v.Name()
	case priv:
		return "priv"
	}
	return "none"
}

func main() {
	a := &lib.All{N: "all"}
	o := &own{*a}
	lo := &lib.Own{All: *a}
	b := both{&testing.T{}, 1}
	fmt.Println(isTB(a), isTB(o), isTB(lo), isTB(b), isTB(&b), isTB(d{b}), isTB(&d{b}))
	fmt.Println(isPriv(a), isPriv(o), isPriv(lo), isPriv(b), isPriv(&b), isPriv(d{b}), isPriv(&testing.T{}), isPriv(ex{}))
	fmt.Println(lib.AskPriv(a), lib.AskPriv(o), lib.AskPriv(lo), lib.AskPriv(b), lib.AskPriv(lib.Tag{}), lib.AskPriv(&lib.Tag{}))
	fmt.Println(isTB(lib.Tag{}), isTB(&lib.Tag{}), isTB(lib.Emb{}), isTB(&lib.Emb{}), isTB(&testing.B{}), isTB(&testing.F{}), isTB(testing.T{}))
	fmt.Println(kind(a), "|", kind(o), "|", kind(b), "|", kind(&testing.T{}), "|", kind(&ex{}), "|", kind(d{b}), "|", kind(lib.Tag{}), "|", kind(lo))
	b.private()
	var p priv = b
	p.private()
	fmt.Println()
	var t testing.TB = &ex{&testing.T{}}
	fmt.Println(t.(tbp).Extra(), t.(interface{ Extra() int }).Extra())
	m := map[testing.TB]int{t: 1}
	fmt.Println(m[t], m[&ex{}], t == t)
	f := testing.TB.Name
	fmt.Println(f(b), f(d{b}))
	g := testing.TB(b).Name
	fmt.Println(g())
}
