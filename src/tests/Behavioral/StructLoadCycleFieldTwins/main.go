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

func main() {
	fmt.Println("tree:", count(tree()))
	writes()
	reflection()
	printing()
	schemas()
	arraysAndChans()
}
