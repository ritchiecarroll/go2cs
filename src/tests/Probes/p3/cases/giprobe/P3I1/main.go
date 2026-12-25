package main

import (
	"fmt"

	"P3I1/lib"
)

type item struct{ name string }

func (i item) Name() string   { return i.name }
func (i item) String() string { return "<" + i.name + ">" }

type pod struct{ name string }

func (p *pod) Name() string   { return p.name }
func (p *pod) String() string { return "*" + p.name }

type cfg struct{ v string }

func (c *cfg) Set(s string) { c.v = s }
func (c *cfg) Get() string  { return c.v }

type echo struct{ pre string }

func (e echo) In(o item) string { return e.pre + o.name }
func (e echo) Out() item        { return item{e.pre + "out"} }

type pecho struct{ last *pod }

func (e *pecho) In(o *pod) string {
	e.last = o
	o.name += "'"
	return "in " + o.name
}
func (e *pecho) Out() *pod { return e.last }

type myPairs struct{ got []string }

func (m *myPairs) Put(k *pod, v item) { m.got = append(m.got, k.String()+v.Name()) }
func (m *myPairs) Dump() []string     { return m.got }

type myTriple struct{ last *pod }

func (m *myTriple) Fill(x *pod) *cfg {
	m.last = x
	return &cfg{"mine " + x.name}
}
func (m *myTriple) Last() *pod { return m.last }

type myFactory struct{ inf lib.Informer[*pod] }

func (m *myFactory) Informer() *lib.Informer[*pod] { return &m.inf }

func main() {
	a, b := &pod{"a"}, &pod{"b"}
	p1 := lib.NewPairs[item, *pod]()
	p1.Put(item{"k"}, a)
	p1.Put(item{"l"}, b)
	fmt.Println(p1.Dump())
	p2 := lib.NewPairs[*pod, item]()
	p2.Put(a, item{"v"})
	fmt.Println(p2.Dump())
	p3 := lib.NewOne[*pod, item](b, item{"w"})
	p3.Put(a, item{"x"})
	p3.Put(a, item{"y"})
	fmt.Println(p3.Dump())
	var p4 lib.Pair[*pod, item] = &myPairs{}
	p4.Put(a, item{"z"})
	fmt.Println(p4.Dump())

	t := lib.NewTriple[*pod, cfg]()
	c := t.Fill(a)
	fmt.Println(c.Get(), t.Last() == a)
	fmt.Println(t.Fill(b).Get(), t.Last() == b)
	t2 := lib.NewTriple[item, cfg]()
	fmt.Println(t2.Fill(item{"i"}).Get(), t2.Last())
	var t3 lib.Triple[*pod, cfg, *cfg] = &myTriple{}
	fmt.Println(t3.Fill(b).Get(), t3.Last().name)

	f := lib.NewFactory[*pod]()
	fmt.Println(lib.Feed(f, a, b))
	fmt.Println(lib.Feed(f, a))
	fmt.Println(lib.Feed[item](lib.NewFactory[item](), item{"q"}))
	fmt.Println(lib.Feed[*pod](&myFactory{}, b, a))

	pe := &pecho{}
	fmt.Println(lib.Box[item]{Os: []lib.Outer[item]{echo{"e1"}, echo{"e2"}}}.All())
	pe.In(a)
	fmt.Println(lib.Box[*pod]{Os: []lib.Outer[*pod]{pe}}.All(), a.name)
	fmt.Println(lib.Run[item](func(in lib.Inner[item], o item) string { return "cb " + in.In(o) }, echo{"r"}, item{"n"}))
	fmt.Println(lib.Run[*pod](func(in lib.Inner[*pod], o *pod) string { return "cb " + in.In(o) }, pe, b), b.name)
	for s := range lib.Pipe[*pod](pe, a, b) {
		fmt.Println(s)
	}
	fmt.Println(lib.Kind[item](echo{"k"}), lib.Kind[*pod](pe), lib.Kind[item](pe), lib.Kind[*pod](echo{"k"}), lib.Kind[item](3))
	fmt.Println(lib.Wrapped[item]{echo{"w"}, "tag "}.Both(item{"x"}), lib.Wrapped[*pod]{pe, "ptag "}.Both(a))
	w := lib.Wrapped[*pod]{Inner: pe}
	fmt.Println(w.In(b), a.name, b.name)
}
