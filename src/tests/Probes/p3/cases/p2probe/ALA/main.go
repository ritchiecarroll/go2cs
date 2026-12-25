// P3 probe A: class A bindings next to the row's one arm, values against Go.
package main

import (
	"fmt"
	"time"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type chainHolder struct{ *lib.Chain }

type chain2Holder struct{ *lib.Chain2 }

type gridHolder struct{ *lib.GridChain }

type mixHolder struct{ *lib.Mix }

var pkgChain = chainHolder{lib.NewChain()}

var pkgTotal = pkgChain.Total

func use(f func() int) int { return f() }

func deferred(ch chainHolder) {
	defer ch.Show()
	ch.Plus(100)
	fmt.Println("in deferred", ch.Total())
}

func main() {
	ch := chainHolder{lib.NewChain()}
	ch.Plus(3)
	cht := ch.Total
	ch.Plus(4)
	fmt.Println(cht(), ch.Total(), use(ch.Total))

	pc := &ch
	pct := pc.Total
	pc.Plus(1)
	fmt.Println(pct(), pc.Total())

	c := *lib.NewChain()
	c.Plus(2)
	ct := c.Total
	c.Plus(2)
	lc := lib.NewChain()
	lct := lc.Total
	lc.Plus(9)
	fmt.Println(ct(), c.Total(), lct(), lc.Total())

	deferred(ch)

	go ch.Show()
	ch.Plus(1000)
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after go", ch.Total())

	func() {
		f := ch.Total
		ch.Plus(5)
		fmt.Println(f(), ch.Total())
	}()

	c2 := chain2Holder{lib.NewChain2()}
	c2.Plus(6)
	c2t := c2.Total
	c2.Plus(1)
	fmt.Println(c2t(), c2.Total())

	g := gridHolder{lib.NewGridChain()}
	g.Set(0, 5)
	gs := g.Sum
	g.Set(1, 6)
	fmt.Println(gs(), g.Sum())

	m := mixHolder{lib.NewMix()}
	m.Inc()
	mn := m.N
	m.Inc()
	fmt.Println(mn(), m.N())

	pkgChain.Plus(7)
	fmt.Println(pkgTotal(), pkgChain.Total())

	func() {
		defer func() { fmt.Println("recovered", recover() != nil) }()

		nh := chainHolder{lib.NilChain()}
		f := nh.Total
		fmt.Println("not reached", f())
	}()
}
