package main

import "fmt"

// A field with the name of the type that is defined over its struct.
type both struct {
	twin any
	both int
}
type twin both

type chain struct{ chain, link, last int }
type link chain
type last link

func main() {
	tw := twin{twin: "t", both: 2}
	c := last{chain: 1, link: 2, last: 3}
	l := link(c)
	l.link++
	fmt.Println(1, tw.twin, tw.both, both(tw).both, c.chain, c.link, c.last, l.link, chain(l).link)
}
