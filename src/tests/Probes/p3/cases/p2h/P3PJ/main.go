package main

import (
	"fmt"

	"P3PJ/lib/plib"
)

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }

type pair struct{ a, b int }

func (p pair) String() string { return fmt.Sprint("pair", p.a, p.b) }

type opt struct{ set bool }

func (o *opt) String() string { return fmt.Sprint("opt", o != nil && o.set) }

type myStr fmt.Stringer

type myNamer plib.Namer

type embMy interface{ myStr }

func a1[T myStr](x T) string                     { return plib.Name(x) }
func a2[T myNamer](x T) string                   { return plib.Own(x) }
func a10[T embMy](x T) string                    { return plib.Name(x) }
func a14[A myStr, B plib.Namer](a A, b B) string { return plib.Two(a, b) }
func n1[T myStr](x T) bool                       { return plib.IsNil(x) }
func k1[T myStr](x T) string                     { return plib.Kind(x) }
func s1[T myStr](x, y T) bool                    { return plib.Same(x, y) }

func main() {
	s := small(3)
	p := pair{1, 2}
	var np *opt
	var ns myStr
	fmt.Println(a1(s), a1(p), a1(myStr(np)), a1(myStr(&opt{true})), a2(s), a2(p), a10(s), a10(p), a14(s, p), a14(p, s))
	fmt.Println(n1(s), n1(p), n1(ns), n1(myStr(np)), n1[fmt.Stringer](nil))
	fmt.Println(k1(s), k1(p), k1(myStr(np)), k1(myStr(s)), k1[fmt.Stringer](p))
	fmt.Println(s1(s, s), s1(s, small(4)), s1(p, p), s1(p, pair{1, 3}), s1(myStr(np), myStr(np)), s1[myStr](np, &opt{}), s1[myStr](s, p), s1[myStr](p, p))

	var e embMy = s
	var en embMy
	fmt.Println(plib.Name(e), plib.IsNil(e), plib.IsNil(en), plib.Kind(e), plib.Same(e, e), plib.Same(e, en), plib.Same(e, embMy(small(3))), plib.Same(e, embMy(p)))
	fmt.Println(a1(e), a10(e), n1(en), k1(e))
}
