package main

import "fmt"

// A pointer method promoted through a value embed, on a receiver that is not a plain variable: Go takes the embed's
// address at the statement, so a later write to the index, or to a pointer on the way, does not move the call.

type base struct{ n int }

func (b *base) Flush() error             { b.n++; fmt.Println("flush", b.n); return nil }
func (b *base) Many(xs ...int)           { b.n++; fmt.Println("many", xs, b.n) }
func (b *base) Close()                   { b.n++; fmt.Println("close", b.n) }
func (b *base) Send(c chan string) error { c <- fmt.Sprint("sent ", b.n); return nil }

type conn struct {
	id int
	base
}

type server struct{ conn }

type link struct {
	c conn
	s server
}

type owner struct{ l *link }

func elements() {
	s := []conn{{base: base{10}}, {base: base{20}}}
	a := [2]server{{conn{base: base{30}}}, {conn{base: base{40}}}}
	i := 1
	defer s[i].Flush()
	defer s[i].Many(1, 2)
	defer s[i].Many()
	defer s[i].Close()
	defer a[i].Flush()
	defer a[i].conn.Many(3)
	i = 0
	s[1].n = 50
	s = nil
}

func pointers(p *link) {
	o := owner{l: p}
	defer o.l.c.Flush()
	defer o.l.s.Many(4)
	defer p.c.Flush()
	defer p.s.Close()
	other := &link{}
	o.l, p.c.n = other, 60
	p = other
	p.c.n = 70
}

// Through a pointer to an array, and through a pointer to a pointer: the call is not written on the embed's box.
func starred() {
	a := [2]conn{{base: base{100}}, {base: base{110}}}
	pa, i := &a, 1
	c := &conn{base: base{120}}
	pc := &c
	defer pa[i].Flush()
	defer (*pa)[i].Many(5)
	defer (**pc).Many(6)
	defer (*c).Flush()
	pa, i = new([2]conn), 0
	c = &conn{base: base{130}}
}

func spawnedElement() {
	s := []conn{{base: base{80}}, {base: base{90}}}
	c := make(chan string)
	i := 1
	go s[i].Send(c)
	i = 0
	fmt.Println(<-c)
	for i := range s {
		defer s[i].Flush()
	}
}

func promoted() {
	elements()
	pointers(&link{})
	starred()
	spawnedElement()
}
