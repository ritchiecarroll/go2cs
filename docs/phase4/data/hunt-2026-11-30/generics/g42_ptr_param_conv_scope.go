package main

import (
	"fmt"
	"unsafe"
)

type P struct{ n int }

type Q P

type Shower interface{ Show() string }

func (p *P) Show() string { return fmt.Sprint("P", p.n) }

type PP *P

func toAny(v *P) any             { return any(v) }
func toIface(v *P) Shower        { return Shower(v) }
func toQ(v *P) *Q                { return (*Q)(v) }
func toUnsafe(v *P) uintptr      { return uintptr(unsafe.Pointer(v)) & 0 }
func toNamed(v *P) PP            { return PP(v) }
func toSame(v *P) *P             { return (*P)(v) }
func toAnyParen(v *P) any        { return any((v)) }
func toIfaceEmpty(v *P) interface{} { return interface{}(v) }
func toAnyNil(v *P) any          { return any(v) }
func useVal(v *P) int            { v.n++; return any(v).(*P).n }

func main() {
	p := &P{3}
	fmt.Println(toAny(p).(*P).n, toIface(p).Show(), toQ(p).n, toUnsafe(p), toNamed(p).n, toSame(p).n)
	fmt.Println(toAnyParen(p).(*P).n, toIfaceEmpty(p).(*P).n, toAnyNil(nil) == nil, toAnyNil(nil).(*P) == nil, useVal(p))
}
