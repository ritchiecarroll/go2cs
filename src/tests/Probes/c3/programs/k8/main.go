package main

import "fmt"

type key struct {
	s string
	n int
}
type name string

var global = map[string]int{}

func set(m map[string]int, b []byte) { m[string(b)] = 1 }
func two() (int, int)               { return 5, 6 }
func two2() (int, error)            { return 5, nil }

func main() {
	b := []byte("foo")
	show := func(what string, m any) {
		copy(b, "bar")
		fmt.Println(what, m)
		copy(b, "foo")
	}
	m := map[string]int{}
	m[string(b)] = 1
	show("assign", m)
	m = map[string]int{}
	m[string(b)]++
	show("inc", m)
	m = map[string]int{}
	m[string(b)] += 2
	show("add assign", m)
	m = map[string]int{}
	m[string(b)], m["z"] = 1, 2
	show("tuple", m)
	m = map[string]int{}
	m[string(b)], m["z"] = two()
	show("call tuple", m)
	m = map[string]int{}
	var err error
	m[string(b)], err = two2()
	show("call and err", m)
	_ = err
	m = map[string]int{}
	for m[string(b)] = range 3 {
	}
	show("range key", m)
	m = map[string]int{}
	for _, m[string(b)] = range []int{4} {
	}
	show("range value", m)
	m = map[string]int{}
	for i := range 3 {
		m[string(b[:i+1])] = i
	}
	show("slices", m)
	m = map[string]int{}
	set(m, b)
	show("param", m)
	global[string(b)] = 3
	show("global", global)
	ch := make(chan int, 3)
	ch <- 8
	ch <- 9
	ch <- 10
	m = map[string]int{}
	m[string(b)] = <-ch
	show("receive", m)
	m = map[string]int{}
	select {
	case m[string(b)] = <-ch:
	}
	show("select", m)
	m = map[string]int{}
	var ok bool
	m[string(b)], ok = <-ch
	show("comma ok receive", m)
	bm := map[string]bool{}
	m = map[string]int{"q": 1}
	_, bm[string(b)] = m["q"]
	show("comma ok into map", bm)
	var a any = 3
	m[string(b)], ok = a.(int)
	show("assertion into map", m)
	_ = ok
	km := map[key]int{}
	km[key{string(b), 1}] = 1
	show("struct key", km)
	am := map[[2]string]int{}
	am[[2]string{string(b), "x"}] = 1
	show("array key", am)
	im := map[any]int{}
	im[string(b)] = 1
	show("interface key", im)
	nm := map[name]int{}
	nm[name(b)] = 1
	show("named key", nm)
	mm := map[string]map[string]int{"foo": {}}
	mm[string(b)][string(b)] = 1
	show("inner map", mm)
	sm := map[string][]int{}
	sm[string(b)] = append(sm[string(b)], 1)
	show("append", sm)
	bs := map[string][]byte{}
	bs[string(b)] = b
	show("bytes", len(bs["foo"]))
	lit := map[string]int{string(b): 1}
	show("literal", lit)
	r := []rune("foo")
	rm := map[string]int{}
	rm[string(r)] = 1
	r[0] = 'x'
	fmt.Println("runes", rm)
	*(&m) = map[string]int{}
	(*(&m))[string(b)] = 4
	show("pointer to map", m)
	st := struct{ m map[string]int }{map[string]int{}}
	st.m[string(b)] = 4
	show("field", st.m)
	st.m[string(b)] -= 4
	show("field op", st.m)
	s := string(b)
	c := s + string(b)
	x := []string{string(b)}
	p := &x[0]
	*p = string(b)
	show("others", fmt.Sprint(s, c, x))
	copy(b, "bar")
	fmt.Println(s, c, x)
}
