package main

import (
	"fmt"

	"WitnessGenericInterface/ctrl"
	"WitnessGenericInterface/lib"
)

type item struct{ name string }

func (i item) Name() string   { return i.name }
func (i item) String() string { return "<" + i.name + ">" }

type printing struct{ prefix string }

func (p printing) OnAdd(o item)        { fmt.Println(p.prefix, o.Name()) }
func (p printing) Print(v item) string { return p.prefix + v.name }
func (p *printing) List() []item       { return []item{{p.prefix}, {"b"}} }

func (p printing) Put(o item) int { return len(p.prefix) }

func (p printing) Reconcile(o item) error {
	fmt.Println(p.prefix, o.name)
	return nil
}

type steps struct{ left *int }

func (s steps) Value() item { return item{fmt.Sprint("step", *s.left)} }
func (s steps) Next() bool  { *s.left--; return *s.left >= 0 }

type fixed struct{ v item }

func (f fixed) Value() item { return f.v }
func (f fixed) Next() bool  { return true }

func main() {
	inf := &lib.Informer[item]{}
	inf.SetHandler(printing{"added"})
	inf.Add(item{"a"})

	held := lib.Holder[item]{H: printing{"held"}}
	held.H.OnAdd(item{"h"})

	fmt.Println(lib.Names[item](&printing{"p"}))
	lib.Notify[item](printing{"notified"}, item{"x"}, item{"y"})

	fmt.Println(lib.Printers[item]{All: []lib.Printer[item]{printing{"1"}, printing{"2"}}}.Print(item{"s"}))
	left := 2
	fmt.Println(lib.Walk[item](steps{&left}))

	store := lib.NewMem[item]()
	store.OnAdd(item{"m"})
	got, ok := store.Get("m")
	fmt.Println(got, ok, lib.Names[item](store))

	fmt.Println(lib.Walker[item, fixed]{Start: fixed{item{"fixed"}}}.First())
	fmt.Println((&lib.Sinks[item]{All: []lib.Sink[item]{printing{"s"}}}).Put(item{"sink"}))

	fmt.Println(ctrl.Controller[item]{Handler: printing{"ctrl"}}.Run(item{"c"}))

	r := ctrl.AsReconciler[item](printing{"reconciled"}, item{"known"})
	fmt.Println(r.Reconcile(ctrl.Request{Name: "known"}), r.Reconcile(ctrl.Request{Name: "other"}))

	pointers()
	setters()
	adapters()
	siblings()
}
