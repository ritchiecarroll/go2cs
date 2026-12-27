package main

import (
	"fmt"
	"reflect"
)

// A slice literal whose elements reach a map with an array key records the key's lengths, so it is an argument of
// golib's generic recorder, and C# gives a bare `[…]` there no type. It keeps `slice<T>([…])` in every position that
// takes the bare form otherwise.

type keyed struct {
	flags []map[[2]int]bool
	deep  [][]map[[3]byte]string
	ptrs  []*map[[4]int]int
	chans []chan map[[5]int]int
	arrs  [][]([2]map[[6]int]int)
}

type flags = []map[[2]int]bool

var pkgKeyed []map[[2]int]bool = []map[[2]int]bool{}
var pkgAlias = flags{}

func none() []map[[2]int]bool { return []map[[2]int]bool{} }

func some() flags { return flags{{{1, 2}: true}, nil, {}} }

func number(xs []map[[2]int]bool) int { return len(xs) }

func keyLen(v any) string {
	t := reflect.TypeOf(v)
	for t.Kind() != reflect.Map {
		t = t.Elem()
	}
	return fmt.Sprint(t.Key(), " ", t.Key().Len())
}

func keyedLiterals() {
	k := keyed{
		flags: []map[[2]int]bool{},
		deep:  [][]map[[3]byte]string{{}, nil, {{{1}: "a"}}},
		ptrs:  []*map[[4]int]int{nil},
		chans: []chan map[[5]int]int{},
		arrs:  [][]([2]map[[6]int]int){},
	}
	fmt.Println("keyed:", len(k.flags), k.flags != nil, len(k.deep), k.deep[1] == nil, k.deep[2][0][[3]byte{1}], len(k.ptrs), len(k.chans), len(k.arrs))
	fmt.Println(keyLen(k.flags), keyLen(k.deep), keyLen(k.ptrs), keyLen(k.chans), keyLen(k.arrs))

	u := keyed{[]map[[2]int]bool{{}}, nil, nil, nil, nil}
	fmt.Println("unkeyed:", len(u.flags), len(u.flags[0]))

	k.flags = []map[[2]int]bool{{{3, 4}: true}}
	fmt.Println("assigned:", k.flags, number([]map[[2]int]bool{}), number(flags{nil, nil}))

	fmt.Println("results:", none() != nil, len(none()), some(), keyLen(none()), keyLen(some()))
	fmt.Println("package:", pkgKeyed != nil, pkgAlias != nil, keyLen(pkgKeyed), keyLen(pkgAlias))

	m := map[string][]map[[2]int]bool{"a": {}, "b": []map[[2]int]bool{{{5, 6}: true}}}
	l := [][]map[[2]int]bool{{}, []map[[2]int]bool{}, {nil}}
	a := [2][]map[[2]int]bool{{}, []map[[2]int]bool{{}}}
	fmt.Println("elements:", m, len(l), l[0] != nil, l[1] != nil, len(l[2]), a[0] != nil, len(a[1]))

	fmt.Println("types:", reflect.TypeOf(k).Field(0).Type == reflect.TypeOf([]map[[2]int]bool{}), reflect.TypeOf(k.flags) == reflect.TypeOf(k).Field(0).Type)
}
