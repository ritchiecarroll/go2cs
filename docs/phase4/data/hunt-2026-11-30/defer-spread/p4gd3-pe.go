package main

import (
	"fmt"
	"sync"
)

type Cancel func()

type H struct {
	f  func(string, ...int)
	v  func()
	r  func() int
	c  Cancel
	vf func(...int)
	w  func(string, *sync.WaitGroup)
}

func f1(s string, xs ...int) { fmt.Println("f1", s, xs) }
func f2(s string, xs ...int) { fmt.Println("f2", s, xs) }
func v1()                    { fmt.Println("v1") }
func v2()                    { fmt.Println("v2") }
func r1() int                { fmt.Println("r1"); return 1 }
func r2() int                { fmt.Println("r2"); return 2 }
func vf1(xs ...int)          { fmt.Println("vf1", xs) }
func vf2(xs ...int)          { fmt.Println("vf2", xs) }
func w1(s string, wg *sync.WaitGroup) {
	fmt.Println("w1", s)
	wg.Done()
}
func w2(s string, wg *sync.WaitGroup) {
	fmt.Println("w2", s)
	wg.Done()
}

var pv = f1
var pz = v1

func geth() *H { fmt.Println("geth"); return &H{f: f1, v: v1} }

func param(f func(string, ...int), z func(), xs []int) {
	defer f("param spread", xs...)
	defer z()
	f = f2
	z = v2
}

func zeroArity() {
	h := &H{v: v1, r: r1, c: v1, vf: vf1}
	defer h.v()
	defer h.r()
	defer h.c()
	defer h.vf()
	h.v, h.r, h.c, h.vf = v2, r2, v2, vf2
	fs := []func(){v1}
	defer fs[0]()
	fs[0] = v2
	m := map[string]func(){"k": v1}
	defer m["k"]()
	m["k"] = v2
	fv := v1
	p := &fv
	defer (*p)()
	*p = v2
	defer pz()
	pz = v2
	var a any = v1
	defer a.(func())()
	a = v2
	defer geth().v()
	fmt.Println("zero body done")
}

func locals(xs []int) {
	f := f1
	defer f("local spread", xs...)
	defer f("local variadic", 1)
	f = f2
	z := v1
	defer z()
	z = v2
	func() {
		defer f("outer local in literal", xs...)
		f = f1
	}()
	fmt.Println("locals body done")
}

func values(xs []int) {
	hv := H{f: f1}
	defer hv.f("value field spread", xs...)
	hv.f = f2
	var hb H
	hb.f = f1
	p := &hb
	defer hb.f("boxed value field", 1)
	p.f = f2
	hs := []*H{{f: f1}}
	defer hs[0].f("elem ptr field", xs...)
	hs[0] = &H{f: f2}
	mm := map[string][]func(string, ...int){"k": {f1}}
	defer mm["k"][0]("map of slices", xs...)
	mm["k"][0] = f2
	var fa [1]func(string, ...int)
	fa[0] = f1
	defer fa[0]("array elem", xs...)
	fa[0] = f2
	var a any = f1
	defer a.(func(string, ...int))("assert", xs...)
	a = f2
	defer pv("package var", xs...)
	pv = f2
	defer geth().f("call result field", xs...)
	fmt.Println("values body done")
}

func goes() {
	var wg sync.WaitGroup
	h := &H{w: w1}
	wg.Add(1)
	go h.w("go ptr field", &wg)
	h.w = w2
	wg.Wait()
	ws := []func(string, *sync.WaitGroup){w1}
	wg.Add(1)
	go ws[0]("go elem", &wg)
	ws[0] = w2
	wg.Wait()
	hz := &H{v: func() { fmt.Println("go zero v1"); wg.Done() }}
	wg.Add(1)
	go hz.v()
	hz.v = func() { fmt.Println("go zero v2"); wg.Done() }
	wg.Wait()
}

func main() {
	xs := []int{1}
	param(f1, v1, xs)
	zeroArity()
	locals(xs)
	values(xs)
	goes()
}
