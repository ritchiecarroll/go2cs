// A struct that reaches itself by value through a NAMED slice or channel type (O2b), through a field of a generic
// struct, or through a named array. .NET refuses to load the C# such a cycle becomes when the link is a generic
// struct; go2cs stores the named type's value in a non-generic form .NET loads and keeps its Go name, type and
// behavior. This row pins the shapes and everything a stored-apart value could get wrong: writes through every
// addressable form and through methods, value copies, reflect, DeepEqual, comparability, printing and JSON.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

// The ordinary tree: the cycle closes through the named slice's own value.
type Node struct {
	Name string `json:"name"`
	Kids Nodes  `json:"kids,omitempty"`
}

type Nodes []Node

func (n Nodes) Count() int {
	total := len(n)
	for _, c := range n {
		total += c.Kids.Count()
	}
	return total
}

func (n *Nodes) Add(x Node) { *n = append(*n, x) }

// A named channel closes the cycle the same way.
type Job struct {
	id   int
	next Queue
}

type Queue chan Job

// A GENERIC named slice closes it, and so does a named type over a named slice.
type Tree[T any] struct {
	v    T
	kids Forest[T]
}

type Forest[T any] []Tree[T]

func (f *Forest[T]) Plant(v T) { *f = append(*f, Tree[T]{v: v}) }

type Branch struct {
	label string
	kids  Twigs
}

type Twigs Branches

type Branches []Branch

// A field of a GENERIC struct closes it.
type GA[T any] struct {
	v T
	b GB[T]
}

type GB[T any] struct{ list []GA[T] }

// A field of an ANONYMOUS struct closes it.
type AnonA struct {
	s struct {
		tag  string
		list []AnonB
	}
}

type AnonB struct{ a AnonA }

// A named array holds its value by reference already, so this cycle needs nothing.
type ArrA struct {
	tag int
	b   Arr
}

type Arr [2][]ArrA

func tree() Node {
	leaf := Node{Name: "leaf"}
	mid := Node{Name: "mid", Kids: Nodes{leaf, leaf}}
	return Node{Name: "root", Kids: Nodes{mid}}
}

func kidsOf(n *Node) Nodes { return n.Kids }

func writes() {
	root := tree()
	fmt.Println("tree:", root.Kids.Count(), len(root.Kids), cap(root.Kids) >= 1)
	p := &root
	p.Kids = append(p.Kids, Node{Name: "added"})
	(*p).Kids[0].Name = "mid2"
	p.Kids.Add(Node{Name: "viaMethod"})
	ks := &p.Kids
	*ks = append(*ks, Node{Name: "viaPtr"})
	ks.Add(Node{Name: "viaPtrMethod"})
	// A call result is not addressable, but its elements are: the write lands in the shared backing array.
	kidsOf(p)[0].Name = "mid3"
	names := []string{}
	for _, k := range root.Kids {
		names = append(names, k.Name)
	}
	fmt.Println("writes:", root.Kids.Count(), len(root.Kids), names)

	// A copy copies the slice header and shares its backing array, as Go does.
	cp := root
	cp.Kids = cp.Kids[:1]
	cp.Kids[0].Name = "shared"
	fmt.Println("copy:", len(root.Kids), len(cp.Kids), root.Kids[0].Name)

	plain := []Node(root.Kids[1:3])
	back := Nodes(plain)
	back[0].Name = "converted"
	sort.Slice(root.Kids, func(i, j int) bool { return root.Kids[i].Name < root.Kids[j].Name })
	fmt.Println("convert:", len(plain), len(back), root.Kids[0].Name, root.Kids[len(root.Kids)-1].Name)

	var empty Nodes
	fmt.Println("nil:", empty == nil, len(empty), empty.Count())
	empty.Add(Node{Name: "first"})
	fmt.Println("grown:", empty == nil, len(empty), empty[0].Name)
}

func reflection() {
	t := reflect.TypeOf(Nodes{})
	fmt.Println("reflect type:", t.Name(), t.Kind(), t.Elem().Name(), t.Elem().NumField(), t.Elem().Field(1).Type)
	v := reflect.ValueOf(tree())
	k := v.FieldByName("Kids")
	fmt.Println("reflect value:", k.Kind(), k.Type(), k.Len(), k.Index(0).FieldByName("Name"))
	fmt.Println("comparable:", reflect.TypeOf(Node{}).Comparable(), reflect.TypeOf(Job{}).Comparable(),
		reflect.TypeOf(ArrA{}).Comparable())
	a, b := tree(), tree()
	fmt.Println("deepequal same:", reflect.DeepEqual(a, b), reflect.DeepEqual(a.Kids, b.Kids))
	b.Kids[0].Kids[1].Name = "other"
	fmt.Println("deepequal differ:", reflect.DeepEqual(a, b), reflect.DeepEqual(a.Kids, b.Kids))
	x, y := Nodes{{Name: "x"}}, Nodes{{Name: "y"}}
	fmt.Println("deepequal lists:", reflect.DeepEqual(x, y), reflect.DeepEqual(x, x))
	settable := reflect.ValueOf(&a).Elem().FieldByName("Kids")
	settable.Set(reflect.Append(settable, reflect.ValueOf(Node{Name: "reflected"})))
	fmt.Println("reflect set:", len(a.Kids), a.Kids[len(a.Kids)-1].Name)
	nv := reflect.ValueOf(Nodes{{Name: "one"}, {Name: "two"}})
	fmt.Println("reflect slice:", nv.Len(), nv.Slice(1, 2).Index(0).Field(0), nv.Interface().(Nodes).Count())
}

func printing() {
	n := Node{Name: "p", Kids: Nodes{{Name: "c"}}}
	fmt.Printf("print: %v\n", n)
	fmt.Printf("print+: %+v\n", n)
	fmt.Printf("print kids: %v %d\n", n.Kids, len(n.Kids))

	data, err := json.Marshal(tree())
	fmt.Println("json:", string(data), err)
	var back Node
	err = json.Unmarshal(data, &back)
	fmt.Println("json back:", back.Name, back.Kids.Count(), back.Kids[0].Kids[1].Name, err, reflect.DeepEqual(tree(), back))
}

func channels() {
	j := Job{id: 1, next: make(Queue, 2)}
	j.next <- Job{id: 2}
	j.next <- j
	got := <-j.next
	fmt.Println("chan:", len(j.next), cap(j.next), got.id, got.next == nil, (<-j.next).next == j.next)
	pj := &j
	pj.next = make(Queue, 1)
	pj.next <- Job{id: 3}
	close(pj.next)
	ids := []int{}
	for x := range j.next {
		ids = append(ids, x.id)
	}
	fmt.Println("chan range:", ids, reflect.TypeOf(j.next).Kind(), reflect.TypeOf(j.next).Elem().Name())
}

func generics() {
	g := GA[int]{v: 1}
	g.b.list = append(g.b.list, GA[int]{v: 2}, GA[int]{v: 3})
	pg := &g
	pg.b.list[0].v = 20
	pg.b.list[1].b.list = append(pg.b.list[1].b.list, GA[int]{v: 4})
	fmt.Println("generic:", len(g.b.list), g.b.list[0].v, g.b.list[1].b.list[0].v)
	h := g
	h.b.list[0].v = 21
	fmt.Println("generic copy:", g.b.list[0].v, reflect.DeepEqual(g, h), reflect.TypeOf(g.b).Field(0).Type)
	fmt.Printf("generic print: %v\n", g)
}

func genericWrappers() {
	t := Tree[string]{v: "root"}
	t.kids.Plant("a")
	t.kids.Plant("b")
	t.kids[1].kids.Plant("b1")
	pt := &t
	pt.kids[0].v = "a2"
	c := t
	c.kids = c.kids[:1]
	fmt.Println("generic wrapper:", len(t.kids), t.kids[0].v, t.kids[1].kids[0].v, len(c.kids), reflect.DeepEqual(t, c))
	k := reflect.ValueOf(t).FieldByName("kids")
	fmt.Println("generic wrapper reflect:", k.Type(), k.Len(), k.Index(1).FieldByName("kids").Len())
	fmt.Printf("generic wrapper print: %v\n", t)

	b := Branch{label: "top"}
	b.kids = append(b.kids, Branch{label: "x"}, Branch{label: "y"})
	b.kids[0].kids = Twigs(Branches{{label: "x1"}})
	bs := Branches(b.kids)
	bs[1].label = "y2"
	fmt.Println("named of named:", len(b.kids), b.kids[1].label, b.kids[0].kids[0].label, reflect.TypeOf(b.kids).Name(),
		reflect.DeepEqual(b.kids, Twigs(bs)))
	fmt.Printf("named of named print: %+v\n", b)
}

func anonymous() {
	var a AnonA
	a.s.tag = "t"
	a.s.list = append(a.s.list, AnonB{}, AnonB{})
	a.s.list[1].a.s.tag = "inner"
	pa := &a
	pa.s.list[0].a.s.list = append(pa.s.list[0].a.s.list, AnonB{})
	fmt.Println("anonymous:", a.s.tag, len(a.s.list), a.s.list[1].a.s.tag, len(a.s.list[0].a.s.list))
	fmt.Printf("anonymous print: %+v\n", a)
}

func arrays() {
	a := ArrA{tag: 1}
	a.b[1] = append(a.b[1], ArrA{tag: 2}, ArrA{tag: 3})
	pa := &a
	pa.b[1][0].tag = 20
	c := a
	c.b[0] = append(c.b[0], ArrA{tag: 9})
	fmt.Println("array:", len(a.b[0]), len(a.b[1]), a.b[1][0].tag, a.b[1][1].tag, len(c.b[0]))
	fmt.Println("array reflect:", reflect.TypeOf(a.b).Kind(), reflect.TypeOf(a.b).Len(), reflect.DeepEqual(a, c))
}

func main() {
	writes()
	reflection()
	printing()
	channels()
	generics()
	genericWrappers()
	anonymous()
	arrays()
}
