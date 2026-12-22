package main

import (
	"fmt"
	"strings"

	"PromotedPointerEmbedUnexportedTail/lib"
)

// events is client-go's typed/core/v1 events: a local struct embedding the foreign generic client by POINTER, whose
// List is promoted from the foreign UNEXPORTED value embed.
type events struct{ *lib.Client[string] }

func (e *events) search(prefix string) []string {
	var out []string

	for _, s := range e.List() {
		if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
			out = append(out, s)
		}
	}

	return out
}

type plainHolder struct{ *lib.Plain }

type deepHolder struct{ *lib.Deep }

type openHolder struct{ *lib.Open }

type outerHolder struct{ *lib.Outer }

type revHolder struct{ *lib.Rev }

type thirdHolder struct{ *lib.Third }

// valueHolder embeds the foreign type by VALUE.
type valueHolder struct{ lib.Plain }

// local is a LOCAL struct over the foreign type, embedded by pointer: the promotion is generated in this package.
type local struct{ lib.Plain }

type localHolder struct{ *local }

// Holders whose promotion path passes a POINTER after the foreign unexported hop.
type ptrInHolder struct{ *lib.PtrIn }

type chainHolder struct{ *lib.Chain }

type gridHolder struct{ *lib.GridIn }

type chain2Holder struct{ *lib.Chain2 }

type boardHolder struct{ *lib.Board }

func apply(f func() int) int { return f() }

// reportLater defers a value-receiver method past lib's unexported link: the defer binds a copy of the Tally.
func reportLater(ch chainHolder) {
	defer ch.Report()
	ch.Plus(10)
}

// showAfterBump calls a value-receiver method through the pointer, past lib's unexported embed. Deferring it, as a
// method value would, is refused by GO2CS2026 (methodValuePastPointerRefusal_test.go pins that shape).
func showAfterBump(pi ptrInHolder) {
	pi.Bump()
	pi.Show()
}

// point is local: parenthesized calls of its methods in go and defer statements, and on a local value whose
// address only the call takes, are the plain calls.
type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }

func (p point) Report(c chan<- int) { c <- p.x + p.y }

func moveLater() (out int) {
	r := point{1, 2}
	defer func() { out = r.x }()
	defer (r.Move)(100)
	r.Move(5)
	return 0
}

func main() {
	e := events{lib.NewClient[string]("events")}
	e.Add("pod-a")
	e.Add("node-b")
	e.Add("pod-c")
	// The field is read through the embed by name: a promoted FIELD of a generic cross-package embed (`e.Name`) is the
	// generator's, rowed in EmbeddedGenericPromotion.
	fmt.Println(e.Client.Name, e.Count(), e.List(), e.search("pod"))

	// The write went through the pointer: a second holder of the same client sees it.
	other := events{e.Client}
	other.Add("pod-d")
	fmt.Println(e.Count(), other.Count(), e.search("pod"))

	pe := &e
	pe.Add("svc-e")
	fmt.Println(pe.Count(), len(pe.List()))

	p := plainHolder{&lib.Plain{}}
	p.Bump()
	fmt.Println(p.Bump())

	d := deepHolder{&lib.Deep{}}
	d.Bump()
	d.Bump()
	fmt.Println(d.Bump())

	o := openHolder{&lib.Open{}}
	o.Plus(2)
	fmt.Println(o.Plus(3))

	// Pointer-receiver methods through the other hop orders, a third package, a local pointer embed and a method value.
	oh := outerHolder{&lib.Outer{}}
	oh.Bump()
	rh := revHolder{&lib.Rev{}}
	rh.Plus(4)
	th := thirdHolder{&lib.Third{}}
	th.Spin()
	lh := localHolder{&local{}}
	lh.Bump()
	bump := p.Bump
	bump()
	fmt.Println(oh.Bump(), rh.Plus(5), th.Spin(), lh.Bump(), bump())

	// VALUE-receiver methods promoted through the same unexported embeds.
	vh := valueHolder{}
	vh.Bump()
	read := p.Read
	p.Bump()
	fmt.Println(p.Read(), vh.Read(), oh.Read(), th.Peek(), lh.Read(), read(), plainHolder.Read(p))

	// A pointer hop beyond the unexported one. A method value binds a copy of the receiver at binding: through an
	// exported field Go promotes past lib's unexported link (Chain -> link -> *Tally), the binding names that field.
	// A method value of pi.Read or g.Sum, whose value lies past the unexported embed itself, is refused by GO2CS2026;
	// their calls convert.
	pi := ptrInHolder{lib.NewPtrIn()}
	pi.Bump()
	pi.Bump()
	ch := chainHolder{lib.NewChain()}
	ch.Plus(3)
	cht := ch.Total
	ch.Plus(4)
	g := gridHolder{lib.NewGridIn()}
	g.Set(0, 5)
	g.Set(1, 6)
	fmt.Println(pi.Read(), cht(), ch.Total(), g.Sum())
	showAfterBump(pi)

	// More bindings past an exported field Go promotes through the unexported hop: a deferred and a spawned call,
	// an argument, an unexported POINTER hop followed by an exported value field, and an array-holding receiver,
	// each of which binds a copy. A parenthesized call is a plain call.
	reportLater(ch)
	sent := make(chan int)
	go ch.Send(sent)
	fmt.Println("sent", <-sent)
	go (ch.Send)(sent)
	viaEmbed := <-sent
	pp := &point{7, 1}
	go (pp.Report)(sent)
	viaPointer := <-sent
	go (point{8, 2}.Report)(sent)
	fmt.Println("sent", viaEmbed, viaPointer, <-sent, moveLater())
	var sb strings.Builder
	(sb.WriteString)("built")
	fmt.Println(sb.String())
	fmt.Println(apply(ch.Total), (pi.Read)())
	c2 := chain2Holder{lib.NewChain2()}
	c2.Plus(2)
	c2t := c2.Total
	c2.Plus(5)
	b := boardHolder{lib.NewBoard()}
	b.Put(0, 1)
	b.Put(1, 2)
	both := b.Both
	b.Put(1, 40)
	fmt.Println(c2t(), c2.Total(), both(), b.Both())
	fs := fnHolder{fn: func() int { return 7 }, add: func(d int) int { return d + 1 }}
	fo := fnOuter{f: fs}
	twice := func(d int) int { return d * 2 }
	fmt.Println((fs.fn)(), (fs.add)(2), (fo.f.add)(3), (strings.ToUpper)("q"), (twice)(4))
	(fmt.Println)("paren", "func")
	fmt.Println(deferValue(fs))
}

// A parenthesized func VALUE is the plain call too: a func-typed field, a qualified function, a local func.
type fnHolder struct {
	fn  func() int
	add func(int) int
}

type fnOuter struct{ f fnHolder }

func deferValue(fs fnHolder) (out int) {
	defer (fs.fn)()
	defer func() { out = (fs.add)(out) }()
	return 40
}
