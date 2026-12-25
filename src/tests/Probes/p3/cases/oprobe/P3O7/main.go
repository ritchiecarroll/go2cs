// Review probe: struct types of another file and of another package, keyed by a field named nil beside a local nil.
package main

import (
	"fmt"

	"go2cs/P3O7/lib"
)

func otherFile() string {
	nil := 3
	a := rec{nil: nil, true: true}
	b := recs{{nil: nil}, {nil: 4}}
	c := table{"k": {nil: nil}}
	d := byRec{{nil: nil}: nil}
	e := ptrs{{nil: nil}, &rec{nil: 5}}
	f := pair{1: {nil: nil}}
	g := same{nil: nil}
	h := again{nil: nil + 1}
	i := &rec{nil: nil}
	j := deep{rec: rec{nil: nil}, in: rec{nil: 6}, all: recs{{nil: nil}}}
	k := []recs{{{nil: nil}}}
	l := map[string][]*rec{"k": {{nil: nil}}}
	return fmt.Sprint(a.nil, a.true, b[0].nil, b[1].nil, c["k"].nil, d[rec{nil: 3}], e[0].nil, e[1].nil, f[1].nil, g.nil, h.nil, i.nil, j.nil, j.in.nil, j.all[0].nil, k[0][0].nil, l["k"][0].nil)
}

func uses() string {
	nil := 2
	m := idx{nil: "x", 1: "y"}
	n := lib.Idx{nil: "z"}
	o := map[int]rec{nil: {nil: nil}}
	q := far{V: nil}
	r := lib.Rec{V: nil + 1}
	return fmt.Sprint(m[2], m[1], n[2], o[2].nil, q.Nil(), r.Nil())
}

func consts() string {
	const nil = 2
	s := five{nil: 7}
	t := lib.Five{nil: 8}
	u := [3]rec{nil: {nil: nil}}
	p := []string{nil: "s"}
	return fmt.Sprint(s, t, u[2].nil, len(p), p[2])
}

func local() string {
	nil := 1
	type rec map[int]string
	type idx struct{ nil int }
	v := rec{nil: "local"}
	w := idx{nil: nil}
	return fmt.Sprint(v[1], w.nil)
}

func real(p *int) string {
	x := rec{nil: 9}
	y := lib.Ptrs{nil: "none"}
	return fmt.Sprint(x.nil, y[p], p == nil)
}

func main() {
	fmt.Println("01", otherFile())
	fmt.Println("02", uses())
	fmt.Println("03", consts())
	fmt.Println("04", local())
	fmt.Println("05", real(nil))
}
