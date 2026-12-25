package main

import "fmt"

type plain struct{ v int }

var kept *plain

func (p *plain) Set(v int) { p.v = v }

func (p *plain) Keep(v int) {
	p.v = v
	kept = p
}

func (p *plain) Add(v int) *plain {
	p.v += v
	return p
}

func (p *plain) viaDerefKeep(v int) { (*p).Keep(v) }

func (p *plain) viaDerefAdd(v int) *plain { return (*p).Add(v) }

func (p *plain) viaDerefParenKeep(v int) { ((*p).Keep)(v) }

func (p *plain) twinKeep(v int) { p.Keep(v) }

func main() {
	p := &plain{}
	p.viaDerefKeep(1)
	fmt.Println(p.v, kept == p)
	fmt.Println(p.viaDerefAdd(2).v)
	p.viaDerefParenKeep(3)
	p.twinKeep(4)
	fmt.Println(p.v)
}
