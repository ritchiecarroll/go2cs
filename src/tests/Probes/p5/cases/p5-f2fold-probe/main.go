package main

import (
	"fmt"

	"example.com/keptclosed/lib"
)

type pod struct{}

func (*pod) ID() string { return "pod" }

type svc struct{}

func (*svc) ID() string { return "svc" }

func main() {
	var a1 lib.Keyed = lib.Entry[string, int]{K: "a1"}
	var a2 lib.Keyed = lib.Entry[string, bool]{K: "a2"}
	var b1 lib.Conv[int, int] = lib.Fixed[int]{N: 1}
	var b2 lib.Conv[string, int] = lib.Fixed[string]{N: 2}
	var c1 lib.Named = lib.Wrap[int]{Inner: lib.Inner{S: "c1"}}
	var c2 lib.Named = lib.Wrap[string]{Inner: lib.Inner{S: "c2"}}
	var c3 lib.Named = &lib.Wrap[int]{Inner: lib.Inner{S: "c3"}}
	var c4 lib.Named = &lib.Wrap[string]{Inner: lib.Inner{S: "c4"}}
	var c5 lib.Named = lib.PtrWrap[int]{Inner: &lib.Inner{S: "c5"}}
	var c6 lib.Named = lib.PtrWrap[string]{Inner: &lib.Inner{S: "c6"}}
	var c7 lib.Named = lib.Mid[int]{Wrap: lib.Wrap[int]{Inner: lib.Inner{S: "c7"}}}
	var c8 lib.Named = lib.Mid[string]{Wrap: lib.Wrap[string]{Inner: lib.Inner{S: "c8"}}}
	var d1 lib.Agg = lib.Funcs[*pod]{Items: []*pod{{}}}
	var d2 lib.Agg = lib.Funcs[*svc]{}
	var e1 lib.Tagged[int] = lib.Same[int, int]{}
	var e2 lib.Tagged[bool] = lib.Same[string, bool]{}
	fmt.Println(a1.Key(), a2.Key(), b1.Do(0), b2.Do(""))
	fmt.Println(c1.Name(), c2.Name(), c3.Name(), c4.Name(), c5.Name(), c6.Name(), c7.Name(), c8.Name())
	fmt.Println(d1.Count(), d2.Count(), e1.Tag(), e2.Tag())
}
