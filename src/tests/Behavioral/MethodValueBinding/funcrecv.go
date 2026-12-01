package main

import "fmt"

// A value method of a func type binds the func value where Go evaluates the method value, for a parameter, a
// receiver and a named result as for a local: a later assignment to the variable does not reach the bound call.

type NF func() int

func (f NF) Peek() int { return f() }

func (f NF) show(label string) { fmt.Println(label, f()) }

func nfParam(v NF) {
	peek := v.Peek
	v = func() int { return 2 }
	fmt.Println("func param", peek(), v())
}

func (v NF) nfRecv() {
	peek := v.Peek
	v = func() int { return 2 }
	fmt.Println("func receiver", peek(), v())
}

func nfResult() (v NF) {
	v = func() int { return 1 }
	peek := v.Peek
	v = func() int { return 2 }
	fmt.Println("func result", peek(), v())
	return
}

func nfDefer(v NF) {
	defer v.show("func defer")
	v = func() int { return 2 }
}

func funcReceivers() {
	one := NF(func() int { return 1 })
	nfParam(one)
	one.nfRecv()
	nfResult()
	nfDefer(one)
}
