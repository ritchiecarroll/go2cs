package main

import "fmt"

type Str string
type Bool bool
type Num int8

const cStr = "x"
const cBool = true
const cNum = 5

type H struct {
	s Str
	b Bool
	n Num
}

func (h *H) setS(s Str)  { h.s = s; fmt.Println("s", s) }
func (h *H) setB(b Bool) { h.b = b; fmt.Println("b", b) }
func (h *H) setN(n Num)  { h.n = n; fmt.Println("n", n) }

func show(s Str, b Bool, n Num) { fmt.Println("show", s, b, n) }

func send[T any](ch chan T, v T) { ch <- v }

func main() {
	h := &H{}
	func() {
		defer h.setS(Str(cStr))
		defer h.setB(Bool(cBool))
		defer h.setN(cNum)
		defer show(cStr, cBool, cNum)
		defer show("lit", true, 6)
		defer h.setS("lit")
		defer h.setB(Bool(false))
	}()
	ch, cb, cn := make(chan Str, 1), make(chan Bool, 1), make(chan Num, 1)
	go send(ch, cStr)
	go send(cb, cBool)
	go send(cn, cNum)
	fmt.Println(<-ch, <-cb, <-cn, *h)
}
