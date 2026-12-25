package main

import "fmt"

type Str string
type T struct{ N int }

func (t T) S(v ...Str) { fmt.Println("S", t.N, v) }
func (t T) One(s Str)  { fmt.Println("One", t.N, s) }
func f(s Str)          { fmt.Println("f", s) }
func g(v ...Str)       { fmt.Println("g", v) }

func (t T) Mb(v ...byte)               { fmt.Println("Mb", t.N, v) }
func (t T) Mix(s Str, a any, v ...Str) { fmt.Printf("Mix %d %v %T %v\n", t.N, s, a, v) }

type IM interface {
	Mb(v ...byte)
	S(v ...Str)
	One(s Str)
	Mix(s Str, a any, v ...Str)
}

const c8 byte = 8
const cs = "c"

func main() {
	t := T{1}
	var i IM = t
	func() { defer i.Mb(c8, 'a'+1); t.N = 2 }()
	func() { defer i.S("a" + "b") }()
	func() { defer i.S("a"+"b", "c", cs, cs+"d", "e"+("f"+"g")) }()
	func() { defer i.One("a" + "b") }()
	func() { defer i.Mix("a"+"b", "c"+"d", "e"+"f", "g") }()
	func() { defer t.Mix("a"+"b", "c"+"d", "e"+"f", "g") }()
	func() { defer t.S("a"+"b", cs+"d") }()
	func() { mv := i.S; defer mv("a"+"b", "c") }()
	func() { defer T.S(t, "a"+"b") }()
	func() { defer T.One(t, "a"+"b") }()
	func() { defer i.One("lit") }()
	func() { defer t.One("lit") }()
	func() { defer f("lit") }()
	func() { p := &t; defer p.One(`raw`) }()
	done := make(chan bool)
	go D{done}.S("a"+"b", "c")
	<-done
	func() { defer t.One("x" + "y") }()
	func() { defer f("x" + "y") }()
	func() { defer g("x" + "y") }()
	func() { defer t.S("x" + "y") }()
	f("x" + "y")
	g("x" + "y")
	t.S("x"+"y", "z")
}

type D struct{ c chan bool }

func (d D) S(v ...Str) { fmt.Println("D.S", v); d.c <- true }
