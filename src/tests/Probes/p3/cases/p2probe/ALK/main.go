// P3 probe K: controls for probe G: the same parenthesized forms over nameable paths.
package main

import (
	"fmt"
	"time"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type own struct{ n int }

func (o own) Read() int { return o.n }

func (o own) Show() { fmt.Println("own", o.n) }

type ownHolder struct{ *own }

type chainHolder struct{ *lib.Chain }

type openHolder struct{ *lib.OpenGrid }

func main() {
	h := ownHolder{&own{3}}
	a := (h.Read)()
	ch := chainHolder{lib.NewChain()}
	ch.Plus(2)
	b := (ch.Total)()
	o := openHolder{lib.NewOpenGrid()}
	o.Set(0, 5)
	c := (o.Sum)()
	fmt.Println(a, b, c)
	defer (h.Show)()
	defer (ch.Show)()
	go (ch.Show)()
	time.Sleep(100 * time.Millisecond)
	h.n = 9
	ch.Plus(1)
}
