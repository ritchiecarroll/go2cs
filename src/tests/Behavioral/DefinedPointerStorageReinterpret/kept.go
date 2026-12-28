// A pointer to a variable of an unnamed pointer or channel type, converted to a pointer to a defined type over it and KEPT in
// a variable, a field, an argument or a result: `p := (*PT)(&ip)`, `q := (*Events)(&c)`. It names the one variable: what is
// stored through it is read through the variable and the reverse. These did not build before (CS0030); only `*(*PT)(&ip)`,
// read where it stands, did.
package main

import "fmt"

type Events chan int

type Done <-chan struct{}

type node struct{ n int }

type nodeRef *node

type slots struct {
	at  *int
	out chan int
}

type view struct {
	at  *PT
	out *Events
}

func aim(p *PT, to *int) { *p = to }

func open(q *Events, n int) *Events {
	*q = make(chan int, n)
	return q
}

func refOf(ip **int) *PT { return (*PT)(ip) }

func keptArm() {
	a, b := 1, 2
	ip := &a
	p := (*PT)(&ip)
	fmt.Println("kept pointer", **p)
	*p = &b
	fmt.Println(*ip, ip == &b)
	ip = &a
	fmt.Println(**p, *p == PT(&a))
	aim((*PT)(&ip), &b)
	fmt.Println(*ip)
	*refOf(&ip) = nil
	fmt.Println(ip == nil, *p == nil)
	fmt.Printf("%T\n", p)

	list := []*int{&a, &b}
	e := (*PT)(&list[1])
	*e = &a
	fmt.Println(*list[1])

	n := &node{3}
	r := (*nodeRef)(&n)
	(*r).n++
	fmt.Println(n.n)
	*r = &node{9}
	fmt.Println(n.n)

	var c chan int
	q := (*Events)(&c)
	fmt.Println("kept channel", *q == nil)
	c = make(chan int, 2)
	*q <- 5
	fmt.Println(<-c, cap(*q))
	open(q, 7)
	fmt.Println(cap(c), cap(*open((*Events)(&c), 4)), cap(c))
	fmt.Printf("%T\n", q)

	var d <-chan struct{}
	w := (*Done)(&d)
	*w = make(chan struct{}, 3)
	fmt.Println(cap(d), len(*w))

	s := slots{at: &a, out: make(chan int, 1)}
	v := view{(*PT)(&s.at), (*Events)(&s.out)}
	*v.at = &b
	*v.out = make(chan int, 6)
	fmt.Println(*s.at, cap(s.out))
}
