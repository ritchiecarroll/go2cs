package main

import "fmt"

type box struct{ n int }

func (b *box) Name() string { return fmt.Sprint("box ", b.n) }

type namer interface{ Name() string }

type holder struct {
	b *box
	i namer
}

func show(n namer) string  { return n.Name() }
func bump(b *box)          { b.n++ }
func all(n ...namer) int   { return len(n) }
func anyOf(a any) string   { return fmt.Sprintf("%T", a) }
func same(p *box) *box     { p.n++; return (p) }
func asNamer(p *box) namer { p.n++; return (p) }

func toIface(p *box) string { p.n++; return show((p)) + show(((p))) }
func toPtr(p *box) int      { p.n++; bump((p)); return p.n }
func toAny(p *box) string   { p.n++; return anyOf((p)) }
func toVariadic(p *box) int { p.n++; return all((p), (p)) }

func assign(p *box) string {
	p.n++
	x := (p)
	var y *box = (p)
	var z namer = (p)
	z = (p)
	x.n++
	y.n++
	return z.Name()
}

func composite(p *box) string {
	p.n++
	h := holder{(p), (p)}
	k := holder{b: (p), i: (p)}
	h.b.n++
	s := []*box{(p)}
	t := []namer{(p)}
	m := map[*box]namer{(p): (p)}
	s[0].n++
	return h.i.Name() + k.i.Name() + t[0].Name() + m[(p)].Name()
}

func others(p *box, q *box) string {
	p.n++
	ch := make(chan namer, 1)
	ch <- (p)
	f := func() namer { return (p) }
	n := namer((p))
	(p).n++
	return fmt.Sprint((<-ch).Name(), f().Name(), n.Name(), (p) == q, (p) != nil, (*(p)).n, (p).Name())
}

func main() {
	b := &box{1}
	fmt.Println(show(same(b)), show(asNamer(b)))
	fmt.Println(toIface(b), toPtr(b), toAny(b), toVariadic(b))
	fmt.Println(assign(b))
	fmt.Println(composite(b))
	fmt.Println(others(b, b))
}
