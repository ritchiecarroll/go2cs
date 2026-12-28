package main

import (
	"fmt"

	"GenericNamedPointers/lib"
)

type point struct{ x, y int }

type pointRef lib.Ref[point]
type own[T any] lib.Ref[T]
type Alias = lib.Ref[string]

type tree[T any] struct {
	left, right lib.Ref[tree[T]]
	val         T
}

func (t *tree[T]) walk(f func(T)) {
	if t.left != nil {
		(*tree[T])(t.left).walk(f)
	}
	f(t.val)
	if t.right != nil {
		(*tree[T])(t.right).walk(f)
	}
}

// Self-referential in the pointer itself.
type self[T any] *self[T]

type fun[T any] *func(T) T

func pass(p lib.Ref[int]) *int { return p }

func variadic[T any](ps ...lib.Ref[T]) int { return len(ps) }

func fill[T any](h *lib.Holder[T], v T) {
	h.Ref = &v
	h.All = append(h.All, h.Ref, nil, &v)
}

func foreign() {
	r := lib.New(3)
	*r++
	fmt.Println(*r, *pass(r))
	fmt.Printf("%T %T\n", r, any(lib.Ref[[]int](nil)))

	s := lib.Swap(lib.PairRef[int, string](&lib.Pair[int, string]{First: 1, Second: "b"}))
	s.First += "!"
	fmt.Println(s.First, s.Second, *s)
	fmt.Printf("%T\n", s)

	p := pointRef(&point{1, 2})
	p.x = 10
	q := lib.Ref[point](p)
	q.y = 20
	fmt.Println(*p, *q)
	o := own[point](p)
	o.x++
	fmt.Println(*p, (*point)(o) == (*point)(p))
	fmt.Printf("%T %T %T\n", p, q, o)

	str := "a"
	var a Alias = &str
	*a += "b"
	fmt.Println(str)

	t := &tree[int]{val: 2}
	t.left = &tree[int]{val: 1}
	t.right = lib.Ref[tree[int]](&tree[int]{val: 3})
	t.walk(func(v int) { fmt.Print(v, " ") })
	fmt.Println()

	var h lib.Holder[string]
	fmt.Println(h.Ref == nil, len(h.All))
	fill(&h, "z")
	fmt.Println(*h.Ref, len(h.All), h.All[0] == h.All[2], h.All[1] == nil)

	fmt.Println(lib.Core(r), lib.Core(q).y)
	lib.Store(r, 8)
	fmt.Println(*r)

	f := 1.5
	sum := lib.Sum[float64](&f)
	*sum *= 2
	fmt.Println(f)

	var one, two self[int]
	one = &two
	two = &one
	fmt.Println(*one == two, **one == one, one == two)

	double := func(i int) int { return 2 * i }
	fn := fun[int](&double)
	fmt.Println((*fn)(21))

	fmt.Println(variadic(r, nil, lib.New(1)))

	seen := map[any]int{}
	seen[r]++
	seen[lib.Ref[int](r)]++
	seen[(*int)(r)]++
	fmt.Println(len(seen))

	ch := make(chan lib.Ref[int], 1)
	ch <- r
	fmt.Println(*<-ch)
	arr := [2]lib.Ref[int]{1: r}
	fmt.Println(arr[0] == nil, *arr[1], arr == [2]lib.Ref[int]{1: r})
	pp := &r
	**pp = 100
	fmt.Println(*r, *pp == r)
	new1 := new(lib.Ref[int])
	fmt.Println(*new1 == nil)
	if v, ok := any(r).(lib.Ref[int]); ok {
		fmt.Println("ref", *v)
	}
	_, ok := any(r).(*int)
	fmt.Println(ok)
}
