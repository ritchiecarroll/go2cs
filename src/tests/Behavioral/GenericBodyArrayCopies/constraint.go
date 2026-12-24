package main

import "fmt"

// A constraint of methods admits an array type that has them. One that reaches an interface twice, itself and through
// another it embeds, admits no less: labeled below is in both of narrow's embeds, and comparable in both of keyed's.
type labeled interface{ Label() string }

type sized interface {
	labeled
	Size() int
}

type narrow interface {
	sized
	labeled
}

type sizedKey interface {
	sized
	comparable
}

type keyed interface {
	sizedKey
	labeled
	comparable
}

// integers has type terms and admits no array, however often it is reached.
type integers interface{ ~int | ~int8 }

type integersTwice interface {
	integers
	interface{ integers }
}

type coords [2]int

func (c coords) Label() string { return fmt.Sprint("at", c[0], c[1]) }
func (c coords) Size() int     { return len(c) }

type slot[S narrow] struct{ v S }

type keyedSlot[S keyed] struct {
	v    S
	past []S
}

func (s slot[S]) with(change func(*S)) slot[S] { change(&s.v); return s }

func keepLocal[S narrow](v S, change func(*S)) string {
	w := v
	change(&w)
	return v.Label() + " " + w.Label()
}

func keepElement[S keyed](s []S, change func(*S)) string {
	w := s[0]
	m := map[S]S{w: s[0]}
	change(&s[0])
	return s[0].Label() + " " + w.Label() + " " + m[w].Label()
}

func keepSlot[S narrow](v S, change func(*S)) string {
	a := slot[S]{v}
	b := a
	change(&b.v)
	c := b.with(change)
	return a.v.Label() + " " + b.v.Label() + " " + c.v.Label()
}

func keepKeyed[S keyed](v S, change func(*S)) string {
	a := keyedSlot[S]{v: v}
	a.past = append(a.past, a.v)
	change(&a.v)
	var held any = a
	b := held.(keyedSlot[S])
	change(&a.v)
	return a.v.Label() + " " + a.past[0].Label() + " " + b.v.Label()
}

// A copy of a struct shares what its slice, its map and its pointer hold, in Go too.
type sharing[S narrow] struct {
	list []S
	m    map[string]S
	p    *S
}

func keepShared[S narrow](v S, change func(*S)) string {
	a := sharing[S]{[]S{v}, map[string]S{"k": v}, &v}
	b := a
	change(&b.list[0])
	b.m["k"] = b.list[0]
	change(b.p)
	list := a.list
	change(&list[0])
	return a.list[0].Label() + " " + a.m["k"].Label() + " " + (*a.p).Label() + " " + v.Label()
}

func add[N integersTwice](a, b N) N { c := a; c += b; return c }

func constraintCopies() {
	inc := func(c *coords) { c[0]++ }
	c := coords{1, 2}
	fmt.Println("constraint reached twice, local:", keepLocal(c, inc), c)
	fmt.Println("constraint reached twice, element:", keepElement([]coords{c}, inc), c)
	fmt.Println("constraint reached twice, struct:", keepSlot(c, inc), c)
	fmt.Println("constraint reached twice, comparable:", keepKeyed(c, inc), c)
	fmt.Println("constraint reached twice, shared:", keepShared(c, inc), c)
	s := slot[coords]{c}
	t := s
	t.v[1] = 9
	fmt.Println("constraint reached twice, outside:", s, t, add(3, 4), add(int8(120), 10))
}
