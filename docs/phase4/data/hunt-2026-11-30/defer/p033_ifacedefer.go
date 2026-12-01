package main

import "fmt"

type Sayer interface{ Say() }

type A struct{ s string }

func (a A) Say() { fmt.Println("A", a.s) }

type P struct{ s string }

func (p *P) Say() { fmt.Println("P", p.s) }

func main() {
	func() {
		var i Sayer = A{"one"}
		defer i.Say()
		i = A{"two"}
		pp := &P{"x"}
		var j Sayer = pp
		defer j.Say()
		pp.s = "y"
		j = A{"three"}
		f := i.Say
		i = A{"four"}
		f()
	}()
	func() {
		defer func() { fmt.Println("recovered:", recover() != nil) }()
		var i Sayer
		f := i.Say
		fmt.Println("not reached")
		f()
	}()
	func() {
		defer func() { fmt.Println("recovered2:", recover() != nil) }()
		var i Sayer
		defer i.Say()
		fmt.Println("after defer nil iface")
	}()
}
