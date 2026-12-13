// A struct that reaches itself by value through another struct and a slice, map, array or channel FIELD (W9).
// .NET refuses to load the C# such a cycle becomes; go2cs stores the field that closes it in a non-generic form .NET
// loads and keeps the Go field's name, type and behavior. This row pins the shapes and everything a stored-apart
// field could get wrong: writes through every addressable form, value copies, reflect, DeepEqual, comparability,
// printing and JSON.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"go/twinlib"
)

// protobuf's descriptor shape (internal/filedesc): the field that closes the cycle is Messages.List.
type Message struct {
	Name string
	L1   MessageL1
}

type MessageL1 struct{ Messages Messages }

type Messages struct{ List []Message }

// kube-openapi's JSON-schema shape: Schema embeds SchemaProps, which holds []Schema and map[string]Schema.
type SchemaProps struct {
	Type       string            `json:"type,omitempty"`
	AllOf      []Schema          `json:"allOf,omitempty"`
	Properties map[string]Schema `json:"properties,omitempty"`
}

type Schema struct {
	SchemaProps
	Title string `json:"title,omitempty"`
}

// One hop through an array of slices, and through a channel.
type ArrA struct {
	tag int
	b   ArrB
}

type ArrB struct{ arr [2][]ArrA }

type ChanA struct{ b ChanB }

type ChanB struct{ c chan ChanA }

// A field named like its own struct takes a different C# name (a member cannot share its type's name); stored apart,
// it keeps its Go name in reflect and printing and is written through every addressable form, generic too.
type RNode struct{ k RKids }

type RKids struct {
	RKids []RNode
	n     int
}

type GNode[T any] struct{ g GKids[T] }

type GKids[T any] struct {
	GKids []GNode[T]
	v     T
}

// A stored-apart field promoted into a struct named like it.
type Outer struct {
	Inner
	n int
}

type Inner struct{ Outer []ONode }

type ONode struct{ o Outer }

// A stored-apart map keeps the array dims of its element and of its key, which reflect reports.
type DNode struct{ h DHolder }

type DHolder struct {
	M map[string][2]DNode
	P map[[2]int]DNode
}

// Field names C# reserves take a different C# name too, exported or not.
type SNode struct{ h SHolder }

type SHolder struct {
	Equals []SNode
	slice  []SNode
}

// A struct of another package embedding the sub-library's renamed stored-apart field's struct.
type E struct {
	twinlib.Kids
	n int
}

func tree() Message {
	leaf := Message{Name: "leaf"}
	mid := Message{Name: "mid", L1: MessageL1{Messages: Messages{List: []Message{leaf, leaf}}}}
	return Message{Name: "root", L1: MessageL1{Messages: Messages{List: []Message{mid}}}}
}

func count(m Message) int {
	n := 1
	for _, c := range m.L1.Messages.List {
		n += count(c)
	}
	return n
}

func getMessages(m *Message) Messages { return m.L1.Messages }

func writes() {
	root := tree()
	p := &root
	p.L1.Messages.List = append(p.L1.Messages.List, Message{Name: "added"})
	(*p).L1.Messages.List[0].Name = "mid2"
	ms := &p.L1.Messages
	ms.List = append(ms.List, Message{Name: "viaPtr"})
	list := &p.L1.Messages.List
	*list = append(*list, Message{Name: "viaFieldPtr"})
	// A call result is not addressable, but its slice's elements are: the write lands in the shared backing array.
	getMessages(p).List[0].Name = "mid3"
	fmt.Println("writes:", count(root), len(root.L1.Messages.List), root.L1.Messages.List[0].Name,
		root.L1.Messages.List[1].Name, root.L1.Messages.List[2].Name, root.L1.Messages.List[3].Name)

	// A struct copy copies the slice header and shares its backing array, as Go does.
	cp := root
	cp.L1.Messages.List = cp.L1.Messages.List[:1]
	cp.L1.Messages.List[0].Name = "shared"
	fmt.Println("copy:", len(root.L1.Messages.List), len(cp.L1.Messages.List), root.L1.Messages.List[0].Name)
}

func reflection() {
	t := reflect.TypeOf(Messages{})
	f := t.Field(0)
	fmt.Println("reflect field:", t.NumField(), f.Name, f.Type, f.Type.Kind(), f.Type.Elem().Name())
	v := reflect.ValueOf(tree())
	l := v.FieldByName("L1").FieldByName("Messages").FieldByName("List")
	fmt.Println("reflect value:", l.Kind(), l.Len(), l.Index(0).FieldByName("Name"))
	fmt.Println("comparable:", reflect.TypeOf(Message{}).Comparable(), reflect.TypeOf(Messages{}).Comparable(),
		reflect.TypeOf(ArrB{}).Comparable())
	a, b := tree(), tree()
	fmt.Println("deepequal same:", reflect.DeepEqual(a, b))
	b.L1.Messages.List[0].L1.Messages.List[1].Name = "other"
	fmt.Println("deepequal differ:", reflect.DeepEqual(a, b))
	// Equal-length slices with different contents must differ, both as fields and through a named copy.
	x := Messages{List: []Message{{Name: "x"}}}
	y := Messages{List: []Message{{Name: "y"}}}
	fmt.Println("deepequal lists:", reflect.DeepEqual(x, y), reflect.DeepEqual(x, x))
	settable := reflect.ValueOf(&a).Elem().FieldByName("L1").FieldByName("Messages").FieldByName("List")
	settable.Set(reflect.Append(settable, reflect.ValueOf(Message{Name: "reflected"})))
	fmt.Println("reflect set:", len(a.L1.Messages.List), a.L1.Messages.List[len(a.L1.Messages.List)-1].Name)
}

func printing() {
	m := Message{Name: "p", L1: MessageL1{Messages: Messages{List: []Message{{Name: "c"}}}}}
	fmt.Printf("print: %v\n", m)
	fmt.Printf("print+: %+v\n", m)
}

func schemas() {
	s := Schema{SchemaProps: SchemaProps{Type: "object", Properties: map[string]Schema{}}, Title: "root"}
	s.Properties["name"] = Schema{SchemaProps: SchemaProps{Type: "string"}}
	s.AllOf = append(s.AllOf, Schema{Title: "base", SchemaProps: SchemaProps{Type: "object"}})
	ps := &s.SchemaProps
	ps.AllOf[0].Title = "base2"
	keys := make([]string, 0, len(s.Properties))
	for k := range s.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("schema:", s.Type, len(s.AllOf), s.AllOf[0].Title, keys, s.Properties["name"].Type)

	data, err := json.Marshal(s)
	fmt.Println("json:", string(data), err)
	var back Schema
	err = json.Unmarshal(data, &back)
	fmt.Println("json back:", back.Title, back.Type, len(back.AllOf), back.AllOf[0].Title, back.Properties["name"].Type, err,
		reflect.DeepEqual(s, back))
}

func arraysAndChans() {
	a := ArrA{tag: 1}
	a.b.arr[1] = append(a.b.arr[1], ArrA{tag: 2}, ArrA{tag: 3})
	pa := &a
	pa.b.arr[1][0].tag = 20
	fmt.Println("array:", len(a.b.arr[0]), len(a.b.arr[1]), a.b.arr[1][0].tag, a.b.arr[1][1].tag)

	c := ChanA{b: ChanB{c: make(chan ChanA, 2)}}
	c.b.c <- ChanA{}
	c.b.c <- c
	got := <-c.b.c
	fmt.Println("chan:", len(c.b.c), cap(c.b.c), got.b.c == nil, (<-c.b.c).b.c == c.b.c)
}

func renamed() {
	var k RKids
	k.RKids = append(k.RKids, RNode{})
	pk := &k
	pk.RKids = append(pk.RKids, RNode{k: RKids{n: 7}})
	ref := &pk.RKids
	*ref = append(*ref, RNode{})
	f := reflect.TypeOf(k).Field(0)
	fmt.Println("renamed:", len(k.RKids), k.RKids[1].k.n, f.Name, f.Type)
	fmt.Printf("renamed print: %v %+v\n", RKids{n: 1}, RKids{RKids: []RNode{{}}, n: 2})

	g := GKids[int]{v: 3}
	g.GKids = append(g.GKids, GNode[int]{})
	pg := &g
	pg.GKids = append(pg.GKids, GNode[int]{g: GKids[int]{v: 4}})
	gf := reflect.TypeOf(g).Field(0)
	fmt.Println("generic renamed:", len(g.GKids), g.GKids[1].g.v, gf.Name, gf.Type)
	fmt.Printf("generic renamed print: %v\n", GKids[int]{v: 5})
	fmt.Println("generic renamed deepequal:", reflect.DeepEqual(GKids[int]{v: 5}, GKids[int]{v: 5}),
		reflect.DeepEqual(g, GKids[int]{v: 3}))

	var o Outer
	o.Outer = append(o.Outer, ONode{})
	po := &o
	po.Outer = append(po.Outer, ONode{o: Outer{n: 9}})
	fmt.Println("promoted renamed:", len(o.Outer), o.Outer[1].o.n, reflect.TypeOf(o).Field(0).Type.Field(0).Name)
}

func dims() {
	t := reflect.TypeOf(DHolder{})
	fmt.Println("dims:", t.Field(0).Type, t.Field(1).Type)
	h := DHolder{M: map[string][2]DNode{"a": {}}, P: map[[2]int]DNode{{1, 2}: {}}}
	for k := range h.P {
		fmt.Println("dims key:", k, reflect.TypeOf(k))
	}
	fmt.Println("dims value:", len(h.M["a"]), reflect.ValueOf(h).Field(0).MapIndex(reflect.ValueOf("a")).Type())
}

// The control for the dims lines: a plain struct, no twin, whose maps hold arrays as key and as value. A Value read
// out of a map (MapIndex, MapKeys, MapRange's Key and Value) is typed by the map's declared key or element type,
// array lengths included, as Type().Key() and Type().Elem() are.
type PHolder struct {
	M map[string][2]int
	K map[[3]int]int
}

func mapdims() {
	p := PHolder{M: map[string][2]int{"a": {1, 2}}, K: map[[3]int]int{{1, 2, 3}: 4}}
	v := reflect.ValueOf(p)
	fmt.Println("plain index:", v.Field(0).MapIndex(reflect.ValueOf("a")).Type(), v.Field(0).MapIndex(reflect.ValueOf("a")).Len())
	fmt.Println("plain keys:", v.Field(1).MapKeys()[0].Type(), v.Field(1).MapKeys()[0].Len())
	it := v.Field(0).MapRange()
	for it.Next() {
		fmt.Println("plain range:", it.Key().Type(), it.Value().Type(), it.Value().Index(1))
	}
	m := reflect.ValueOf(map[[2]string][2][3]int{{"x", "y"}: {}})
	fmt.Println("plain nested:", m.MapKeys()[0].Type(), m.MapIndex(m.MapKeys()[0]).Type())
}

func reserved() {
	s := SHolder{Equals: []SNode{{}}, slice: []SNode{{}, {}}}
	ps := &s
	ps.Equals = append(ps.Equals, SNode{h: SHolder{slice: []SNode{{}}}})
	ps.slice = append(ps.slice, SNode{})
	fmt.Println("reserved:", len(s.Equals), len(s.slice), len(s.Equals[1].h.slice),
		reflect.TypeOf(s).Field(0).Name, reflect.TypeOf(s).Field(1).Name)
	fmt.Printf("reserved print: %+v\n", SHolder{Equals: []SNode{{}}, slice: []SNode{}})
}

func foreign() {
	var k twinlib.Kids
	p := &k
	p.Kids = append(p.Kids, twinlib.Node{Tag: 1})
	k.Kids = append(k.Kids, twinlib.Node{Tag: 2})
	ref := &p.Kids
	*ref = append(*ref, twinlib.Node{Tag: 3})
	f := reflect.TypeOf(k).Field(0)
	fmt.Println("foreign:", len(k.Kids), k.Kids[2].Tag, f.Name, f.Type)

	e := E{Kids: k, n: 1}
	pe := &e
	pe.Kids.Kids = append(pe.Kids.Kids, twinlib.Node{Tag: 4})
	pe.N = 8
	fmt.Println("foreign embed:", len(e.Kids.Kids), e.Kids.Kids[3].Tag, e.N, len(k.Kids))
	fmt.Printf("foreign print: %+v\n", twinlib.Kids{Kids: []twinlib.Node{{Tag: 5}}, N: 6})
}

func main() {
	fmt.Println("tree:", count(tree()))
	writes()
	reflection()
	printing()
	schemas()
	arraysAndChans()
	renamed()
	dims()
	mapdims()
	reserved()
	foreign()
}
