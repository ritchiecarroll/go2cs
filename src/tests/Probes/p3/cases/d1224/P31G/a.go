package main

import "fmt"

// Exported fields of unexported structs: the same unnamed types here and in b.go.
type recA struct {
	Tags map[string][]struct {
		K string
		V int
	}
	Pick func(struct{ In int }) struct{ Out int }
	Deep struct{ Mid struct{ Leaf []int } }
	Ch   chan struct{ Msg string }
	Arr  [2]struct{ A, B int }
	Ptr  *struct{ P int }
	If   interface{ Sum() int }
}

type sum int

func (s sum) Sum() int { return int(s) }

func kind(v any) string {
	switch v.(type) {
	case [2]struct{ A, B int }:
		return "arr"
	case *struct{ P int }:
		return "ptr"
	case struct{ Mid struct{ Leaf []int } }:
		return "deep"
	case chan struct{ Msg string }:
		return "chan"
	case func(struct{ In int }) struct{ Out int }:
		return "func"
	case map[string][]struct {
		K string
		V int
	}:
		return "tags"
	}
	return fmt.Sprintf("other %T", v)
}

func main() {
	a := recA{If: sum(4), Ch: make(chan struct{ Msg string }, 2)}
	a.Tags = tags("k", 1)
	a.Pick = func(x struct{ In int }) struct{ Out int } { return struct{ Out int }{x.In * 2} }
	a.Deep.Mid.Leaf = []int{1, 2}
	a.Arr[1].B = 5
	a.Ptr = &struct{ P int }{7}

	// 1: a to b and back, field by field and as a literal
	b := recB{a.Tags, a.Pick, a.Deep, a.Ch, a.Arr, a.Ptr, a.If}
	b.Deep.Mid.Leaf[0] = 9
	b.Arr[0].A = 3
	b.Ptr.P++
	b.Tags["k"][0].V = 8
	b.Ch <- struct{ Msg string }{"sent"}
	fmt.Println("1", a.Tags, a.Deep, a.Arr, a.Ptr.P, b.Tags["k"], b.Deep, b.Arr, b.Ptr.P, (<-a.Ch).Msg, b.Pick(struct{ In int }{3}), b.If.Sum())

	// 2: one type: equal as interface values, found by assertions and switches
	a.Arr = b.Arr
	var c recA
	c.Arr, c.Ptr, c.Deep, c.Ch, c.Pick, c.Tags = b.Arr, b.Ptr, b.Deep, b.Ch, b.Pick, b.Tags
	_, isArr := any(b.Arr).([2]struct{ A, B int })
	p, isPtr := any(b.Ptr).(*struct{ P int })
	fmt.Println("2", any(a.Arr) == any(b.Arr), any(a.Ptr) == any(b.Ptr), a.Arr == b.Arr, a.Ptr == b.Ptr, a.Ch == b.Ch, isArr, isPtr, p == a.Ptr, c.Arr == a.Arr)
	fmt.Println("3", kind(a.Arr), kind(b.Arr), kind(a.Ptr), kind(b.Ptr), kind(a.Deep), kind(b.Deep), kind(a.Ch), kind(b.Ch), kind(a.Pick), kind(b.Pick), kind(a.Tags), kind(b.Tags))
	fmt.Println("4", fmt.Sprintf("%T|%T|%T|%T", a.Arr, b.Arr, a.Ptr, b.Ptr), fmt.Sprintf("%T", a.Tags) == fmt.Sprintf("%T", b.Tags), fmt.Sprintf("%T", b.Pick))

	// 5: maps keyed by the values, the functions of b.go, locals
	m := map[any]int{}
	m[a.Arr]++
	m[b.Arr]++
	m[a.Ptr]++
	m[b.Ptr]++
	m[c.Arr]++
	var loc [2]struct{ A, B int } = b.Arr
	loc[0].A++
	one := b.first()
	back := fill(&a, b)
	fmt.Println("5", len(m), m[loc], loc, b.Arr, one, back, a.Deep.Mid.Leaf, both(a, b))

	// 6: an exported struct has the types too
	pub := Pub{Arr: a.Arr, Ptr: b.Ptr}
	pub.Ptr.P = 40
	a.Arr = pub.Arr
	b.Ptr = pub.Ptr
	fmt.Println("6", pub.Arr == a.Arr, pub.Ptr == a.Ptr, a.Ptr.P, kind(pub.Arr), kind(pub.Ptr), any(pub.Arr) == any(b.Arr), any(pub.Ptr) == any(a.Ptr), fmt.Sprintf("%T", pub.Arr))
}
