// Generic types of two arguments, nested ones, ones with arrays, and cycles of generic types only; with reflect and JSON.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// the shapes of TestStructLoadCycleRefused
type Expected[T any] struct {
	Null  bool
	Value T
}
type C struct {
	E    Expected[[]string]
	Back Expected[[]F]
}
type F struct {
	M Expected[C]
	N int
}
type E1[T any] struct{ V []T }
type G1[T any] struct {
	B G2[T]
	X T
}
type G2[T any] struct{ A E1[G1[T]] }
type H1[T any] struct {
	B H2[T]
	X T
}
type H2[T any] struct{ A E1[H1[int]] }

// two arguments, one by value; nested generics; arrays; funcs
type Pair[K comparable, V any] struct {
	Key  K
	Vals []V
	M    map[K]V
}
type Deep[T any] struct {
	P Pair[string, T]
	E E1[T]
	F func(T) int `json:"-"`
	A [2]*T
	Z [3]int
}
type Node struct {
	L    Link
	Name string
}
type Link struct {
	P Pair[int, Node]
	D Deep[Node]
	C chan2[Node]
}
type chan2[T any] struct {
	c chan T
	m map[string][]T
}
type Tree struct {
	In struct {
		Kids E1[Tree]
		N    int
	}
	ID int
}

func shapes() {
	f := F{N: 1}
	f.M.Value.Back.Value = append(f.M.Value.Back.Value, F{N: 2}, F{N: 3})
	f.M.Value.E.Value = []string{"s"}
	g := f
	g.M.Value.Back.Null = true
	g.M.Value.Back.Value[0].N = 20
	fmt.Println(f.M.Value.Back.Null, g.M.Value.Back.Null, f.M.Value.Back.Value[0].N, len(f.M.Value.Back.Value))
	b, err := json.Marshal(f)
	fmt.Println(string(b), err)
	var back F
	fmt.Println(json.Unmarshal(b, &back), reflect.DeepEqual(f, back), back.M.Value.Back.Value[1].N)

	x := G1[string]{X: "x"}
	x.B.A.V = append(x.B.A.V, G1[string]{X: "y"})
	h := H1[string]{X: "h"}
	h.B.A.V = append(h.B.A.V, H1[int]{X: 4})
	fmt.Println(x.B.A.V[0].X, h.B.A.V[0].X, x, h)
	fmt.Printf("%T %T\n", x.B.A, h.B.A)
	pa := &x.B.A
	pa.V = append(pa.V, G1[string]{X: "z"})
	ra := reflect.ValueOf(&x.B).Elem().Field(0).Addr().Interface().(*E1[G1[string]])
	fmt.Println(len(x.B.A.V), pa == ra, ra.V[1].X, reflect.TypeOf(x.B).Field(0).Name)

	n := Node{Name: "root"}
	n.L.P = Pair[int, Node]{Key: 5, Vals: []Node{{Name: "a"}}, M: map[int]Node{1: {Name: "m"}}}
	n.L.D.P.Key = "k"
	n.L.D.Z[1] = 7
	n.L.D.F = func(n Node) int { return len(n.Name) }
	n.L.D.A[0] = &Node{Name: "ptr"}
	n.L.C.m = map[string][]Node{"q": {n}}
	n.L.C.c = make(chan Node, 1)
	n.L.C.c <- n
	m := n
	m.L.D.Z[1] = 8
	m.L.P.Key++
	fmt.Println(n.L.D.Z, m.L.D.Z, n.L.P.Key, m.L.P.Key, n.L.D.F(n), n.L.D.A[0].Name, (<-m.L.C.c).L.P.Vals[0].Name, m.L.C.m["q"][0].L.P.M[1].Name)
	arr := [2]Node{n, m}
	arr[0].L.D.Z[0] = 1
	fmt.Println(n.L.D.Z, arr[0].L.D.Z, arr[1].L.D.Z)

	t := Tree{ID: 1}
	t.In.Kids.V = append(t.In.Kids.V, Tree{ID: 2})
	fmt.Println(t.In.Kids.V[0].ID, t.In.N, t)

	rt := reflect.TypeOf(Link{})
	for i := range rt.NumField() {
		fmt.Println(rt.Field(i).Name, rt.Field(i).Type)
	}
	rv := reflect.ValueOf(&n).Elem().FieldByName("L").FieldByName("P")
	rv.FieldByName("Key").SetInt(42)
	fmt.Println(n.L.P.Key, rv.FieldByName("Vals").Len(), rv.Type(), rv.CanSet())
	rv.Set(reflect.ValueOf(Pair[int, Node]{Key: 1}))
	fmt.Println(n.L.P.Key, len(n.L.P.Vals), reflect.DeepEqual(n.L.P, m.L.P))
}
