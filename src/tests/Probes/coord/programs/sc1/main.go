package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"example.com/sc1/lib"
)

type Age int

func (a Age) Less(b Age) bool { return a < b }
func (a Age) Add(b Age) Age   { return a + b }
func (a Age) Zero() Age       { return 0 }
func (a Age) String() string  { return fmt.Sprintf("age %d", int(a)) }

type Node struct {
	V    int
	Tags [2]int
}

func (n *Node) Less(o *Node) bool { return n.V < o.V }

type Vec struct{ X, Y int }

func (v Vec) Less(o Vec) bool { return v.X*v.X+v.Y*v.Y < o.X*o.X+o.Y*o.Y }
func (v Vec) Add(o Vec) Vec   { return Vec{v.X + o.X, v.Y + o.Y} }
func (v Vec) Zero() Vec       { return Vec{} }
func (v Vec) String() string  { return fmt.Sprintf("(%d %d)", v.X, v.Y) }

type Lesser[T any] interface{ Less(T) bool }

type Repo[T Lesser[T]] struct {
	name  string
	calls int
}

func (r *Repo[T]) Min(xs []T) (best T, ok bool) {
	r.calls++
	for i, x := range xs {
		if i == 0 || x.Less(best) {
			best, ok = x, true
		}
	}
	return
}

func (r Repo[T]) With(name string) Repo[T] { r.name = name; return r }

func (r *Repo[T]) Each(xs []T, f func(int, T) bool) {
	for i, x := range xs {
		if !f(i, x) {
			return
		}
	}
}

type Minner[T any] interface{ Min([]T) (T, bool) }

type Cmp[T Lesser[T]] struct{}

func (Cmp[T]) Compare(a, b T) int {
	switch {
	case a.Less(b):
		return -1
	case b.Less(a):
		return 1
	}
	return 0
}

type Comparator[T any] interface{ Compare(a, b T) int }

type Tree[T any, C Comparator[T]] struct {
	cmp  C
	vals []T
}

func (t *Tree[T, C]) Insert(v T) {
	i := 0
	for i < len(t.vals) && t.cmp.Compare(t.vals[i], v) < 0 {
		i++
	}
	t.vals = append(t.vals[:i], append([]T{v}, t.vals[i:]...)...)
}

type Two[K Lesser[K], V Lesser[V]] struct{ n int }

func (t Two[K, V]) Both(a, b K, c, d V) (bool, bool) { return a.Less(b), c.Less(d) }

type Index[T Lesser[T]] struct {
	Repo[T]
	sub *Cmp[T]
}

func build[T Lesser[T]](name string) *Repo[T] { return &Repo[T]{name: name} }

func generic[T Lesser[T]](xs ...T) string {
	var r Repo[T]
	m, ok := r.Min(xs)
	c := Cmp[T]{}
	return fmt.Sprint(m, ok, r.calls, c.Compare(xs[0], xs[len(xs)-1]))
}

func kind(v any) string {
	switch v.(type) {
	case Repo[Age]:
		return "Repo[Age]"
	case *Repo[Vec]:
		return "*Repo[Vec]"
	case Cmp[*Node]:
		return "Cmp[*Node]"
	case lib.Sorter[Age]:
		return "lib.Sorter[Age]"
	case *lib.Sorter[*Node]:
		return "*lib.Sorter[*Node]"
	}
	return "?"
}

func main() {
	r := build[Age]("ages")
	m, ok := r.Min([]Age{3, 1, 2})
	fmt.Println(m, ok, r.calls, r.name, r.With("other").name, r.name)
	r.Each([]Age{5, 6, 7}, func(i int, a Age) bool { fmt.Print(i, a, ";"); return i < 1 })
	fmt.Println()

	rn := Repo[*Node]{name: "nodes"}
	n, _ := rn.Min([]*Node{{V: 9}, {V: 4, Tags: [2]int{1, 2}}})
	n.Tags[0] = 7
	fmt.Println(n.V, n.Tags, rn.calls)

	var mi Minner[Vec] = &Repo[Vec]{}
	v, _ := mi.Min([]Vec{{3, 4}, {1, 1}})
	fmt.Println(v, kind(mi), kind(Repo[Age]{}), kind(Cmp[*Node]{}), kind(Repo[Vec]{}))

	t := &Tree[Age, Cmp[Age]]{}
	for _, a := range []Age{5, 2, 9, 1} {
		t.Insert(a)
	}
	fmt.Println(t.vals)
	tp := Tree[*Node, *Cmp[*Node]]{cmp: &Cmp[*Node]{}}
	for _, k := range []int{3, 1, 2} {
		tp.Insert(&Node{V: k})
	}
	for _, x := range tp.vals {
		fmt.Print(x.V, " ")
	}
	fmt.Println()

	a, b := Two[Age, Vec]{n: 1}.Both(1, 2, Vec{5, 5}, Vec{1, 1})
	fmt.Println(a, b)

	ix := Index[Vec]{Repo: Repo[Vec]{name: "ix"}, sub: &Cmp[Vec]{}}
	mv, _ := ix.Min([]Vec{{2, 2}, {0, 1}})
	fmt.Println(mv, ix.calls, ix.sub.Compare(Vec{1, 0}, Vec{0, 1}), ix.With("w").name)

	fmt.Println(generic(Age(4), Age(2)), generic(Vec{1, 2}, Vec{0, 1}))

	s := lib.NewSorter[Age](true)
	fmt.Println(s.Sort([]Age{1, 3, 2}), s.Max(4, 7), s.Desc, s.Sort([]Age{1, 3, 2}))
	fmt.Println(lib.SortWith(lib.Sorter[Vec]{}, Vec{3, 3}, Vec{1, 1}), lib.Use[Age](*s, []Age{8, 6}))
	ln := lib.Named[*Node]{Name: "ln"}
	for _, x := range ln.Sort([]*Node{{V: 2}, {V: 1}}) {
		fmt.Print(x.V, " ")
	}
	fmt.Println(ln.Name, ln.Max(&Node{V: 1}, &Node{V: 5}).V, ln.Desc)
	fmt.Println(kind(*s), kind(&ln.Sorter), kind(ln.Sorter))

	var sum lib.Sum[Vec]
	fmt.Println(sum.All(Vec{1, 2}, Vec{3, 4}), sum.Text(Vec{1, 1}), lib.Sum[Age]{}.All(1, 2, 3))

	f := (*Repo[Age]).Min
	g := Cmp[Age].Compare
	h := lib.Sorter[Age].Sort
	bound := r.Min
	x1, _ := f(r, []Age{7, 6})
	x2, _ := bound([]Age{5, 9})
	fmt.Println(x1, g(Cmp[Age]{}, 1, 2), h(lib.Sorter[Age]{}, []Age{2, 1}), x2, r.calls)

	set := map[any]int{Repo[Age]{name: "k"}: 1, Cmp[Age]{}: 2, lib.Sorter[Age]{Desc: true}: 3}
	fmt.Println(set[Repo[Age]{name: "k"}], set[Cmp[Age]{}], set[lib.Sorter[Age]{Desc: true}], set[lib.Sorter[Vec]{Desc: true}], set[Cmp[Vec]{}])
	fmt.Println(Repo[Age]{name: "a"} == Repo[Age]{name: "a"}, any(Cmp[Age]{}) == any(Cmp[Vec]{}))

	fmt.Printf("%T %T %T %T\n", Repo[Age]{}, &Cmp[*Node]{}, lib.Sorter[Vec]{}, lib.Named[Age]{})
	fmt.Printf("%v %+v %#v\n", Repo[Age]{name: "p"}, lib.Sorter[Age]{Desc: true}, Cmp[Age]{})
	rt := reflect.TypeOf(&Repo[Age]{})
	for i := range rt.NumMethod() {
		fmt.Print(rt.Method(i).Name, " ", rt.Method(i).Type, "; ")
	}
	fmt.Println(rt.Elem().Name(), rt.Elem().NumField(), reflect.TypeOf(lib.Sorter[Age]{}).NumMethod())
	js, _ := json.Marshal(struct {
		S lib.Sorter[Age]
		N lib.Named[Vec]
	}{lib.Sorter[Age]{Desc: true}, lib.Named[Vec]{Name: "x"}})
	fmt.Println(string(js))
	var back lib.Named[Vec]
	fmt.Println(json.Unmarshal([]byte(`{"Desc":true,"Name":"y"}`), &back), back)

	_, isA := any(r).(Minner[Age])
	_, isV := any(r).(Minner[Vec])
	_, isS := any(*s).(lib.Sorting[Age])
	fmt.Println(isA, isV, isS)

	done := make(chan Age, 1)
	go func(q *Repo[Age]) { z, _ := q.Min([]Age{3, 2}); done <- z }(r)
	fmt.Println(<-done)
	defer func(c Cmp[Age]) { fmt.Println("deferred", c.Compare(2, 1)) }(Cmp[Age]{})
}
