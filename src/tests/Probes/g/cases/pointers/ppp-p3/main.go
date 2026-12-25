package main

import "fmt"

type pt struct{ a, b int }

func useI(v int)              { fmt.Println(v) }
func useS(s pt)               { fmt.Println(s) }
func useA(v any)              { fmt.Println("any", v) }
func useV(tag string, v ...int) { fmt.Println(tag, v) }
func useP(p *int)             { fmt.Println(*p) }
func two(p int) (int, int)    { return p, p + 1 }
func useT(a, b int)           { fmt.Println(a, b) }

func (s *pt) recv() { defer useS(*s); s.a = 9 }

func dStruct(s *pt)      { defer useS(*s); s.a = 7 }
func dAny(p *int)        { defer useA(*p); *p = 11 }
func dVar(p *int)        { defer useV("v", *p, 2); *p = 12 }
func dExpr(p *int)       { defer useI(*p + 1); *p = 13 }
func dParen(p *int)      { defer useI((*p)); *p = 14 }
func dSpread(p *int)     { defer useT(two(*p)); *p = 15 }
func dFunc(f *func(int)) { defer (*f)(3); *f = func(int) { fmt.Println("wrong") } }
func dLit(p *int)        { defer func(v int) { fmt.Println("lit", v) }(*p); *p = 16 }
func dSlot(pp ***int)    { defer useP(**pp); defer useI(***pp); y := 77; **pp = &y }
func dNil(p *int) {
	defer func() { fmt.Println("recovered", recover() != nil) }()
	dNilInner(p)
}
func dNilInner(p *int) { defer useI(*p); fmt.Println("not reached") }
func dCross(p *int)    { defer useI(*p); func() { *p = 17 }() }

func main() {
	s := pt{1, 2}
	s.recv()
	dStruct(&s)
	x := 1
	dAny(&x)
	dVar(&x)
	dExpr(&x)
	dParen(&x)
	dSpread(&x)
	f := func(v int) { fmt.Println("f", v) }
	dFunc(&f)
	dLit(&x)
	p := &x
	q := &p
	dSlot(&q)
	fmt.Println(*p)
	dNil(nil)
	dCross(&x)
	fmt.Println(x, s)
}
