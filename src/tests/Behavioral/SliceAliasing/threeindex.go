package main

import "fmt"

// The full slice expression s[low:high:max] of a DEFINED slice type shares s's elements and keeps the type.
type counts []int

type anys []any

type words []string

type octets []byte

func (o octets) String() string { return fmt.Sprintf("octets%d", []byte(o)) }

type pairs [][2]int

type holdsCounts struct{ c counts }

type overCounts counts

func full[S ~[]E, E any](s S) S { return s[1:2:3] }

func threeIndex() {
	a := counts{1, 2, 3, 4}
	b := a[1:2:3]
	a[1] = 9
	fmt.Printf("%v %d %d %T\n", b, len(b), cap(b), b)
	b[0] = 7
	b = append(b, 8)
	fmt.Println(a)
	b = append(b, 5)
	b[0] = 6
	fmt.Println(a, b, cap(b) > 2)

	x := anys{1, "b", 3}
	y := x[:2:2]
	x[1] = "z"
	fmt.Println(y, len(y), cap(y))

	w := words{"a", "b", "c"}
	low, high := uint8(1), int64(2)
	v := w[low:high:high]
	w[1] = "q"
	fmt.Println(v)

	o := octets{1, 2, 3, 4}
	p := o[0:2:2]
	o[0] = 77
	fmt.Println(p, o[1:3:4], len(o[4:4:4]))

	q := pairs{{1, 2}, {3, 4}}
	r := q[0:1:1]
	q[0][1] = 5
	fmt.Println(r)

	h := holdsCounts{counts{1, 2, 3}}
	k := h.c[0:1:1]
	h.c[0] = 6
	fmt.Println(k)

	pa := &a
	d := (*pa)[1:2:3]
	(*pa)[1] = 13
	fmt.Println(d, full(a))

	u := overCounts{1, 2, 3}
	t := u[1:2:2]
	u[1] = 14
	fmt.Printf("%v %T\n", t, t)

	var n counts
	fmt.Println(n[0:0:0] == nil, len(n[:0:0]), a[1:1:1] == nil)

	defer func() { fmt.Println(recover()) }()
	i := 5
	fmt.Println(a[1:2:i])
}
