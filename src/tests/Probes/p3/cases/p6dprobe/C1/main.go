package main

import "fmt"

type M3 map[struct{ A int }]map[struct{ B int }]struct{ C int }

type MI map[struct{ K int }]interface{ M() int }

type AR [2]map[struct{ K int }]struct{ V int }

type PC map[string]*struct{ X int }

type CH map[string]chan struct{ X int }

type SM map[struct{ K string }][]struct{ X int }

type NL map[string]struct {
	In struct{ Z int }
	M  map[struct{ Q int }]int
}

type SAME map[struct{ A int }]struct{ A int }

type TWO1 map[struct{ S string }]struct{ N int }

type TWO2 []map[struct{ S string }]struct{ N int }

type v struct{ n int }

func (x v) M() int { return x.n }

func local() int {
	type L map[struct{ A int }]struct{ B int }
	l := L{{A: 1}: {B: 2}}
	return l[struct{ A int }{1}].B
}

func main() {
	m3 := M3{{A: 1}: {{B: 2}: {C: 3}}}
	fmt.Println(m3[struct{ A int }{1}][struct{ B int }{2}].C, len(m3))
	mi := MI{{K: 4}: v{5}}
	fmt.Println(mi[struct{ K int }{4}].M())
	ar := AR{{{K: 6}: {V: 7}}, nil}
	fmt.Println(ar[0][struct{ K int }{6}].V, ar[1] == nil)
	pc := PC{"a": {X: 8}}
	pc["a"].X++
	fmt.Println(pc["a"].X)
	ch := CH{"c": make(chan struct{ X int }, 1)}
	ch["c"] <- struct{ X int }{10}
	fmt.Println((<-ch["c"]).X)
	sm := SM{{K: "k"}: {{X: 11}, {X: 12}}}
	fmt.Println(len(sm[struct{ K string }{"k"}]), sm[struct{ K string }{"k"}][1].X)
	nl := NL{"n": {In: struct{ Z int }{13}, M: map[struct{ Q int }]int{{Q: 14}: 15}}}
	fmt.Println(nl["n"].In.Z, nl["n"].M[struct{ Q int }{14}])
	same := SAME{{A: 16}: {A: 17}}
	for k, val := range same {
		fmt.Println(k.A, val.A, k == struct{ A int }{16})
	}
	t1 := TWO1{{S: "x"}: {N: 18}}
	t2 := TWO2{t1, {{S: "y"}: {N: 19}}}
	fmt.Println(t2[0][struct{ S string }{"x"}].N, t2[1][struct{ S string }{"y"}].N)
	fmt.Println(local())
	fmt.Printf("%v %T\n", m3, pc)
}
