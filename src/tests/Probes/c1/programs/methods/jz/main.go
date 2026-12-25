package main

import (
	"fmt"
	"reflect"
)

type Arith struct{}

func (t *Arith) Sum(args [3]int, reply *int) error {
	for _, a := range args {
		*reply += a
	}
	return nil
}

func (t *Arith) Pair(args *[2]int, reply *[2]int) error {
	reply[0], reply[1] = args[1], args[0]
	return nil
}

type Svc struct{ Arith }
type PSvc struct{ *Arith }
type VSvc struct{ V }
type V struct{}
type Used struct {
	p *Used
	n int
}

func (u *Used) Sum(a [3]int) int { u.p = u; return u.n + a[0] }

func (V) Val(args [3]int, reply *[2]int) error { reply[0] = len(args); return nil }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func serve(rcvr any) {
	t := reflect.TypeOf(rcvr)
	for i := range t.NumMethod() {
		m := t.Method(i)
		try(t.String()+"."+m.Name, func() any {
			at, rt := m.Type.In(1), m.Type.In(2)
			argv := reflect.New(at)
			if at.Kind() == reflect.Pointer {
				argv = reflect.New(at.Elem())
			}
			replyv := reflect.New(rt.Elem())
			a := argv
			if at.Kind() != reflect.Pointer {
				a = argv.Elem()
			}
			e := reflect.Indirect(argv)
			for j := range e.Len() {
				e.Index(j).SetInt(int64(j + 1))
			}
			m.Func.Call([]reflect.Value{reflect.ValueOf(rcvr), a, replyv})
			return fmt.Sprint(m.Type, " ", replyv.Elem().Interface())
		})
	}
}

func main() {
	serve(&Arith{})
	serve(&Svc{})
	serve(PSvc{&Arith{}})
	serve(&PSvc{&Arith{}})
	serve(VSvc{})
	serve(&VSvc{})
	eq := func(n string, a, b reflect.Type) {
		try(n, func() any { return a == b })
		try(n+" as", func() any { return a.AssignableTo(b) })
		try(n+" conv", func() any { return b.ConvertibleTo(a) })
	}
	at := reflect.TypeOf(&Arith{})
	var nf func(*Arith, [3]int, *int) error
	var ns func(*Svc, [3]int, *int) error
	eq("ptr expr", at.Method(1).Type, reflect.TypeOf((*Arith).Sum))
	eq("ptr expr pair", at.Method(0).Type, reflect.TypeOf((*Arith).Pair))
	eq("svc expr", reflect.TypeOf(&Svc{}).Method(1).Type, reflect.TypeOf((*Svc).Sum))
	eq("psvc expr", reflect.TypeOf(PSvc{}).Method(1).Type, reflect.TypeOf(PSvc.Sum))
	eq("vsvc expr", reflect.TypeOf(VSvc{}).Method(0).Type, reflect.TypeOf(VSvc.Val))
	eq("lit", at.Method(1).Type, reflect.TypeOf(func(*Arith, [3]int, *int) error { return nil }))
	eq("nil", at.Method(1).Type, reflect.TypeOf(nf))
	eq("for", at.Method(1).Type, reflect.TypeFor[func(*Arith, [3]int, *int) error]())
	eq("svc nil", reflect.TypeOf(&Svc{}).Method(1).Type, reflect.TypeOf(ns))
	vt := reflect.TypeOf(V{})
	var nv func(V, [3]int, *[2]int) error
	eq("dval expr", vt.Method(0).Type, reflect.TypeOf(V.Val))
	eq("dval nil", vt.Method(0).Type, reflect.TypeOf(nv))
	eq("dval for", vt.Method(0).Type, reflect.TypeFor[func(V, [3]int, *[2]int) error]())
	ut := reflect.TypeOf(&Used{})
	var nu func(*Used, [3]int) int
	eq("used expr", ut.Method(0).Type, reflect.TypeOf((*Used).Sum))
	eq("used nil", ut.Method(0).Type, reflect.TypeOf(nu))
	eq("used for", ut.Method(0).Type, reflect.TypeFor[func(*Used, [3]int) int]())
	eq("mval", reflect.TypeOf((&Arith{}).Sum), reflect.TypeOf((&Svc{}).Sum))
	eq("in", at.Method(1).Type.In(1), reflect.TypeOf([3]int{}))
	eq("in svc", reflect.TypeOf(&Svc{}).Method(1).Type.In(1), reflect.TypeOf([3]int{}))
	eq("in val", reflect.TypeOf(VSvc{}).Method(0).Type.In(1), reflect.TypeOf([3]int{}))
}
