// Types named like their package, or like a package of the standard library, that declare methods over promoted ones.
package main

import (
	"fmt"

	"ps4/box"
	"ps4/parts"
	"ps4/plain"
	"ps4/ptr"
	"ps4/store"
)

type math struct {
	parts.Store
	n int
}

func (m math) Get(k string) string { return "math " + m.Store.Get(k) }
func (m *math) Put(k, v string)    { m.n++; m.Store.Put(k, v+"?") }

type unicode struct {
	parts.Base
	n int
}

func (u unicode) Get(k string) string { return "unicode " + u.Base.Get(k) }
func (u *unicode) Put(k, v string)    { u.n++; u.Base.Put(k, v+"?") }

type time struct {
	*parts.Base
	n int
}

func (t time) Get(k string) string { return "time " + t.Base.Get(k) }

type strings struct{ math }

func (s strings) Name() string { return "strings over " + s.math.Name() }

type Adapter = parts.Store

type baseList struct {
	Adapter
	n int
}

type mutableList struct{ *baseList }

func (m mutableList) Name() string { return "mutable " + m.baseList.Name() }

type deepList struct{ *mutableList }

type valueList struct {
	mutableList
	tag string
}

func (v *valueList) Put(k, val string) { v.tag += k; v.mutableList.Put(k, val+"#") }

func show(name string, lines []string) {
	for i, l := range lines {
		fmt.Printf("%s %d: %s\n", name, i+1, l)
	}
}

func own() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	m := math{Store: parts.NewMem("m")}
	m.Put("a", "x")
	var ms parts.Store = &m
	var mg parts.Getter = m
	ms.Put("b", "y")
	add(m.Get("a"), "|", ms.Get("b"), "|", mg.Get("a"), "|", ms.Name(), "|", parts.Describe(&m), "|", parts.Ask(m), "|", m.n, fmt.Sprintf(" %T", m))
	u := unicode{Base: parts.Base{Tag: "t"}}
	u.Put("a", "x")
	var us parts.Store = &u
	us.Put("b", "y")
	add(u.Get("a"), "|", us.Get("b"), "|", us.Name(), "|", parts.Describe(&u), "|", parts.Ask(u), "|", u.n, u.Count, fmt.Sprintf(" %T", u))
	t := time{Base: &parts.Base{Tag: "t"}}
	t.Put("a", "x")
	var ts parts.Store = t
	ts.Put("b", "y")
	add(t.Get("a"), "|", ts.Get("b"), "|", ts.Name(), "|", parts.Describe(t), "|", parts.Ask(&t), "|", t.n, t.Count, fmt.Sprintf(" %T", t))
	s := strings{m}
	var ss parts.Store = &s
	ss.Put("c", "z")
	add(s.Get("c"), "|", ss.Get("c"), "|", ss.Name(), "|", parts.Ask(s), "|", s.n, m.n)
	return out
}

func lists() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	ml := mutableList{&baseList{parts.NewMem("list"), 1}}
	ml.Put("a", "x")
	var st parts.Store = ml
	var ad Adapter = &ml
	add(ml.Get("a"), "|", st.Get("a"), "|", st.Name(), "|", ad.Name(), "|", ml.Adapter.Name(), "|", parts.Describe(ml), "|", parts.Ask(ml), "|", ml.n)
	dl := deepList{&ml}
	dl.Put("b", "y")
	var ds parts.Store = dl
	add(dl.Get("b"), "|", ds.Get("a"), "|", ds.Name(), "|", parts.Describe(&dl), "|", parts.Ask(dl), "|", dl.n, "|", dl.Adapter.Get("b"))
	vl := valueList{ml, ""}
	vl.Put("c", "z")
	var vs parts.Store = &vl
	var vg parts.Getter = vl
	add(vl.Get("c"), "|", vs.Get("c"), "|", vs.Name(), "|", vg.Get("a"), "|", parts.Describe(&vl), "|", vl.tag)
	_, a := any(ml).(parts.Store)
	_, b := any(dl).(Adapter)
	_, c := any(vl).(parts.Store)
	_, d := any(&vl).(parts.Store)
	_, e := any(baseList{}).(parts.Store)
	add(a, b, c, d, e)
	return out
}

func main() {
	show("store", store.Run())
	show("box", box.Run())
	show("ptr", ptr.Run())
	show("plain", plain.Run())
	show("main", own())
	show("lists", lists())
	fmt.Println("second package:", parts.Describe(store.New("n")), "|", parts.Ask(store.NewGetter("g")), "|", parts.Describe(store.NewThird("th")), "|", parts.Describe(box.New("bx")), "|", parts.Ask(box.NewGetter("bg")), "|", parts.Describe(ptr.New("px")))
}
