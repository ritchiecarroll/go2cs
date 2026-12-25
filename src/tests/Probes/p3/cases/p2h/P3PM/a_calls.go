package main

import (
	"fmt"

	"P3PM/lib/plib"
)

type EarlyNamer interface{ String() string }

type early interface {
	String() string
	Extra() int
}

func toE[T early](x T) EarlyNamer   { return x }
func toNamer[T big](x T) Namer      { return x }
func toStr[T big](x T) fmt.Stringer { return x }
func toLib[T big](x T) plib.Namer   { return x }
func toPriv[T big](x T) namer       { return x }
func toTwin[T big](x T) twin        { return x }
func toLate[T late](x T) Namer      { return x }
func toWide[T wider](x T) big       { return x }
func toEmb[T embBig](x T) Namer     { return x }
func hand[T big](x T) string        { return plib.Own(x) }
func show(n Namer) string           { return "show:" + n.String() }
func viaVar[T big](x T) string {
	var n Namer = x
	var s fmt.Stringer = x
	return show(x) + n.String() + s.String()
}

func local[T big](x T) string {
	type loc interface{ String() string }
	var l loc = x
	return l.String()
}

func calls() {
	s := small(3)
	fmt.Println(toE(s).String(), toNamer(s).String(), toStr(s).String(), toLib(s).String(), toPriv(s).String(), toTwin(s).Extra())
	fmt.Println(toLate(s).String(), toWide(s).Extra(), toEmb(s).String(), viaVar(s), local(s), hand(s))
	var b big = s
	fmt.Println(toNamer(b) == Namer(s), toNamer(b) == toNamer(s), toStr(b) == fmt.Stringer(s))
	fmt.Printf("%T %T %T\n", toNamer(s), toStr(b), toLib(s))
	var nb big
	fmt.Println(toNamer(nb) == nil, toStr(nb) == nil, toLib(nb) == nil)
}
