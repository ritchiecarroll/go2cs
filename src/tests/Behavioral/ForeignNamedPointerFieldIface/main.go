package main

import (
	"fmt"
	"io"

	"ForeignNamedPointerFieldIface/innerlib"
	"ForeignNamedPointerFieldIface/plib"
)

// A NAMED pointer field spelled like its type (`Writer *innerlib.Writer`) is not a pointer embed. The plib structs are
// FOREIGN here, converted to io.Writer in this package: P1 is the shape that was forwarded to the named field (its
// Write is promoted from an interface embed), and P2, P3 and P4 are the controls for a pointer embed, a value embed
// and the struct's own method. L1, L2 and L3 are the same three embed shapes declared in this package.

type L1 struct {
	Writer *innerlib.Writer
	innerlib.WI
}

type L2 struct {
	Writer *innerlib.Writer
	*innerlib.Inner
}

type L3 struct {
	Writer *innerlib.Writer
	innerlib.Inner
}

func write(w io.Writer, s string) { w.Write([]byte(s)) }

func main() {
	p1, in1 := plib.NewP1()
	write(p1, "abc")
	fmt.Println("P1 inner", in1.N(), "named", p1.Writer.N())

	p2 := plib.NewP2()
	write(p2, "abcd")
	fmt.Println("P2 inner", p2.Inner.N(), "named", p2.Writer.N())

	p3 := plib.NewP3()
	write(p3, "abcde")
	fmt.Println("P3 inner", p3.Inner.N(), "named", p3.Writer.N())

	p4 := plib.NewP4()
	write(p4, "ab")
	i, k := p4.Counts()
	fmt.Println("P4 inner", i, "named", k)

	lin := new(innerlib.Inner)
	l1 := &L1{Writer: new(innerlib.Writer), WI: lin}
	write(l1, "abc")
	fmt.Println("L1 inner", lin.N(), "named", l1.Writer.N())

	l2 := &L2{Writer: new(innerlib.Writer), Inner: new(innerlib.Inner)}
	write(l2, "abcd")
	fmt.Println("L2 inner", l2.Inner.N(), "named", l2.Writer.N())

	l3 := &L3{Writer: new(innerlib.Writer)}
	write(l3, "abcde")
	fmt.Println("L3 inner", l3.Inner.N(), "named", l3.Writer.N())
}
