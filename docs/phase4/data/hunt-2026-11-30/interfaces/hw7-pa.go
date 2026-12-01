package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type Shape interface{ Area() float64 }

// defined types over a named interface of this package, a chain of three, and one over an alias
type Solid Shape
type Brick Solid
type Block Brick
type ShapeAlias = Shape
type OverAlias ShapeAlias

type breakoutError error
type str fmt.Stringer
type source io.Reader
type token any
type tok2 token

type Sq struct{ s float64 }

func (q Sq) Area() float64  { return q.s * q.s }
func (q Sq) String() string { return fmt.Sprint("sq ", q.s) }
func (q *Sq) Grow()         { q.s++ }

type myErr struct{ n int }

func (e myErr) Error() string { return fmt.Sprint("my ", e.n) }

type holder struct {
	Solid
	b   Block
	err breakoutError
}

func area(s Solid) float64         { return s.Area() }
func plain(s Shape) float64        { return s.Area() }
func mkBlock(s Shape) Block        { return Block(s) }
func mkErr(n int) breakoutError    { return myErr{n} }
func both() (Solid, breakoutError) { return Sq{1}, myErr{1} }

func kind(x any) string {
	switch v := x.(type) {
	case breakoutError:
		return "breakoutError " + v.Error()
	case Solid:
		return fmt.Sprint("Solid ", v.Area())
	case str:
		return "str " + v.String()
	}
	return "other"
}

func main() {
	var s Solid = Sq{2}
	var sh Shape = s
	var b Brick = Brick(s)
	var bl Block = Block(sh)
	var oa OverAlias = OverAlias(bl)
	fmt.Println("chain", s.Area(), sh.Area(), b.Area(), bl.Area(), oa.Area(), sh == Shape(bl))
	fmt.Println("args", area(Solid(sh)), plain(bl), mkBlock(s).Area(), area(Sq{3}))
	p := &Sq{4}
	var ps Solid = p
	p.Grow()
	fmt.Println("pointer", ps.Area())
	h := holder{Solid: Sq{5}, b: Block(sh), err: myErr{2}}
	fmt.Println("struct", h.Area(), h.Solid.Area(), h.b.Area(), h.err)
	list := []Solid{Sq{1}, s, Solid(sh)}
	m := map[string]Block{"k": Block(s)}
	ch := make(chan Brick, 1)
	ch <- Brick(sh)
	fmt.Println("literals", len(list), list[2].Area(), m["k"].Area(), (<-ch).Area())
	x, e := both()
	fmt.Println("results", x.Area(), e)
	var a any = s
	_, isSolid := a.(Solid)
	_, isBlock := a.(Block)
	_, isShape := a.(Shape)
	fmt.Println("assert", isSolid, isBlock, isShape, kind(myErr{3}), kind(Sq{2}), kind(7))
	var be breakoutError = mkErr(4)
	var err error = be
	var target breakoutError
	fmt.Println("errors", err, errors.Is(err, be), errors.As(fmt.Errorf("w: %w", err), &target), target)
	var st str = Sq{6}
	var fs fmt.Stringer = st
	fmt.Println("stringer", st, fs.String(), str(fs).String())
	var r source = source(strings.NewReader("abc"))
	var rd io.Reader = r
	data, _ := io.ReadAll(source(rd))
	fmt.Println("reader", string(data))
	var t token = 5
	var t2 tok2 = tok2(t)
	var back any = t2
	fmt.Println("empty", t, t2, back == any(5), token("s"))
	fn := func(s Solid) Brick { return Brick(s) }
	fmt.Println("func value", fn(bl).Area())
	var nilS Solid
	var nilB Block = Block(nilS)
	fmt.Println("nil", nilS == nil, nilB == nil, Shape(nilB) == nil)
}
