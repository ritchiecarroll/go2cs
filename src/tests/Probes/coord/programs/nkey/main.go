package main

import (
	"errors"
	"fmt"
)

type K interface{}

type node struct{ n int }

type num int

func (n num) String() string { return fmt.Sprint("num ", int(n)) }

func (n *node) String() string { return fmt.Sprint("node ", n.n) }

const c = 4

func byParam(m map[string]map[*node]int, n *node) { m["p"][n] = n.n; m["p"][n]++ }

func byAny(m map[string]map[any]int, n *node, k any) { m["p"][n] = n.n; m["p"][k] = 9 }

func byStringer(m map[string]map[fmt.Stringer]int, n *node) { m["p"][n] = 5; m["p"][num(3)] = 6 }

func (n *node) self(m map[string]map[*node]string) { m["r"][n] = "self"; n.n++ }

func main() {
	nested, single := map[string]map[any]any{"a": {}}, map[any]any{}
	nested["a"][2] = "int"
	single[2] = "int"
	nested["a"][c] = "const"
	single[c] = "const"
	nested["a"][c+1] = "sum"
	single[c+1] = "sum"
	nested["a"][1<<3] = "shift"
	single[1<<3] = "shift"
	nested["a"]['x'] = "rune"
	single['x'] = "rune"
	nested["a"][1.5] = "float"
	single[1.5] = "float"
	nested["a"]["s"] = "string"
	single["s"] = "string"
	nested["a"][true] = "bool"
	single[true] = "bool"
	nested["a"][nil] = "nil"
	single[nil] = "nil"
	nested["a"][int32(2)] = "int32"
	single[int32(2)] = "int32"
	nested["a"][[2]int{1, 2}] = "array"
	single[[2]int{1, 2}] = "array"
	nested["a"][node{1}] = "struct"
	single[node{1}] = "struct"
	for _, k := range []any{2, 4, 5, 8, 'x', 1.5, "s", true, nil, int32(2), [2]int{1, 2}, node{1}} {
		v, ok := nested["a"][k]
		w, okw := single[k]
		fmt.Print(v, " ", ok, " ", w == v, " ", okw, "; ")
	}
	fmt.Println(len(nested["a"]), len(single))
	v, ok := nested["a"][2]
	fmt.Println(v, ok)

	named := map[string]map[K]int{"a": {}}
	named["a"][2] = 1
	named["a"][2]++
	named["a"][2] += 5
	fmt.Println(named["a"][2], len(named["a"]))

	n := &node{7}
	byPointer := map[string]map[*node]int{"p": {}}
	byParam(byPointer, n)
	fmt.Println(byPointer["p"][n], len(byPointer["p"]))
	anys := map[string]map[any]int{"p": {}}
	byAny(anys, n, "k")
	fmt.Println(anys["p"][n], anys["p"]["k"], len(anys["p"]))
	stringers := map[string]map[fmt.Stringer]int{"p": {}}
	byStringer(stringers, n)
	fmt.Println(stringers["p"][n], stringers["p"][num(3)], len(stringers["p"]))
	selfs := map[string]map[*node]string{"r": {}}
	n.self(selfs)
	fmt.Println(selfs["r"][n], n.n)

	e := errors.New("e")
	errs := []map[error]int{{}}
	errs[0][e] = 1
	errs[0][nil] = 2
	fmt.Println(errs[0][e], errs[0][nil], len(errs[0]))
	bytes := map[int]map[string]int{1: {}}
	b := []byte("key")
	bytes[1][string(b)] = 3
	b[0] = 'x'
	fmt.Println(bytes[1]["key"], len(bytes[1]))
	small := map[string]map[byte]map[int8]uint16{"a": {'b': {}}}
	small["a"]['b'][-3] = 4
	fmt.Println(small)
}
