package main

import (
	"encoding/json"
	"fmt"
	"sort"

	"P3QA/dom"
)

type local []int
type mine dom.Ints
type alias = dom.Ints

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func grow(p *[]int, n int) { *p = append(*p, n) }

func view(p *dom.Ints) *[]int { return (*[]int)(p) }

func viewOf[T any](p *dom.List[T]) *[]T { return (*[]T)(p) }

func main() {
	a := dom.Ints{1, 2}
	pa := (*[]int)(&a)
	*pa = append(*pa, 3)
	(*pa)[0] = 10
	a[1] = 20
	line(1, a, *pa, len(a), cap(a) == cap(*pa))

	h := dom.Holder{A: dom.Ints{1}, P: dom.NewInts(5, 6)}
	grow((*[]int)(&h.A), 2)
	grow((*[]int)(h.P), 7)
	h.A.Add(3)
	h.P.Add(8)
	line(2, h.A, *h.P, h.A.Sum(), h.P.Sum())

	arr := [2]dom.Ints{{1}, {2}}
	sl := []dom.Ints{{3}, {4}}
	grow((*[]int)(&arr[1]), 22)
	grow((*[]int)(&sl[0]), 33)
	for i := range sl {
		grow((*[]int)(&sl[i]), 100+i)
	}
	line(3, arr, sl)

	grow((*[]int)(&dom.Global), 4)
	dom.Global.Add(5)
	g := (*[]int)(&dom.Global)
	*g = (*g)[1:]
	line(4, dom.Global, *g)

	ns := dom.Names{"a"}
	pn := (*[]string)(&ns)
	*pn = append(*pn, "b")
	h.Ns[1] = ns
	pm := (*[]string)(&h.Ns[1])
	(*pm)[0] = "z"
	line(5, ns, *pn, h.Ns, *pm)

	gr := dom.Grid{{1}, {2, 3}}
	pg := (*[][]int)(&gr)
	*pg = append(*pg, []int{4})
	(*pg)[0][0] = 9
	line(6, gr, len(*pg))

	li := dom.List[string]{"x"}
	pl := viewOf(&li)
	*pl = append(*pl, "y")
	li[0] = "w"
	lf := dom.List[float64]{1.5}
	*(*[]float64)(&lf) = nil
	line(7, li, *pl, lf == nil, len(lf))

	o := dom.Over{1}
	po := (*[]int)(&o)
	*po = append(*po, 2)
	pi := (*dom.Ints)(&o)
	pi.Add(3)
	line(8, o, *po, *pi)

	lo := local{1}
	grow((*[]int)(&lo), 2)
	mi := mine{1}
	grow((*[]int)(&mi), 2)
	al := alias{1}
	grow((*[]int)(&al), 2)
	(*dom.Ints)(&mi).Add(3)
	line(9, lo, mi, al)

	var none *dom.Ints
	pv := view(none)
	line(10, pv == nil, view(&a) == pa, view(&a) == (*[]int)(&a), *view(&a))

	pp := &h.P
	grow((*[]int)(*pp), 9)
	q := view(*pp)
	*q = (*q)[:1]
	line(11, *h.P, len(*q))

	ss := sort.StringSlice{"b", "a"}
	ps := (*[]string)(&ss)
	*ps = append(*ps, "0")
	ss.Sort()
	is := sort.IntSlice{3, 1}
	*(*[]int)(&is) = append(*(*[]int)(&is), 2)
	sort.Sort(is)
	raw := json.RawMessage(`{"a":1}`)
	pr := (*[]byte)(&raw)
	*pr = append((*pr)[:5], '2', '}')
	line(12, ss, *ps, is, string(raw))

	by := dom.Bytes("ab")
	pb := (*[]byte)(&by)
	*pb = append(*pb, 'c')
	m := map[string]*dom.Ints{"k": dom.NewInts(1)}
	grow((*[]int)(m["k"]), 2)
	f := func(p *dom.Ints) *[]int { return (*[]int)(p) }
	grow(f(m["k"]), 3)
	ch := make(chan *dom.Ints, 1)
	ch <- m["k"]
	grow((*[]int)(<-ch), 4)
	line(13, string(by), *m["k"])

	defer func() {
		line(14, recover() != nil)
	}()
	var np *dom.Ints
	line(14, len(*(*[]int)(np)))
}
