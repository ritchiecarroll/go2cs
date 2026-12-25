// Parentheses around a variable that holds a pointer change nothing here: (p) is p, wherever it is written.
package main

import "fmt"

type box struct{ n int }

func (b *box) Name() string { return fmt.Sprint("box ", b.n) }

type namer interface{ Name() string }

type named *box

type holder struct {
	b *box
	i namer
}

func show(n namer) string     { return n.Name() }
func bump(b *box)             { b.n++ }
func count(n ...namer) int    { return len(n) }
func kind(a any) string       { return fmt.Sprintf("%T", a) }
func same(p *box) *box        { p.n++; return (p) }
func asNamer(p *box) namer    { p.n++; return (p) }
func first[T any](p *T) *T    { return (p) }
func whole[P ~*box](p P) P    { x := (p); return (x) }
func pair(p *box) (*box, any) { return (p), ((p)) }

// alias writes through a second name of the pointer: x is p, not a copy of what p points at.
func alias(p *box) int {
	x := (p)
	x.n++

	var y, z = (p), ((p))
	y.n++
	z.n++

	return p.n
}

// grow does it with a receiver.
func (b *box) grow() int {
	x := (b)
	x.n++
	return b.n
}

func arguments(p *box) string {
	p.n++
	bump((p))
	return fmt.Sprint(show((p)), show(((p))), count((p), (p)), kind((p)), " ", p.n)
}

func assign(p *box) string {
	var y *box = (p)
	var z namer = (p)
	z = (p)
	y.n++
	return z.Name()
}

func composite(p *box) string {
	h := holder{(p), (p)}
	k := holder{b: (p), i: (p)}
	h.b.n++
	k.b.n++
	s := []*box{(p)}
	t := []namer{(p)}
	m := map[*box]namer{(p): (p)}
	s[0].n++
	return fmt.Sprint(h.i.Name(), " ", k.i.Name(), " ", t[0].Name(), " ", m[(p)].Name())
}

func others(p, q *box, n named) string {
	ch := make(chan namer, 1)
	ch <- (p)
	f := func() namer { return (p) }
	c := namer((p))
	m := (n)
	m.n++
	(p).n++
	return fmt.Sprint((<-ch).Name(), " ", f().Name(), " ", c.Name(), " ", (p) == q, (p) != nil, (*(p)).n, (p).Name())
}

func main() {
	b := &box{1}
	fmt.Println(alias(b), b.n)
	fmt.Println(b.grow(), b.n)
	fmt.Println(show(same(b)), show(asNamer(b)), first((b)) == b, whole(named(b)) == named(b))

	p, a := pair(b)
	fmt.Println(p == b, a == any(b))
	fmt.Println(arguments(b))
	fmt.Println(assign(b), composite(b))
	fmt.Println(others(b, b, b))
}
