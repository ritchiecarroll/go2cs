// A DEFINED type over a struct whose fields go2cs stores as layout twins: `type DB B`, where B closes a load cycle
// through its slice and map fields (B.List, B.M: O2a's field twins), and `type DS S`, where S closes one through a
// named slice (Nodes: O2b's wrapper twin). The defined type has no fields of its own in C#; go2cs-gen gives it B's
// field accessors, and a twin field's address through it is the seam this row pins: writes, appends and map stores
// through &d.List, through *DB, through pointer-receiver methods and through reflect (Field, Addr, Set, Append,
// SetMapIndex), conversions to and from the struct, DeepEqual and printing.
package main

import (
	"fmt"
	"reflect"
	"sort"
	"unsafe"
)

type A struct {
	B   B
	Tag int
}

// B closes the cycle A -> B -> []A and A -> B -> map[string]A: both fields are twins.
type B struct {
	List []A
	M    map[string]A
	V    int
}

// DB is defined over B.
type DB B

// DD is defined over DB: a chain of definitions down to B.
type DD DB

func (d *DB) Push(tag int) { d.List = append(d.List, A{Tag: tag}) }

func (d *DB) Put(key string, tag int) {
	if d.M == nil {
		d.M = map[string]A{}
	}
	d.M[key] = A{Tag: tag}
}

func (d DB) Sum() int {
	total := d.V
	for _, a := range d.List {
		total += a.Tag
	}
	for _, a := range d.M {
		total += a.Tag
	}
	return total
}

// S closes the cycle through a named slice: Nodes is the twin.
type S struct {
	Next Nodes
	V    int
}

type Nodes []S

// DS is defined over S.
type DS S

func (d *DS) Grow(v int) { d.Next = append(d.Next, S{V: v}) }

func tags(list []A) []int {
	out := make([]int, len(list))
	for i, a := range list {
		out[i] = a.Tag
	}
	return out
}

func keys(m map[string]A) string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	s := ""
	for _, k := range ks {
		s += fmt.Sprintf("%s=%d ", k, m[k].Tag)
	}
	return s
}

func vs(list Nodes) []int {
	out := make([]int, len(list))
	for i, s := range list {
		out[i] = s.V
	}
	return out
}

func main() {
	// Through the field's address.
	var d DB
	p := &d.List
	*p = append(*p, A{Tag: 1})
	*p = append(*p, A{Tag: 2})
	(*p)[0].Tag = 10
	fmt.Println("addr list:", tags(d.List), len(d.List), tags(*p))

	pm := &d.M
	*pm = map[string]A{"a": {Tag: 3}}
	(*pm)["b"] = A{Tag: 4}
	fmt.Println("addr map:", keys(d.M), len(*pm))

	// Through *DB and its methods.
	pd := &d
	pd.List = append(pd.List, A{Tag: 5})
	pd.Push(6)
	pd.Put("c", 7)
	pd.V = 100
	fmt.Println("methods:", tags(d.List), keys(d.M), d.Sum())

	// A twin field's ADDRESS through a *DB (go2cs-gen's field-address accessor for a defined type).
	pl := &pd.List
	*pl = append(*pl, A{Tag: 8})
	(*pl)[0].Tag = 15
	pmm := &pd.M
	(*pmm)["d"] = A{Tag: 9}
	h := new(DB)
	hl := &h.List
	*hl = append(*hl, A{Tag: 16})
	hm := &h.M
	*hm = map[string]A{"h": {Tag: 17}}
	fmt.Println("ptr addr:", tags(d.List), keys(d.M), tags(h.List), keys(h.M), pl == &d.List, hl == &h.List)

	// A *DB made from an unsafe.Pointer is served through go2cs-gen's field-access properties (FieldAccessGenerator),
	// whose address property for a defined type names the forwarded accessor: over a DB, and over the B beneath it.
	pu := (*DB)(unsafe.Pointer(&d))
	pu.List = append(pu.List, A{Tag: 22})
	pu.List[0].Tag = 23
	pul := &pu.List
	*pul = append(*pul, A{Tag: 24})
	pu.M["u"] = A{Tag: 25}
	fmt.Println("unsafe:", tags(d.List), keys(d.M), len(pu.List), pul == &d.List)
	bb := B{List: []A{{Tag: 1}}, M: map[string]A{}}
	pb := (*DB)(unsafe.Pointer(&bb))
	pb.List = append(pb.List, A{Tag: 2})
	pbl := &pb.List
	(*pbl)[0].Tag = 3
	pbm := &pb.M
	(*pbm)["b"] = A{Tag: 4}
	fmt.Println("unsafe over B:", tags(bb.List), keys(bb.M), pbl == &bb.List)

	// A chain of definitions over the twin struct: DD's m_value is a DB.
	var dd DD
	dl := &dd.List
	*dl = append(*dl, A{Tag: 18})
	dd.M = map[string]A{"dd": {Tag: 19}}
	(&dd).List[0].Tag = 20
	pdd := &dd
	pdl := &pdd.List
	*pdl = append(*pdl, A{Tag: 21})
	fmt.Println("chain:", tags(dd.List), keys(dd.M), tags(DB(dd).List), reflect.TypeOf(dd),
		reflect.DeepEqual(dd, DD{List: []A{{Tag: 20}, {Tag: 21}}, M: map[string]A{"dd": {Tag: 19}}}))

	// The nested twin: an element's own B, reached through the defined type.
	d.List[1].B.List = append(d.List[1].B.List, A{Tag: 42})
	q := &d.List[1].B.List
	(*q)[0].Tag = 43
	fmt.Println("nested:", tags(d.List[1].B.List))

	// Conversions share the backing array and the map.
	b := B(d)
	b.List[0].Tag = 11
	// DODGE: Go writes this `b.M["a"] = A{Tag: 33}`. An element store through a twin map field read off a plain struct
	// variable converts to CS1612; seat claude/g-twin-map-elem-store restores the direct store as its red line.
	bm := b.M
	bm["a"] = A{Tag: 33}
	fmt.Println("convert:", tags(d.List), keys(d.M), b.V)
	back := DB(b)
	back.List = append(back.List[:1], A{Tag: 12})
	fmt.Println("back:", tags(back.List), tags(d.List))

	// Value copies.
	c := d
	c.List = append([]A(nil), d.List...)
	c.List[0].Tag = 99
	fmt.Println("copy:", tags(c.List), tags(d.List))

	// Reflect: Field, Addr, Set, Append, SetMapIndex.
	rv := reflect.ValueOf(&d).Elem()
	fmt.Println("reflect type:", rv.Type(), rv.Kind(), rv.NumField(), rv.Type().Field(0).Name, rv.Type().Field(0).Type)
	lf := rv.Field(0)
	lp := lf.Addr().Interface().(*[]A)
	*lp = append(*lp, A{Tag: 13})
	fmt.Println("reflect addr:", tags(d.List), lf.Len())
	lf.Set(reflect.Append(lf, reflect.ValueOf(A{Tag: 14})))
	lf.Index(0).Field(1).SetInt(20)
	fmt.Println("reflect set:", tags(d.List), lf.Len())
	mf := rv.FieldByName("M")
	mf.SetMapIndex(reflect.ValueOf("z"), reflect.ValueOf(A{Tag: 26}))
	fmt.Println("reflect map:", keys(d.M), mf.Len())
	rv.Field(1).Set(reflect.ValueOf(map[string]A{"only": {Tag: 1}}))
	fmt.Println("reflect map set:", keys(d.M))
	fmt.Println("reflect read:", rv.Field(0).Index(1).Field(1).Int(), rv.Field(2).Int())

	// DeepEqual: equal contents, then one element differs, then one map value differs.
	x := DB{List: []A{{Tag: 1}, {Tag: 2}}, M: map[string]A{"k": {Tag: 3}}, V: 4}
	y := DB{List: []A{{Tag: 1}, {Tag: 2}}, M: map[string]A{"k": {Tag: 3}}, V: 4}
	fmt.Println("deepequal same:", reflect.DeepEqual(x, y))
	y.List[1].Tag = 9
	fmt.Println("deepequal list differs:", reflect.DeepEqual(x, y))
	y.List[1].Tag = 2
	y.M["k"] = A{Tag: 8}
	fmt.Println("deepequal map differs:", reflect.DeepEqual(x, y))
	var nilD DB
	fmt.Println("deepequal nil vs empty:", reflect.DeepEqual(nilD, DB{List: []A{}}), reflect.DeepEqual(nilD, DB{}))

	// Printing.
	fmt.Printf("%v\n", x)
	fmt.Printf("%+v\n", DB{List: []A{{Tag: 1}}, V: 2})

	// The named-slice twin under a defined type.
	var s DS
	sp := &s.Next
	*sp = append(*sp, S{V: 1})
	s.Grow(2)
	(*sp)[0].V = 5
	s.Next[1].Next = append(s.Next[1].Next, S{V: 7})
	fmt.Println("ds:", vs(s.Next), vs(s.Next[1].Next), len(*sp))
	ss := S(s)
	ss.Next[0].V = 6
	fmt.Println("ds convert:", vs(s.Next))
	srv := reflect.ValueOf(&s).Elem().Field(0)
	srv.Set(reflect.Append(srv, reflect.ValueOf(S{V: 8})))
	np := srv.Addr().Interface().(*Nodes)
	*np = append(*np, S{V: 9})
	fmt.Println("ds reflect:", vs(s.Next), srv.Type(), srv.Len())
	t1 := DS{Next: Nodes{{V: 1}, {V: 2}}}
	t2 := DS{Next: Nodes{{V: 1}, {V: 3}}}
	fmt.Println("ds deepequal:", reflect.DeepEqual(t1, t1), reflect.DeepEqual(t1, t2))
	fmt.Printf("%v %+v\n", t1, t2)
}
