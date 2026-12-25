package main

import (
	"fmt"

	"P3PH/lib/plib"
)

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }
func (s small) Extra() int     { return int(s) * 2 }
func (s small) Get() int       { return int(s) }

type myStr fmt.Stringer

type myNamer plib.Namer

type al = fmt.Stringer

type both interface {
	fmt.Stringer
	plib.Namer
}

type deep interface{ both }

type big interface {
	String() string
	Extra() int
}

type embMy interface{ myStr }

type getInt interface{ Get() int }

func a1[T myStr](x T) string   { return plib.Name(x) }
func a2[T myNamer](x T) string { return plib.Own(x) }
func a3[T both](x T) string    { return plib.Name(x) + plib.Own(x) }
func a4[T deep](x T) string    { return plib.Name(x) + plib.Own(x) }
func a5[T al](x T) string      { return plib.Name(x) }
func a6[T big](x T) string     { return plib.Name(x) + plib.Own(x) }
func a7[T plib.Wide](x T) string {
	return plib.Name(x) + plib.W(x)
}
func a8[T interface{ plib.Wide }](x T) string { return plib.Name(x) }
func a9[T interface {
	~int
	fmt.Stringer
}](x T) string {
	return plib.Name(x)
}
func a10[T embMy](x T) string                { return plib.Name(x) }
func a11[T plib.Getter[int]](x T) int        { return plib.G(x) }
func a12[T getInt](x T) int                  { return plib.G(x) }
func a13[T plib.CmpStr](x T) string          { return plib.C(x, x) + plib.Name(x) }
func a14[A myStr, B plib.Namer](a A, b B) string { return plib.Two(a, b) }
func a15[T fmt.Stringer](x T) string         { return plib.Name(x) + plib.Own(x) }

func main() {
	s := small(3)
	fmt.Println(a1(s), a2(s), a3(s), a4(s), a5(s), a6(s))
	fmt.Println(a7(s), a8(s), a9(s), a10(s), a11(s), a12(s), a13(s), a14(s, s), a15(s))

	var st fmt.Stringer = s
	var b big = s
	var d deep = s
	var m myStr = s
	var mn myNamer = s
	var w plib.Wide = s
	var bo both = s
	var an interface{ String() string } = s
	var gi getInt = s
	var pg plib.Getter[int] = s
	var e embMy = s
	fmt.Println(plib.Name(st), plib.Name(b), plib.Name(d), plib.Name(m), plib.Name(w), plib.Name(bo), plib.Name(e))
	fmt.Println(plib.Own(mn), plib.Own(bo), plib.Own(d))
	fmt.Println(plib.W(w), plib.G(pg))
	fmt.Println(a1(m), a1(st), a3(bo), a5(st), a15(st), a15(b), a7(w), a11(pg))
	fmt.Println(plib.Own(st), plib.Own(b), plib.Own(m), plib.Own(w), plib.Name(mn), plib.Name(an), plib.Own(an))
	fmt.Println(plib.W(b), plib.G(gi), plib.C(st, st), plib.Two(st, st), plib.Two(b, mn))
}
