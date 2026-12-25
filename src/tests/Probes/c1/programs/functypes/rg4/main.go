package main

import (
	"fmt"
	"reflect"
)

type C struct{}

func fpar([4]byte)                   {}
func (*C) Inpar(f func([4]byte))     {}
func (*C) Outpar() (f func([4]byte)) { return fpar }
func inpar(f func([4]byte))          {}
func outpar() (f func([4]byte))      { return fpar }

type Spar struct{ F func([4]byte) }

func fres() (r [4]byte)               { return }
func (*C) Inres(f func() [4]byte)     {}
func (*C) Outres() (f func() [4]byte) { return fres }
func inres(f func() [4]byte)          {}
func outres() (f func() [4]byte)      { return fres }

type Sres struct{ F func() [4]byte }

func fnpar(func([4]byte))                   {}
func (*C) Innpar(f func(func([4]byte)))     {}
func (*C) Outnpar() (f func(func([4]byte))) { return fnpar }
func innpar(f func(func([4]byte)))          {}
func outnpar() (f func(func([4]byte)))      { return fnpar }

type Snpar struct{ F func(func([4]byte)) }

func fnres(func() [4]byte)                   {}
func (*C) Innres(f func(func() [4]byte))     {}
func (*C) Outnres() (f func(func() [4]byte)) { return fnres }
func innres(f func(func() [4]byte))          {}
func outnres() (f func(func() [4]byte))      { return fnres }

type Snres struct{ F func(func() [4]byte) }

func frpar() func([4]byte)                   { return nil }
func (*C) Inrpar(f func() func([4]byte))     {}
func (*C) Outrpar() (f func() func([4]byte)) { return frpar }
func inrpar(f func() func([4]byte))          {}
func outrpar() (f func() func([4]byte))      { return frpar }

type Srpar struct{ F func() func([4]byte) }

func fsl([][4]byte)                   {}
func (*C) Insl(f func([][4]byte))     {}
func (*C) Outsl() (f func([][4]byte)) { return fsl }
func insl(f func([][4]byte))          {}
func outsl() (f func([][4]byte))      { return fsl }

type Ssl struct{ F func([][4]byte) }

func fptr(*[4]byte)                   {}
func (*C) Inptr(f func(*[4]byte))     {}
func (*C) Outptr() (f func(*[4]byte)) { return fptr }
func inptr(f func(*[4]byte))          {}
func outptr() (f func(*[4]byte))      { return fptr }

type Sptr struct{ F func(*[4]byte) }

func fmp(map[[4]byte]int)                   {}
func (*C) Inmp(f func(map[[4]byte]int))     {}
func (*C) Outmp() (f func(map[[4]byte]int)) { return fmp }
func inmp(f func(map[[4]byte]int))          {}
func outmp() (f func(map[[4]byte]int))      { return fmp }

type Smp struct{ F func(map[[4]byte]int) }

func frsl() [][4]byte                   { return nil }
func (*C) Inrsl(f func() [][4]byte)     {}
func (*C) Outrsl() (f func() [][4]byte) { return frsl }
func inrsl(f func() [][4]byte)          {}
func outrsl() (f func() [][4]byte)      { return frsl }

type Srsl struct{ F func() [][4]byte }

func show(n string, base reflect.Type, ts ...reflect.Type) {
	s := ""
	for _, t := range ts {
		if t == base {
			s += "="
		} else {
			s += "."
		}
	}
	fmt.Printf("%-5s %s %v\n", n, s, base)
}
func main() {
	c := &C{}
	show("par", reflect.TypeOf(fpar), reflect.TypeOf(func([4]byte) {}), reflect.TypeOf(inpar).In(0), reflect.TypeOf(outpar).Out(0), reflect.TypeOf(Spar{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inpar).In(0), reflect.TypeOf(c.Outpar).Out(0), reflect.ValueOf(c).MethodByName("Inpar").Type().In(0), reflect.TypeOf(func(f func([4]byte)) {}).In(0), reflect.ValueOf(outpar).Call(nil)[0].Type(), reflect.ValueOf(Spar{fpar}).Field(0).Type(), reflect.TypeOf((func([4]byte))(nil)), reflect.TypeFor[func([4]byte)](), reflect.TypeOf((*func([4]byte))(nil)).Elem(), reflect.TypeOf([]func([4]byte){}).Elem())
	show("res", reflect.TypeOf(fres), reflect.TypeOf(func() (r [4]byte) { return }), reflect.TypeOf(inres).In(0), reflect.TypeOf(outres).Out(0), reflect.TypeOf(Sres{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inres).In(0), reflect.TypeOf(c.Outres).Out(0), reflect.ValueOf(c).MethodByName("Inres").Type().In(0), reflect.TypeOf(func(f func() [4]byte) {}).In(0), reflect.ValueOf(outres).Call(nil)[0].Type(), reflect.ValueOf(Sres{fres}).Field(0).Type(), reflect.TypeOf((func() [4]byte)(nil)), reflect.TypeFor[func() [4]byte](), reflect.TypeOf((*func() [4]byte)(nil)).Elem(), reflect.TypeOf([]func() [4]byte{}).Elem())
	show("npar", reflect.TypeOf(fnpar), reflect.TypeOf(func(func([4]byte)) {}), reflect.TypeOf(innpar).In(0), reflect.TypeOf(outnpar).Out(0), reflect.TypeOf(Snpar{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Innpar).In(0), reflect.TypeOf(c.Outnpar).Out(0), reflect.ValueOf(c).MethodByName("Innpar").Type().In(0), reflect.TypeOf(func(f func(func([4]byte))) {}).In(0), reflect.ValueOf(outnpar).Call(nil)[0].Type(), reflect.ValueOf(Snpar{fnpar}).Field(0).Type(), reflect.TypeOf((func(func([4]byte)))(nil)), reflect.TypeFor[func(func([4]byte))](), reflect.TypeOf((*func(func([4]byte)))(nil)).Elem(), reflect.TypeOf([]func(func([4]byte)){}).Elem())
	show("nres", reflect.TypeOf(fnres), reflect.TypeOf(func(func() [4]byte) {}), reflect.TypeOf(innres).In(0), reflect.TypeOf(outnres).Out(0), reflect.TypeOf(Snres{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Innres).In(0), reflect.TypeOf(c.Outnres).Out(0), reflect.ValueOf(c).MethodByName("Innres").Type().In(0), reflect.TypeOf(func(f func(func() [4]byte)) {}).In(0), reflect.ValueOf(outnres).Call(nil)[0].Type(), reflect.ValueOf(Snres{fnres}).Field(0).Type(), reflect.TypeOf((func(func() [4]byte))(nil)), reflect.TypeFor[func(func() [4]byte)](), reflect.TypeOf((*func(func() [4]byte))(nil)).Elem(), reflect.TypeOf([]func(func() [4]byte){}).Elem())
	show("rpar", reflect.TypeOf(frpar), reflect.TypeOf(func() func([4]byte) { return nil }), reflect.TypeOf(inrpar).In(0), reflect.TypeOf(outrpar).Out(0), reflect.TypeOf(Srpar{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inrpar).In(0), reflect.TypeOf(c.Outrpar).Out(0), reflect.ValueOf(c).MethodByName("Inrpar").Type().In(0), reflect.TypeOf(func(f func() func([4]byte)) {}).In(0), reflect.ValueOf(outrpar).Call(nil)[0].Type(), reflect.ValueOf(Srpar{frpar}).Field(0).Type(), reflect.TypeOf((func() func([4]byte))(nil)), reflect.TypeFor[func() func([4]byte)](), reflect.TypeOf((*func() func([4]byte))(nil)).Elem(), reflect.TypeOf([]func() func([4]byte){}).Elem())
	show("sl", reflect.TypeOf(fsl), reflect.TypeOf(func([][4]byte) {}), reflect.TypeOf(insl).In(0), reflect.TypeOf(outsl).Out(0), reflect.TypeOf(Ssl{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Insl).In(0), reflect.TypeOf(c.Outsl).Out(0), reflect.ValueOf(c).MethodByName("Insl").Type().In(0), reflect.TypeOf(func(f func([][4]byte)) {}).In(0), reflect.ValueOf(outsl).Call(nil)[0].Type(), reflect.ValueOf(Ssl{fsl}).Field(0).Type(), reflect.TypeOf((func([][4]byte))(nil)), reflect.TypeFor[func([][4]byte)](), reflect.TypeOf((*func([][4]byte))(nil)).Elem(), reflect.TypeOf([]func([][4]byte){}).Elem())
	show("ptr", reflect.TypeOf(fptr), reflect.TypeOf(func(*[4]byte) {}), reflect.TypeOf(inptr).In(0), reflect.TypeOf(outptr).Out(0), reflect.TypeOf(Sptr{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inptr).In(0), reflect.TypeOf(c.Outptr).Out(0), reflect.ValueOf(c).MethodByName("Inptr").Type().In(0), reflect.TypeOf(func(f func(*[4]byte)) {}).In(0), reflect.ValueOf(outptr).Call(nil)[0].Type(), reflect.ValueOf(Sptr{fptr}).Field(0).Type(), reflect.TypeOf((func(*[4]byte))(nil)), reflect.TypeFor[func(*[4]byte)](), reflect.TypeOf((*func(*[4]byte))(nil)).Elem(), reflect.TypeOf([]func(*[4]byte){}).Elem())
	show("mp", reflect.TypeOf(fmp), reflect.TypeOf(func(map[[4]byte]int) {}), reflect.TypeOf(inmp).In(0), reflect.TypeOf(outmp).Out(0), reflect.TypeOf(Smp{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inmp).In(0), reflect.TypeOf(c.Outmp).Out(0), reflect.ValueOf(c).MethodByName("Inmp").Type().In(0), reflect.TypeOf(func(f func(map[[4]byte]int)) {}).In(0), reflect.ValueOf(outmp).Call(nil)[0].Type(), reflect.ValueOf(Smp{fmp}).Field(0).Type(), reflect.TypeOf((func(map[[4]byte]int))(nil)), reflect.TypeFor[func(map[[4]byte]int)](), reflect.TypeOf((*func(map[[4]byte]int))(nil)).Elem(), reflect.TypeOf([]func(map[[4]byte]int){}).Elem())
	show("rsl", reflect.TypeOf(frsl), reflect.TypeOf(func() [][4]byte { return nil }), reflect.TypeOf(inrsl).In(0), reflect.TypeOf(outrsl).Out(0), reflect.TypeOf(Srsl{}).Field(0).Type, reflect.TypeOf(c).Method(0).Type.In(0), reflect.TypeOf(c.Inrsl).In(0), reflect.TypeOf(c.Outrsl).Out(0), reflect.ValueOf(c).MethodByName("Inrsl").Type().In(0), reflect.TypeOf(func(f func() [][4]byte) {}).In(0), reflect.ValueOf(outrsl).Call(nil)[0].Type(), reflect.ValueOf(Srsl{frsl}).Field(0).Type(), reflect.TypeOf((func() [][4]byte)(nil)), reflect.TypeFor[func() [][4]byte](), reflect.TypeOf((*func() [][4]byte)(nil)).Elem(), reflect.TypeOf([]func() [][4]byte{}).Elem())
}
