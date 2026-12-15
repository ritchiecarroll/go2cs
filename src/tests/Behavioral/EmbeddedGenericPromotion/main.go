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
}
