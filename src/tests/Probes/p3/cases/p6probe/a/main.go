package main

import (
	"fmt"
	"sort"
)

type v struct{ n int }

func (x v) String() string { return fmt.Sprint("v", x.n) }
func (x v) M() int         { return x.n }
func (x v) Get() []int     { return []int{x.n, x.n + 1} }

type pv struct{ n int }

func (p *pv) String() string { return fmt.Sprint("pv", p.n) }

func early() int {
	n := N{"a": {7: {B: 2}}}
	return n["a"][7].B
}

type N map[string]map[int]struct{ B int }

type D map[string]struct {
	In struct{ X int }
	Y  int
}

type AR map[string][2]struct{ X int }

type SL map[int][]struct{ X int }

type M1 map[string]struct{ X int }

type M2 map[int]struct{ X int }

type E map[string]interface {
	fmt.Stringer
	M() int
}

type S2 []map[string][]struct{ V int }

type A2 [2]map[string]*struct{ Z int }

type holder struct {
	m M1
	n N
}

func conv[T fmt.Stringer](t T) string {
	return interface{ String() string }(t).String()
}

var pkgv = interface{ M() int }(v{11})

func show(s interface{ String() string }) string { return "show " + s.String() }

func main() {
	fmt.Println(early())

	d := D{"a": {In: struct{ X int }{3}, Y: 4}}
	fmt.Println(d["a"].In.X, d["a"].Y)

	ar := AR{"a": {{X: 1}, {X: 2}}}
	sl := SL{1: {{X: 5}, {X: 6}}}
	fmt.Println(ar["a"][1].X, sl[1][0].X, len(sl[1]))

	m1 := M1{"a": {X: 7}}
	m2 := M2{}
	m2[1] = m1["a"]
	m1["b"] = struct{ X int }{8}
	var loose struct{ X int } = m1["b"]
	x, ok := m1["zz"]
	fmt.Println(m2[1].X, loose.X, x.X, ok, len(m1))
	delete(m1, "a")
	keys := []string{}
	for k, val := range m1 {
		keys = append(keys, fmt.Sprint(k, val.X))
	}
	sort.Strings(keys)
	fmt.Println(keys, m1["b"] == m2[1], m1["b"] == struct{ X int }{8})
	fmt.Printf("%v %+v %T\n", m1, m2, m1["b"])

	e := E{"a": v{2}}
	fmt.Println(e["a"].M(), e["a"].String())
	fmt.Println(interface {
		fmt.Stringer
		M() int
	}(v{7}).M())

	s2 := S2{{"k": {{V: 9}}}}
	a2 := A2{{"a": {Z: 10}}, nil}
	fmt.Println(s2[0]["k"][0].V, a2[0]["a"].Z, a2[1] == nil)

	h := holder{m: M1{"h": {X: 12}}, n: N{"h": {2: {B: 13}}}}
	fmt.Println(h.m["h"].X, h.n["h"][2].B)

	var nilm M1
	fmt.Println(nilm == nil, len(nilm), nilm["q"].X)

	fmt.Println(conv(v{14}), pkgv.M())
	fmt.Println(interface{ Get() []int }(v{5}).Get()[1])
	fmt.Println(interface{ String() string }(&pv{3}).String())
	var st fmt.Stringer = v{4}
	fmt.Println(interface{ String() string }(st).String(), show(interface{ String() string }(v{6})))
	f := interface{ String() string }(v{15}).String
	fmt.Println(f())
	g := func() int { return interface{ Get() []int }(v{16}).Get()[0] }
	defer func() { fmt.Println("deferred", interface{ String() string }(v{17}).String(), g()) }()
	switch t := interface{ String() string }(v{18}).(type) {
	case v:
		fmt.Println("switch v", t.n)
	default:
		fmt.Println("switch other")
	}
	fmt.Println(interface{ String() string }(v{1}) == interface{ String() string }(v{1}))
}
