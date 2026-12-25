package main

import "fmt"

type Path string
type PathAlias = Path

type PrinterHost interface {
	Ref(p Path) string
}

type SpecifierHost interface {
	Ref(q PathAlias) string
	Dir() string
}

type EmitHost interface {
	PrinterHost
	SpecifierHost
}

type MayBeEmittedHost interface {
	Ref(p Path) string
}

type host struct{}

func (host) Ref(p Path) string { return "ref:" + string(p) }
func (host) Dir() string       { return "/src" }

func emit(h MayBeEmittedHost, p Path) string { return h.Ref(p) }

func main() {
	var h EmitHost = host{}
	fmt.Println(h.Ref("a.ts"), emit(h, "b.ts"), h.Dir())
}
