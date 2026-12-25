package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unsafe"
)

type speaker interface{ Speak() string }
type dog struct{ n string }

func (d dog) Speak() string { return d.n }

type gen[T any] struct{ v T }
type fn func(int) string
type arr [2]string

func iface() any  { return struct{ S interface{ Speak() string } }{dog{"d"}} }
func ifaceN() any { return struct{ S speaker }{dog{"e"}} }
func errs() any   { return struct{ E error; R io.Reader }{errors.New("x"), strings.NewReader("r")} }
func multi() any  { return struct{ F func(a, b int) (int, error); G fn }{func(a, b int) (int, error) { return a + b, nil }, func(i int) string { return fmt.Sprint(i) }} }
func gens() any   { return struct{ G gen[int]; P *gen[string]; A arr }{gen[int]{4}, &gen[string]{"s"}, arr{"a", "b"}} }
func embeds() any { return struct{ dog; *gen[int]; error }{dog{"m"}, &gen[int]{9}, errors.New("em")} }
func consts() any { return struct{ D time.Duration; T time.Time; U unsafe.Pointer; C complex128; R rune; B byte }{time.Second, time.Unix(0, 0).UTC(), nil, 1 + 2i, 'r', 'b'} }
func arrOf() any  { return struct{ A [2]struct{ X int }; P *[3]int; M map[[2]int]string; C chan [4]int; Sl [][2]int }{} }
func deep() any   { return struct{ A struct{ B struct{ C []int } } }{struct{ B struct{ C []int } }{struct{ C []int }{[]int{1}}}} }
func blank() any  { return struct{ A int; _ int; B int }{A: 1, B: 2} }
func zero() any   { return struct{ A [0]int; B int }{B: 2} }
func dirs() any   { return struct{ R <-chan int; W chan<- int }{} }
func recd() any   { return struct{ F func(struct{ X int }) }{} }
func e() any      { return struct{ E struct{} }{} }

func main() {
	a, ok := iface().(struct{ S interface{ Speak() string } })
	fmt.Println(ok, a.S != nil)
	b, ok := ifaceN().(struct{ S speaker })
	fmt.Println(ok, b.S.Speak())
	_, ok = ifaceN().(struct{ S interface{ Speak() string } })
	fmt.Println("named iface as literal", ok)
	c, ok := errs().(struct{ E error; R io.Reader })
	fmt.Println(ok, c.E, c.R != nil)
	d, ok := multi().(struct{ F func(int, int) (int, error); G fn })
	fmt.Println(ok)
	x, err := d.F(1, 2)
	fmt.Println(x, err, d.G(5))
	_, ok = multi().(struct{ F func(int, int) (int, error); G func(int) string })
	fmt.Println(ok)
	g, ok := gens().(struct{ G gen[int]; P *gen[string]; A arr })
	fmt.Println(ok, g.G.v, g.P.v, g.A)
	_, ok = gens().(struct{ G gen[int]; P *gen[string]; A [2]string })
	fmt.Println(ok)
	h, ok := embeds().(struct{ dog; *gen[int]; error })
	fmt.Println(ok, h.Speak(), h.v, h.Error())
	i, ok := consts().(struct{ D time.Duration; T time.Time; U unsafe.Pointer; C complex128; R rune; B byte })
	fmt.Println(ok, i.D, i.T, i.U == nil, i.C, i.R, i.B)
	_, ok = consts().(struct{ D int64; T time.Time; U unsafe.Pointer; C complex128; R int32; B uint8 })
	fmt.Println(ok)
	j, ok := arrOf().(struct{ A [2]struct{ X int }; P *[3]int; M map[[2]int]string; C chan [4]int; Sl [][2]int })
	fmt.Println("arrOf", ok, len(j.A), j.P == nil)
	_, ok = arrOf().(struct{ A [2]struct{ X int }; P *[4]int; M map[[2]int]string; C chan [4]int; Sl [][2]int })
	fmt.Println("arrOf P", ok)
	_, ok = arrOf().(struct{ A [2]struct{ X int }; P *[3]int; M map[[3]int]string; C chan [4]int; Sl [][2]int })
	fmt.Println("arrOf M", ok)
	_, ok = arrOf().(struct{ A [2]struct{ X int }; P *[3]int; M map[[2]int]string; C chan [5]int; Sl [][2]int })
	fmt.Println("arrOf C", ok)
	_, ok = arrOf().(struct{ A [2]struct{ X int }; P *[3]int; M map[[2]int]string; C chan [4]int; Sl [][3]int })
	fmt.Println("arrOf Sl", ok)
	k, ok := deep().(struct{ A struct{ B struct{ C []int } } })
	fmt.Println(ok, k.A.B.C)
	l, ok := blank().(struct{ A int; _ int; B int })
	fmt.Println(ok, l.A, l.B)
	m, ok := zero().(struct{ A [0]int; B int })
	fmt.Println(ok, m)
	_, ok = zero().(struct{ A [1]int; B int })
	fmt.Println(ok)
	_, ok = dirs().(struct{ R <-chan int; W chan<- int })
	fmt.Println(ok)
	_, ok = dirs().(struct{ R chan<- int; W <-chan int })
	fmt.Println(ok)
	_, ok = recd().(struct{ F func(struct{ X int }) })
	fmt.Println("recd", ok)
	_, ok = e().(struct{ E struct{} })
	fmt.Println(ok)
}
