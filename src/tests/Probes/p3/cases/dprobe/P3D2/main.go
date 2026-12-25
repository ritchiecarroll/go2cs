// Review probe: a later right-hand side reads the first target through a pointer or a slice.
package main

import "fmt"

type node struct {
	val  int
	arr  [3]byte
	next *node
}

func (n *node) self() *node { return n }
func (n *node) get() int    { return n.val }

type holder struct{ p *int }

func viaTypeParam[S ~[]byte, P ~*[3]byte, Q ~*int](mk func([]byte) S, at func(*[3]byte) P, of func(*int) Q) {
	arr := [3]byte{'a', 'b', 'c'}
	view, whole := mk(arr[:]), at(&arr)
	arr, c := [3]byte{'d', 'e', 'f'}, view[1]
	arr, d := [3]byte{'g', 'h', 'i'}, whole[2]
	arr, s := [3]byte{'j', 'k', 'l'}, string(view)
	x := 1
	q := of(&x)
	x, e := 2, *q
	fmt.Println("11 type param", string(arr[:]), string(c), string(d), s, x, e)
}

func elems[E any](items []E, fresh E) (E, E) {
	first := items[0]
	p := &first
	first, old := fresh, *p
	return first, old
}

func main() {
	// 1: the plain assignment and three targets
	x := 1
	p := &x
	var a int
	x, a = 2, *p
	fmt.Println("01", x, a)
	y := 10
	x, y, b := 3, 4, *p+y
	fmt.Println("02", x, y, b)
	q := &y
	x, c, y := 5, *q, 6
	fmt.Println("03", x, c, y)

	// 2: a pointer to a field or an element of the target
	n := node{val: 1, arr: [3]byte{'a', 'b', 'c'}}
	pv := &n.val
	n, d := node{val: 5}, *pv
	fmt.Println("04", n.val, d)
	n = node{val: 1, arr: [3]byte{'a', 'b', 'c'}}
	view := n.arr[:]
	n, e := node{val: 6}, view[1]
	fmt.Println("05", n.val, string(e))
	arr := [3]byte{'x', 'y', 'z'}
	pe := &arr[1]
	arr, f := [3]byte{'p', 'q', 'r'}, *pe
	fmt.Println("06", string(arr[:]), string(f))

	// 3: a pointer the program reached without writing &
	m := node{val: 7}
	ms := m.self()
	m, g := node{val: 8}, ms.val
	fmt.Println("07", m.val, g)
	m2 := node{val: 9}
	m2, g2 := node{val: 10}, m2.self().val
	fmt.Println("08", m2.val, g2)
	k := 3
	h := holder{&k}
	hs := []holder{h}
	hm := map[string]*int{"k": &k}
	k, h1 := 4, *h.p
	k, h2 := 5, *hs[0].p
	k, h3 := 6, *hm["k"]
	fmt.Println("09", k, h1, h2, h3)

	// 4: the target is a field or an element
	st := node{val: 1}
	ps := &st.val
	st.val, a = 2, *ps
	fmt.Println("10", st.val, a)
	ar := [2]int{1, 2}
	p0 := &ar[0]
	sl := ar[:]
	ar[0], a = 5, *p0
	ar[1], b = 6, sl[1]
	fmt.Println("10b", ar, a, b)

	viaTypeParam(func(b []byte) []byte { return b }, func(a *[3]byte) *[3]byte { return a }, func(i *int) *int { return i })
	fmt.Println(elems([]string{"old"}, "new"))
	fmt.Println(elems([]node{{val: 1}}, node{val: 2}))

	// 5: a slice of a slice, a conversion, an append, a method and a literal that reads
	buf := [4]byte{'a', 'b', 'c', 'd'}
	whole := buf[:]
	buf, i1 := [4]byte{'w', 'x', 'y', 'z'}, whole[1:3][0]
	buf, i2 := [4]byte{'e', 'f', 'g', 'h'}, string(whole[:2])
	buf, i3 := [4]byte{'i', 'j', 'k', 'l'}, append([]byte(nil), whole...)
	buf, i4 := [4]byte{'m', 'n', 'o', 'p'}, *(*[2]byte)(whole)
	buf, i5 := [4]byte{'q', 'r', 's', 't'}, [1]node{{val: int(whole[3])}}
	buf, i6 := [4]byte{'u', 'v', 'w', 'x'}, len(whole)+int(whole[0])
	fmt.Println("12", string(buf[:]), string(i1), i2, string(i3), string(i4[:]), i5[0].val, i6)
	r := node{val: 20}
	pr := &r
	r, j1 := node{val: 21}, pr.get()
	r, j2 := node{val: 22}, func() int { return pr.val }()
	r, j3 := node{val: 23}, pr.next == nil
	r, j4 := node{val: 24}, fmt.Sprint(*pr)
	fmt.Println("13", r.val, j1, j2, j3, j4)

	// 6: in a loop, where the pointer is set after the statement in the text
	var late *int
	z := 0
	for round := range 3 {
		was := 0
		if late != nil {
			z, was = round+20, *late
		} else {
			z = round + 10
		}
		late = &z
		fmt.Print(z, was, " ")
	}
	var later *int
	w := 1
	for round := range 3 {
		var seen int
		if later != nil {
			w, seen = round+30, *later
		}
		fmt.Print(w, seen, " ")
		later = &w
	}
	fmt.Println()
}
