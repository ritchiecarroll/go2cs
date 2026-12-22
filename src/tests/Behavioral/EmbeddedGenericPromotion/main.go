package main

import (
	"fmt"

	"EmbeddedGenericPromotion/lib"
)

type Pod struct{ Name string }

func (p *Pod) Kind() string { return "Pod" }

// local is a same-package generic struct (control).
type local[T any] struct{ items []T }

func (r local[T]) First() T { return r.items[0] }

type PodLister interface {
	List(prefix string) ([]*Pod, error)
	Get(i int) (*Pod, error)
}

// podLister satisfies PodLister only through the methods promoted from lib.Indexer[*Pod].
type podLister struct{ lib.Indexer[*Pod] }

type IntLister interface {
	List(prefix string) ([]int, error)
}

// intLister: the value-type-argument arm, through a pointer.
type intLister struct{ lib.Indexer[int] }

type KindLister interface{ KindNames() []string }

// podKinds: the constrained arm, lib.Kinds[T Object] instantiated at *Pod.
type podKinds struct{ lib.Kinds[*Pod] }

type Firster interface{ First() string }

// localLister embeds a same-package generic instantiation (control).
type localLister struct{ local[string] }

type PodFirster interface{ First() *Pod }

// podFirster embeds a same-package generic instantiation at a pointer type.
type podFirster struct{ local[*Pod] }

type Adder interface {
	Add(v int)
	List(prefix string) ([]int, error)
}

// ptrIndexer embeds the generic struct by POINTER.
type ptrIndexer struct{ *lib.Indexer[int] }

type Getter interface{ Get(i int) (int, error) }

// shadowLister declares its own Get, which shadows the promoted one.
type shadowLister struct{ lib.Indexer[int] }

func (s shadowLister) Get(i int) (int, error) { return -1, nil }

// genIndexer and genPtr are GENERIC enclosing structs: the embed's fields are promoted, and its methods (see
// generic_struct.go).
type genIndexer[T any] struct{ lib.Indexer[T] }

type genPtr[T any] struct{ *lib.Indexer[T] }

func main() {
	var pl PodLister = podLister{lib.New("default", &Pod{Name: "a"}, &Pod{Name: "b"})}
	pods, _ := pl.List("x")
	p, _ := pl.Get(1)
	_, err := pl.Get(5)
	fmt.Println(len(pods), p.Name, p.Kind(), err)

	var il IntLister = &intLister{lib.New("ints", 3, 4, 5)}
	ints, _ := il.List("y")
	fmt.Println(ints)

	direct := podLister{lib.New("d", &Pod{Name: "c"})}
	d, _ := direct.Get(0)
	fmt.Println(d.Name)

	// The promoted methods are in the method set at run time too.
	_, isLister := any(direct).(PodLister)
	_, isIntLister := any(&intLister{}).(IntLister)
	fmt.Println(isLister, isIntLister)

	var kl KindLister = podKinds{lib.NewKinds(&Pod{Name: "e"}, &Pod{Name: "f"})}
	fmt.Println(kl.KindNames())

	var f Firster = localLister{local[string]{items: []string{"first"}}}
	fmt.Println(f.First())

	var pf PodFirster = podFirster{local[*Pod]{items: []*Pod{{Name: "g"}}}}
	fmt.Println(pf.First().Name)

	// A pointer-receiver method promoted through a value embed, on a pointer and through an interface, and a
	// promoted field.
	il2 := &intLister{lib.New("ints2", 1)}
	il2.Add(2)
	var a Adder = il2
	a.Add(3)
	fmt.Println(il2.List("z"))
	fmt.Println(il2.Label)

	// The pointer embed: the methods and the field reach the shared Indexer.
	x := lib.New("ptr", 7)
	pi := ptrIndexer{&x}
	pi.Add(8)
	var a2 Adder = pi
	a2.Add(9)
	v, _ := pi.Get(0)
	fmt.Println(x.List("p"))
	fmt.Println(pi.Label, v)

	// A method the outer struct declares shadows the promoted one, directly and through an interface.
	sh := shadowLister{lib.New("sh", 5)}
	g1, _ := sh.Get(0)
	g2, _ := sh.Indexer.Get(0)
	var gl Getter = sh
	g3, _ := gl.Get(0)
	fmt.Println(g1, g2, g3)

	// The promoted field through a generic enclosing struct, by value and by pointer, read and written.
	gi := genIndexer[int]{lib.New("gen", 1)}
	gi.Label += "!"
	gx := lib.New("genptr", "s")
	gp := genPtr[string]{&gx}
	gp.Label = "set:" + gp.Label
	fmt.Println(gi.Label, gp.Label, gx.Label)

	genericStructs()
	repeatedEmbeds()
}
