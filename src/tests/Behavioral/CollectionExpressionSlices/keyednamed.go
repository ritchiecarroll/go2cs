package main

import (
	"fmt"
	"reflect"
)

// The same positions for a map whose value is an array, for a defined slice type and a defined map type, and for a
// local variable, a variadic argument, a method's argument and a closure's result.

type sizes struct {
	list []map[string][2]int
	both []map[[2]int][3]string
	name named
	defs []counts
}

type named []map[[2]int]bool

type counts map[[2]int]int

type sizeList = []map[string][2]int

var pkgSizes []map[string][2]int = []map[string][2]int{{"p": {1, 2}}}

func (s sizes) add(xs []map[[2]int][3]string) int { return len(s.both) + len(xs) }

func spread(xs ...[]map[[2]int]bool) int { return len(xs) }

func noSizes() []map[string][2]int { return []map[string][2]int{} }

func named1() named { return named{{{1, 1}: true}} }

func elemLen(v any) string {
	m := reflect.TypeOf(v).Elem()
	return fmt.Sprint(m, " ", m.Elem().Len())
}

func keyedNamed() {
	s := sizes{
		list: []map[string][2]int{},
		both: []map[[2]int][3]string{{{1, 2}: {"a"}}},
		name: named{},
		defs: []counts{{{7}: 7}, nil},
	}
	fmt.Println("sizes:", s.list != nil, len(s.list), s.both, s.name != nil, s.defs)
	fmt.Println(elemLen(s.list), keyLen(s.both), keyLen(s.name), keyLen(s.defs))

	s.list = []map[string][2]int{{"x": {3, 4}}, nil, {}}
	s.name = []map[[2]int]bool{nil}
	s.defs = []counts{}
	fmt.Println("assigned:", s.list, s.name, s.defs, s.add([]map[[2]int][3]string{}), spread([]map[[2]int]bool{}, named{}, nil))

	local := []map[[2]int]bool{}
	var typed []map[string][2]int = []map[string][2]int{}
	alias := sizeList{{"y": {5}}}
	result := func() []map[[2]int]bool { return []map[[2]int]bool{{}} }
	fmt.Println("locals:", local != nil, typed != nil, alias, result(), keyLen(local), elemLen(typed), elemLen(alias))
	fmt.Println("results:", noSizes() != nil, elemLen(noSizes()), named1(), pkgSizes)

	m := map[[2]int][]map[string][2]int{{1}: {}, {2}: {{"z": {6}}}, {3}: []map[string][2]int{}}
	n := [][][]map[[2]int]bool{{{}, {nil}}, {}, [][]map[[2]int]bool{[]map[[2]int]bool{}}}
	fmt.Println("nested:", len(m), m[[2]int{1}] != nil, m[[2]int{2}], m[[2]int{3}] != nil, len(n), len(n[0][1]), n[2][0] != nil)
}
