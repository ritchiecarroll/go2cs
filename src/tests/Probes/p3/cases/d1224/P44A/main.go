// A dereferenced *bool on the right of && or ||, in the places a condition stands, for nil and both values.
package main

import "fmt"

type B = bool

type opts struct {
	on  *bool
	all []*bool
}

func try(f func() any) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "panic"
		}
	}()
	return fmt.Sprint(f())
}

func has(p *bool) bool { return p != nil }

func take(v bool) bool { return v }

// 1: return, with each kind of left operand
func ret1(p *bool) bool          { return p != nil && *p }
func ret2(ok bool, p *bool) bool { return ok && *p }
func ret3(p *bool) bool          { return has(p) && *p }
func ret4(s []int, p *bool) bool { return len(s) > 0 && *p }
func ret5(p *bool) bool          { return p == nil || *p }
func ret6(ok bool, p *bool) bool { return ok || *p }
func ret7(p *B) B                { return p != nil && *p }
func ret8(p, q *bool) bool       { return p != nil && q != nil && *p && *q }
func ret9(p, q *bool) bool       { return (p == nil || *p) && (q == nil || *q) }

// 2: assignment, a declaration, an argument, a literal's field, a send, an index, a result of two
func stores(ok bool, p *bool) string {
	a := ok && *p
	var b bool = ok && *p
	var c bool
	c = ok && *p
	d := take(ok && *p)
	e := struct{ v bool }{ok && *p}
	ch := make(chan bool, 1)
	ch <- ok && *p
	m := map[bool]int{true: 1, false: 2}
	f, g := ok && *p, !ok || *p
	a = a && *p
	return fmt.Sprint(a, b, c, d, e.v, <-ch, m[ok && *p], f, g, []bool{ok && *p}, [1]bool{ok && *p})
}

// 3: statements: if, else if, for, switch, a closure, defer, go
func flows(ok bool, p *bool) (out string) {
	defer func(v bool) { out += fmt.Sprint(" defer:", v) }(ok && *p)
	if ok && *p {
		out += "if "
	} else if !ok || *p {
		out += "elseif "
	}
	for i := 0; ok && *p && i < 1; i++ {
		out += "for "
	}
	switch {
	case ok && *p:
		out += "case "
	default:
		out += "default "
	}
	switch ok && *p {
	case true:
		out += "tag "
	}
	lit := func() bool { return ok && *p }
	done := make(chan bool)
	go func(v bool) { done <- v }(ok && *p)
	out += fmt.Sprint(lit(), <-done)
	return
}

// 4: the pointer is a local, a field, an element, a pointer's target, a captured variable, a call's result
func sources(ok bool, o *opts, pp **bool) string {
	var loc *bool
	if ok {
		loc = o.on
	}
	a := loc != nil && *loc
	b := ok && *o.on
	c := ok && len(o.all) > 0 && *o.all[0]
	d := ok && *pp != nil && **pp
	cap1 := o.on
	e := func() bool { return cap1 != nil && *cap1 }()
	get := func() *bool { return o.on }
	f := ok && *get()
	cap1 = nil
	g := func() bool { return cap1 != nil && *cap1 }()
	return fmt.Sprint(a, b, c, d, e, f, g)
}

// 5: the pointer is written between two reads, and through
func writes(p *bool) string {
	first := p != nil && *p
	t := true
	q := p
	p = &t
	second := p != nil && *p
	p = nil
	third := p != nil && *p
	if q != nil && !*q {
		*q = q != nil && !*q
	}
	return fmt.Sprint(first, second, third, q != nil && *q)
}

// 6: controls: other types on the right, a bool that is not behind a pointer, a comparison
func controls(ok bool, n *int, s *string, v bool, p *bool) string {
	return fmt.Sprint(ok && *n > 0, ok && *s != "", ok && v, v || ok, ok && *p == true, ok && !*p, ok && (*p), ok && (*p || v))
}

func main() {
	yes, no := true, false
	all := []*bool{nil, &yes, &no}
	for i, p := range all {
		fmt.Println(1, i, ret1(p), ret2(p != nil, p), ret3(p), ret4(nil, p), try(func() any { return ret4([]int{1}, p) }), ret5(p), ret6(p == nil, p), try(func() any { return ret6(false, p) }), ret7(p), ret8(p, all[(i+1)%3]), ret9(p, all[(i+2)%3]))
	}
	for _, p := range all {
		fmt.Println(2, stores(false, p), try(func() any { return stores(true, p) }))
	}
	for _, p := range all {
		fmt.Println(3, flows(false, p), "/", try(func() any { return flows(true, p) }))
	}
	var nilp *bool
	py := &yes
	fmt.Println(4, sources(false, &opts{}, &nilp), sources(true, &opts{&yes, all[1:]}, &py), sources(false, &opts{on: &no}, &nilp), try(func() any { return sources(true, &opts{}, &nilp) }))
	no2 := false
	fmt.Println(5, writes(nil), writes(&yes), writes(&no2), no2)
	n, s := 1, "s"
	fmt.Println(6, controls(false, nil, nil, true, nil), controls(true, &n, &s, false, &yes), controls(true, &n, &s, true, &no), try(func() any { return controls(true, &n, &s, true, nil) }))
}
