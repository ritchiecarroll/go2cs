package main

import (
	"fmt"

	"ForeignPairStructConversion/lib"
	"ForeignPairStructConversion/other"
)

func table(t lib.Table) string {
	return fmt.Sprint(t.In, t.Make(1), t.Map, t.Ptr.A, t.List, t.Arr, t.N)
}

// rows gives the named struct as the one with no name.
func rows(t lib.Table) struct {
	In   struct{ A int }
	Make func(int) struct{ B string }
	Map  map[string]struct{ A int }
	Ptr  *struct{ A int }
	List []struct{ A int }
	Arr  [2]struct{ A int }
	N    int
} {
	return t
}

func changed(r lib.Record) {
	r.Arr[0].A = 99
	r.N = 98
	fmt.Println("changed:", r.Arr, r.N)
}

// written converts to the struct type written out.
func written() {
	p := lib.Pair{N: [2]int{1, 2}}
	q := struct {
		In struct{ A int }
		N  [2]int
	}(p)
	q.In.A = 3
	q.N[0] = 4
	fmt.Println("written out:", p, q, lib.Pair(q) == p)

	lib.Pairs = struct {
		In struct{ A int }
		N  [2]int
	}(*lib.NewPair())
	n := struct {
		In struct{ A int }
		N  [2]int
	}(*lib.NewPair()).N
	n[1] = 7
	fmt.Println("a call:", lib.Pairs, n)

	var a any = (struct {
		In struct{ A int }
		N  [2]int
	})(p)
	_, named := a.(lib.Pair)
	_, unnamed := a.(struct {
		In struct{ A int }
		N  [2]int
	})
	fmt.Println("type:", named, unnamed)
}

// nested converts and assigns structs of other packages whose fields hold a struct with no name.
func nested() {
	t := lib.Table(lib.Rows)
	t.In.A = 10
	t.Arr[0].A = 11
	t.List[0].A = 12
	t.Ptr.A = 13
	fmt.Println("from no name:", table(t), lib.Rows.In, lib.Rows.Arr, lib.Rows.List, lib.Rows.Ptr.A)

	v := lib.Rows
	v = t
	v.N++
	fmt.Println("assigned:", table(v), t.N)

	r := lib.Record(t)
	r.Arr[1].A = 20
	fmt.Println("two files:", table(lib.Table(r)), t.Arr)
	lib.Rows = r
	fmt.Println("to a package variable:", table(lib.Rows))

	b := rows(t)
	b.In.A = 30
	fmt.Println("result:", b.In, t.In, b.N)

	d := lib.Defined(t)
	d.N = 40
	fmt.Println("defined over it:", lib.Record(d).N)

	changed(lib.Record(t))
	changed(lib.Rows)
	fmt.Println("kept:", t.Arr, t.N, lib.Rows.Arr)

	h := lib.Holder{N: 4}
	h.In.A = 3
	p := other.Part(h)
	p.In.B = 6
	fmt.Println("two packages:", h.In, p.In, p.N, other.Sum(h), other.Sum(lib.Holder(p)), lib.Holder(p) == h)

	w := other.Watch{Done: make(chan struct{}, 1), Set: map[string]struct{}{"x": {}}, N: [2]int{1, 2}}
	s := lib.Signals(w)
	s.N[0] = 3
	s.Done <- struct{}{}
	s.Set["y"] = struct{}{}
	fmt.Println("the empty struct:", len(w.Done), len(w.Set), w.N, other.Watch(s).N)

	written()

	var a any = t
	_, isTable := a.(lib.Table)
	_, isRecord := a.(lib.Record)
	fmt.Println("types:", isTable, isRecord)
}
