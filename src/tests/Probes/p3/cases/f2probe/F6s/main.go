package main

import (
	"fmt"

	"P3F6s/lib"
)

type pod struct{}

func (*pod) ID() string { return "pod" }

func main() {
	var a1 lib.Keyed = lib.Entry[string, int]{K: "a1"}
	var b1 lib.Conv[int, int] = lib.Fixed[int]{N: 1}
	var c1 lib.Named = lib.Wrap[int]{Inner: lib.Inner{S: "c1"}}
	var c3 lib.Named = &lib.Wrap[int]{Inner: lib.Inner{S: "c3"}}
	var c5 lib.Named = lib.PtrWrap[int]{Inner: &lib.Inner{S: "c5"}}
	var c7 lib.Named = lib.Mid[int]{Wrap: lib.Wrap[int]{Inner: lib.Inner{S: "c7"}}}
	var d1 lib.Agg = lib.Funcs[*pod]{Items: []*pod{{}}}
	var e1 lib.Tagged[int] = lib.Same[int, int]{}
	fmt.Println(a1.Key(), b1.Do(0), c1.Name(), c3.Name(), c5.Name(), c7.Name(), d1.Count(), e1.Tag())
}
