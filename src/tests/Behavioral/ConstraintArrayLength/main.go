// A constraint that names one array length gives a type parameter's zero value that length, wherever generic code or a
// generic struct holds one: a variable, a field, new, make, a map miss, a named result, a closed channel.
package main

import "fmt"

type key interface{ ~[4]byte }

type mixed interface{ []int | [3]int }

type cell struct {
	n    int
	tags [2]string
}

type named [4]byte

type A[T mixed] struct{ val T }

type set[K key] struct {
	last K
	m    map[K]int
	ch   chan K
}

type outer[K key] struct {
	name string
	in   set[K]
	two  [2]K
}

type embeds[K key] struct {
	set[K]
	extra int
}

type grid[T ~[2][3]int] struct{ g T }

type cells[T ~[2]cell] struct{ c T }

func (s *set[K]) reset() { var z K; s.last = z }

func (s *set[K]) add(k K) *set[K] {
	if s.m == nil {
		s.m = make(map[K]int)
	}
	s.m[k]++
	s.last = k
	return s
}

func (s *set[K]) find(n int) (k K, ok bool) {
	for k, v := range s.m {
		if v == n {
			return k, true
		}
	}
	return
}

func (s *set[K]) closed() (K, bool) {
	s.ch = make(chan K, 1)
	close(s.ch)
	k, ok := <-s.ch
	return k, ok
}

func (s set[K]) fresh() (*K, []K, [2]K, K) {
	var zero K
	p := new(K)
	(*p)[1] = 7
	list := make([]K, 2)
	list[1][2] = 8
	var two [2]K
	two[1][3] = 9
	byName := map[string]K{}
	return p, list, two, func() K { zero[0] = 5; return byName["none"] }()
}

func (s set[K]) nested() (set[K], *outer[K], []set[K]) {
	var a set[K]
	a.last[0]++
	b := new(outer[K])
	b.in.last[1]++
	b.two[1][1]++
	c := make([]set[K], 2)
	c[1].last[2]++
	return a, b, c
}

func lens[T mixed]() (int, int, T) {
	var a A[T]
	b := A[T]{}
	return len(a.val), len(b.val), a.val
}

func (a A[T]) size() int { return len(a.val) }

func literals[K key]() (K, *K, int) {
	a := K{}
	b := &K{}
	a[1], (*b)[2] = 1, 2
	return a, b, len(K{})
}

func (s *set[K]) empty() (K, []K) { return K{}, []K{{}, s.last} }

type row interface{ ~[3]int }

type table[R row, T ~[2]R] struct{ rows T }

type tables[R row] struct{ rows [2][2]R }

type rowOrSlice[E interface{ []int | [3]int }, T ~[2]E] struct{ v T }

func (t table[R, T]) fresh() (T, *T) { return T{}, new(T) }

func Exported[K key]() (k K, n int) { n = len(k); return }

func main() {
	var a A[[3]int]
	a.val[2] = 5
	b := a
	b.val[0] = 1
	fmt.Println(a, b, a.size(), len(a.val))
	var s A[[]int]
	fmt.Println(s.val == nil, s.size(), A[[]int]{[]int{1}})
	fmt.Println(lens[[3]int]())
	fmt.Println(lens[[]int]())

	k := &set[[4]byte]{}
	fmt.Println(k.last, k.m == nil)
	k.add([4]byte{1, 2, 3, 4}).reset()
	fmt.Println(k.last, k.m)
	fmt.Println(k.find(1))
	fmt.Println(k.find(2))
	fmt.Println(k.closed())
	p, list, two, miss := k.fresh()
	fmt.Println(*p, list, two, miss)
	x, y, z := k.nested()
	fmt.Println(x.last, y.in.last, y.two, z[0].last, z[1].last)

	var n set[named]
	n.last[3] = 1
	fmt.Println(n.last)
	fmt.Println(n.find(1))

	var o outer[[4]byte]
	o.two[0][0] = 1
	o.in.last[1] = 2
	fmt.Println(o.two, o.in.last)
	os := make([]outer[[4]byte], 2)
	os[1].in.last[3] = 3
	fmt.Println(os[0].in.last, os[1].in.last, os[1].two)
	m := map[string]set[[4]byte]{}
	fmt.Println(m["none"].last, new(set[[4]byte]).last)

	var e embeds[[4]byte]
	e.last[2] = 6
	e.add([4]byte{9})
	fmt.Println(e.last, e.extra, embeds[[4]byte]{extra: 1}.last)

	var g grid[[2][3]int]
	g.g[1][2] = 4
	fmt.Println(g)
	var c cells[[2]cell]
	c.c[1].tags[1] = "t"
	fmt.Println(c, len(c.c[0].tags))
	fmt.Println(Exported[[4]byte]())
	var t table[[3]int, [2][3]int]
	t.rows[1][2] = 3
	u, v := t.fresh()
	v[1][1] = 4
	fmt.Println(t, u, *v, tables[[3]int]{})
	var w rowOrSlice[[3]int, [2][3]int]
	w.v[0][1] = 5
	fmt.Println(w, rowOrSlice[[]int, [2][]int]{}.v[0] == nil)
	la, lb, ln := literals[[4]byte]()
	fmt.Println(la, *lb, ln)
	fmt.Println(k.empty())
	na, nb, nn := literals[named]()
	fmt.Println(na, *nb, nn)

	fmt.Println(set[[4]byte]{}.last == [4]byte{}, a == A2(a))
}

func A2(a A[[3]int]) A[[3]int] { return a }
