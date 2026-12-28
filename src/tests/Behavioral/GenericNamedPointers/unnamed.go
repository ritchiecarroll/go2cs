package main

import "fmt"

// A generic named pointer over an UNNAMED STRUCT that names the type's parameters. A value of it is made from the struct
// written out, with the type arguments in place or in another function's parameters: one Go type each time.
type entry[K comparable, V any] *struct {
	Key K
	Val V
}

// The same struct in another declaration, whose parameter has another name.
type cell[T any] *struct{ Val T }
type other[U any] *struct{ Val U }

// The field of the second is named like its parameter.
type plain[T any] *struct{ V T }
type sameName[V any] *struct{ V V }

type cells[T any] *[]struct {
	A T
	B []T
}
type byName[K comparable] *map[K]struct{ Name K }

type branch[K comparable, V any] *struct {
	Key   K
	Inner struct{ A, B V }
	Left  *struct{ Val V }
}

type chained[T any] *struct {
	Next *chained[T]
	V    T
}

type base[T any] struct{ B T }

func (b *base[T]) get() T { return b.B }

type embeds[T any] *struct {
	base[T]
	n int
}

// The struct names no parameter.
type tagOnly[T any] *struct{ N int }

type flag cell[bool]
type twice[T any] **struct{ Val T }

func makeEntry[A comparable, B any](a A, b B) entry[A, B] {
	return &struct {
		Key A
		Val B
	}{a, b}
}

func swapEntry[K comparable](e entry[K, K]) { e.Key, e.Val = e.Val, e.Key }

func recast[T any](c cell[T]) other[T] { return other[T](c) }

func takeCell(c cell[string]) string { return c.Val }

func inFunction[T any](v T) T {
	type local *struct{ v T }
	l := local(&struct{ v T }{v})
	w := *l
	return w.v
}

func unnamed() {
	e := makeEntry("a", 1)
	e.Val++
	fmt.Println(e.Key, e.Val, *e)
	fmt.Printf("%T\n", e)
	q := entry[int, int](&struct {
		Key int
		Val int
	}{3, 4})
	swapEntry(q)
	fmt.Println(q.Key, q.Val, q == nil)
	var none entry[string, bool]
	fmt.Println(none == nil)
	n := entry[string, bool](new(struct {
		Key string
		Val bool
	}))
	n.Val = true
	c := *n
	c.Key = "c"
	fmt.Println(n.Key == "", n.Val, c)
	var a any = e
	_, ok := a.(entry[string, int])
	_, no := a.(entry[string, string])
	fmt.Println(ok, no)

	fmt.Println(takeCell(&struct{ Val string }{"x"}))
	o := recast(cell[int](&struct{ Val int }{40}))
	o.Val++
	var raw *struct{ Val int } = o
	raw.Val++
	fmt.Println(o.Val, raw == o, *raw == struct{ Val int }{42}, cell[int](raw) == cell[int](o))
	a = raw
	_, isRaw := a.(*struct{ Val int })
	_, isCell := a.(cell[int])
	fmt.Println(isRaw, isCell)

	pl := plain[string](&struct{ V string }{"v"})
	nm := sameName[string](pl)
	nm.V += "w"
	fmt.Println(pl.V, *nm, inFunction(*pl).V)

	l := cells[int](&[]struct {
		A int
		B []int
	}{{1, []int{2}}, {A: 3}})
	*l = append(*l, struct {
		A int
		B []int
	}{5, nil})
	fmt.Println(len(*l), (*l)[0].B, (*l)[2].A)

	m := byName[string](&map[string]struct{ Name string }{"k": {"v"}})
	(*m)["z"] = struct{ Name string }{"y"}
	fmt.Println(len(*m), (*m)["k"].Name, (*m)["z"])

	t := branch[int, string](&struct {
		Key   int
		Inner struct{ A, B string }
		Left  *struct{ Val string }
	}{Key: 1})
	t.Inner.A = "a"
	t.Left = &struct{ Val string }{"left"}
	fmt.Println(t.Key, t.Inner, t.Left.Val)

	r := chained[int](new(struct {
		Next *chained[int]
		V    int
	}))
	r.Next = &r
	r.V = 6
	fmt.Println((*r.Next).V)

	b := embeds[int](new(struct {
		base[int]
		n int
	}))
	b.B, b.n = 9, 3
	fmt.Println(b.base.get(), *b)

	g := tagOnly[string](&struct{ N int }{7})
	g.N++
	fmt.Println(g.N)

	var f flag = &struct{ Val bool }{true}
	inner := (*struct{ Val int })(o)
	var tw twice[int] = &inner
	fmt.Println(f.Val, (*tw).Val)

	arr := cell[[2]int](&struct{ Val [2]int }{[2]int{1, 2}})
	arr.Val[1]++
	held := *arr
	held.Val[0] = 9
	fmt.Println(arr.Val, held.Val)
	fmt.Println(inFunction(3), inFunction("s"))
}
